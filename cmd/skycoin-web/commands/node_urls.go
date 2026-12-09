// Package commands cmd/skycoin-web/commands/node_urls.go c4-ui-wallet
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/skycoin/skycoin/src/btc"
)

// nodeURLsFile keeps the nodes chosen in the wallet, beside its wallets.
const nodeURLsFile = "node-urls.json"

// nodeURLsSaved is what nodeURLsFile holds. Nodes maps the node a fiber coin
// was configured with to the one chosen for it, so a coin keeps its choice
// when the order of --node-url or of the added coins changes.
type nodeURLsSaved struct {
	Nodes    map[string]string `json:"nodes,omitempty"`
	Electrum []string          `json:"electrum,omitempty"`
}

// nodeURLBody is one coin's node as /v1/coins/nodes lists it. Bitcoin's is
// its Electrum servers, comma separated as --btc-electrum-url takes them.
type nodeURLBody struct {
	ID             int    `json:"id"`
	NodeURL        string `json:"node_url"`
	DefaultNodeURL string `json:"default_node_url"`
}

// nodeChoices is the node of every fiber coin and the Electrum servers of
// Bitcoin, as the wallet chose them. The server reads each node itself, so a
// node is reached through --socks5-proxy and its CSRF token is fetched by the
// proxy (proxyToNodeWithBase), as for a node given on the command line.
type nodeChoices struct {
	table           *coinTable
	electrum        *btc.FailoverElectrum
	defaultElectrum []string
	file            string

	mu    sync.Mutex
	saved nodeURLsSaved
}

// newNodeChoices keeps the choices in the first wallet directory. With none
// they last until a restart. electrum is nil when Bitcoin has no Electrum
// servers to choose.
func newNodeChoices(table *coinTable, electrum *btc.FailoverElectrum) *nodeChoices {
	n := &nodeChoices{table: table, electrum: electrum}
	if electrum != nil {
		n.defaultElectrum = electrum.Servers()
	}
	for _, dir := range walletDirs {
		if dir != "" {
			n.file = filepath.Join(dir, nodeURLsFile)
			break
		}
	}
	return n
}

// load applies the saved choices to the coins in the table.
func (n *nodeChoices) load() error {
	if n.file == "" {
		return nil
	}
	b, err := os.ReadFile(n.file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := json.Unmarshal(b, &n.saved); err != nil {
		return fmt.Errorf("%s: %w", n.file, err)
	}
	coinsMu.Lock()
	for _, c := range n.table.coins {
		if u, ok := n.saved.Nodes[c.defaultNodeURL]; ok && c.CoinType == "skycoin" {
			c.remoteNodeURL = u
		}
	}
	coinsMu.Unlock()
	if n.electrum != nil && len(n.saved.Electrum) > 0 {
		if err := n.electrum.ServersSet(n.saved.Electrum); err != nil {
			return err
		}
	}
	return nil
}

func (n *nodeChoices) save() error {
	if n.file == "" {
		return nil
	}
	if len(n.saved.Nodes) == 0 && len(n.saved.Electrum) == 0 {
		err := os.Remove(n.file)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	b, err := json.MarshalIndent(n.saved, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(n.file, b, 0600)
}

// list is the node of every coin that has one to choose.
func (n *nodeChoices) list() []nodeURLBody {
	coinsMu.RLock()
	defer coinsMu.RUnlock()
	var out []nodeURLBody
	for _, c := range n.table.visible() {
		switch {
		case c.CoinType == "skycoin":
			out = append(out, nodeURLBody{ID: c.ID, NodeURL: c.remoteNodeURL, DefaultNodeURL: c.defaultNodeURL})
		case c.CoinType == "bitcoin" && n.electrum != nil:
			out = append(out, nodeURLBody{ID: c.ID, NodeURL: strings.Join(n.electrum.Servers(), ","), DefaultNodeURL: strings.Join(n.defaultElectrum, ",")})
		}
	}
	return out
}

// handle serves /v1/coins/nodes: GET lists the nodes and PUT changes one,
// an empty node_url going back to the default.
func (n *nodeChoices) handle(c *webCtx, apiPath string) bool {
	if strings.TrimSuffix(apiPath, "/") != "/v1/coins/nodes" {
		return false
	}
	switch c.Request.Method {
	case http.MethodGet:
		c.JSON(http.StatusOK, H{"nodes": n.list(), "saved": n.file != ""})
	case http.MethodPut:
		var req nodeURLBody
		if err := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<16)).Decode(&req); err != nil {
			c.JSON(http.StatusBadRequest, H{"error": "invalid JSON body"})
			return true
		}
		if err := n.change(req.ID, req.NodeURL); err != nil {
			c.JSON(http.StatusBadRequest, H{"error": err.Error()})
			return true
		}
		c.JSON(http.StatusOK, H{"nodes": n.list(), "saved": n.file != ""})
	default:
		c.JSON(http.StatusMethodNotAllowed, H{"error": "method not allowed"})
	}
	return true
}

// change points coin id at nodeURL and saves the choice.
func (n *nodeChoices) change(id int, nodeURL string) error {
	coin, _, _, _ := n.table.get(id)
	if coin == nil {
		return fmt.Errorf("no coin %d", id)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	switch {
	case coin.CoinType == "skycoin":
		if err := n.changeFiber(coin, nodeURL); err != nil {
			return err
		}
	case coin.CoinType == "bitcoin" && n.electrum != nil:
		if err := n.changeElectrum(nodeURL); err != nil {
			return err
		}
	default:
		return fmt.Errorf("the node of %s cannot be changed here", coin.CoinSymbol)
	}
	if err := n.save(); err != nil {
		return fmt.Errorf("saving the node: %w", err)
	}
	return nil
}

// changeFiber checks that the node at nodeURL answers before using it. A
// coin the configured node named must be the coin the new node serves.
func (n *nodeChoices) changeFiber(coin *discoveredCoin, nodeURL string) error {
	coinsMu.RLock()
	def, symbol, placeholder, custom := coin.defaultNodeURL, coin.CoinSymbol, coin.placeholder, coin.CustomID != ""
	coinsMu.RUnlock()

	chosen := def
	if strings.TrimSpace(nodeURL) != "" {
		u, err := checkedHTTPURL(nodeURL)
		if err != nil {
			return err
		}
		chosen = u
	}
	found, err := discoverCoin(coin.ID, chosen)
	if err != nil {
		if chosen != def {
			return fmt.Errorf("the node did not answer: %w", err)
		}
		found = nil
	}
	if found != nil && !placeholder && !custom && !strings.EqualFold(found.CoinSymbol, symbol) {
		return fmt.Errorf("that node serves %s, not %s", found.CoinSymbol, symbol)
	}

	coinsMu.Lock()
	coin.remoteNodeURL = chosen
	if found != nil && placeholder {
		coin.CoinName, coin.CoinSymbol, coin.HoursName = found.CoinName, found.CoinSymbol, found.HoursName
		coin.PriceTickerID, coin.PriceTickerSource, coin.CoinExplorer = found.PriceTickerID, found.PriceTickerSource, found.CoinExplorer
		coin.placeholder = false
	}
	coinsMu.Unlock()

	if chosen == def {
		delete(n.saved.Nodes, def)
	} else {
		if n.saved.Nodes == nil {
			n.saved.Nodes = map[string]string{}
		}
		n.saved.Nodes[def] = chosen
	}
	log.Printf("[COIN] %s now reads %s", symbol, chosen) //nolint:gosec // a node URL the wallet's user chose
	return nil
}

// changeElectrum replaces Bitcoin's Electrum servers.
func (n *nodeChoices) changeElectrum(list string) error {
	servers := electrumServerList(list)
	if strings.TrimSpace(list) == "" {
		servers = n.defaultElectrum
	}
	for _, s := range servers {
		if !strings.HasPrefix(s, "ssl://") && !strings.HasPrefix(s, "tcp://") {
			return fmt.Errorf("not an ssl:// or tcp:// Electrum server: %q", s)
		}
	}
	if len(servers) == 0 {
		return errors.New("give at least one Electrum server")
	}
	if err := n.electrum.ServersSet(servers); err != nil {
		return err
	}
	if slices.Equal(servers, n.defaultElectrum) {
		n.saved.Electrum = nil
	} else {
		n.saved.Electrum = servers
	}
	return nil
}

// nodeURL is the node coin c is proxied to.
func (c *discoveredCoin) nodeURL() string {
	coinsMu.RLock()
	defer coinsMu.RUnlock()
	return c.remoteNodeURL
}

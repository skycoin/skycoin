package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/btc"
	"github.com/skycoin/skycoin/src/wallet"
)

// fakeFiberNode answers a node's health as ticker, hands out csrf as its CSRF
// token, and records the paths and tokens of the requests it is sent.
type fakeFiberNode struct {
	*httptest.Server
	mu     sync.Mutex
	paths  []string
	tokens []string
}

func newFakeFiberNode(t *testing.T, ticker, csrf string) *fakeFiberNode {
	n := &fakeFiberNode{}
	n.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		n.paths = append(n.paths, r.Method+" "+r.URL.Path)
		n.tokens = append(n.tokens, r.Header.Get("X-CSRF-Token"))
		n.mu.Unlock()
		switch r.URL.Path {
		case "/api/v1/health":
			_, _ = w.Write([]byte(`{"fiber":{"name":"` + strings.ToLower(ticker) + `","display_name":"Coin ` + ticker + `","ticker":"` + ticker + `"}}`)) //nolint:errcheck
		case "/api/v1/csrf":
			_, _ = w.Write([]byte(`{"csrf_token":"` + csrf + `"}`)) //nolint:errcheck
		default:
			_, _ = w.Write([]byte(`{}`)) //nolint:errcheck
		}
	}))
	t.Cleanup(n.Close)
	return n
}

func (n *fakeFiberNode) saw(method, path string) (bool, string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for i, p := range n.paths {
		if p == method+" "+path {
			return true, n.tokens[i]
		}
	}
	return false, ""
}

type nodeRig struct {
	mux      *http.ServeMux
	dir      string
	electrum *btc.FailoverElectrum
	table    *coinTable
}

func newNodeRig(t *testing.T, dir string, defaultNode string) nodeRig {
	old := walletDirs
	walletDirs = []string{dir}
	t.Cleanup(func() { walletDirs = old })
	electrum, err := btc.NewFailoverElectrum([]string{"ssl://a.example:50002", "ssl://b.example:50002"}, nil)
	require.NoError(t, err)
	coins := []*discoveredCoin{
		{ID: 0, CoinName: "Skycoin", CoinSymbol: "SKY", CoinType: "skycoin", NodeURL: "/coin/0", remoteNodeURL: defaultNode, defaultNodeURL: defaultNode},
		{ID: 1, CoinName: "Bitcoin", CoinSymbol: "BTC", CoinType: "bitcoin", NodeURL: "/coin/1"},
	}
	table := &coinTable{coins: coins, eth: map[int]*ethHandler{}, btc: map[int]*btcHandler{}, wlt: map[int][]*wallet.Service{}}
	nodes := newNodeChoices(table, electrum)
	require.NoError(t, nodes.load())
	mux := http.NewServeMux()
	routeCoins(mux, table, newCustomCoins(table), nodes, coins)
	mountUIs(mux, initGUIFS())
	return nodeRig{mux: mux, dir: dir, electrum: electrum, table: table}
}

func (rig nodeRig) serve(method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if strings.HasPrefix(body, "{") {
		req.Header.Set("Content-Type", "application/json")
	} else if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rig.mux.ServeHTTP(rec, req)
	return rec
}

func (rig nodeRig) list(t *testing.T) map[int]nodeURLBody {
	t.Helper()
	rec := rig.serve(http.MethodGet, "/api/v1/coins/nodes", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var got struct {
		Nodes []nodeURLBody `json:"nodes"`
		Saved bool          `json:"saved"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.True(t, got.Saved)
	out := map[int]nodeURLBody{}
	for _, n := range got.Nodes {
		out[n.ID] = n
	}
	return out
}

func TestNodeURLs(t *testing.T) {
	a := newFakeFiberNode(t, "SKY", "token-a")
	b := newFakeFiberNode(t, "SKY", "token-b")
	other := newFakeFiberNode(t, "MYC", "token-c")
	dir := t.TempDir()
	rig := newNodeRig(t, dir, a.URL)

	nodes := rig.list(t)
	require.Equal(t, nodeURLBody{ID: 0, NodeURL: a.URL, DefaultNodeURL: a.URL}, nodes[0])
	require.Equal(t, "ssl://a.example:50002,ssl://b.example:50002", nodes[1].NodeURL)

	// A node of another coin, a node that does not answer and a URL that is
	// not http are refused, and the coin keeps its node.
	for _, bad := range []string{other.URL, "http://127.0.0.1:1", "ftp://x.example"} {
		rec := rig.serve(http.MethodPut, "/api/v1/coins/nodes", `{"id":0,"node_url":"`+bad+`"}`)
		require.Equal(t, http.StatusBadRequest, rec.Code, bad)
	}
	require.Equal(t, a.URL, rig.list(t)[0].NodeURL)

	rec := rig.serve(http.MethodPut, "/api/v1/coins/nodes", `{"id":0,"node_url":"`+b.URL+`/"}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, b.URL, rig.list(t)[0].NodeURL)

	// Both API routes of the coin now reach b, and a write carries b's CSRF
	// token, which the proxy fetches from b.
	require.Equal(t, http.StatusOK, rig.serve(http.MethodGet, "/coin/0/api/v1/blockchain/metadata", "").Code)
	require.Equal(t, http.StatusOK, rig.serve(http.MethodGet, "/api/v1/network/connections", "").Code)
	require.Equal(t, http.StatusOK, rig.serve(http.MethodPost, "/coin/0/api/v1/injectTransaction", `{"rawtx":"00"}`).Code)
	seen, _ := b.saw(http.MethodGet, "/api/v1/blockchain/metadata")
	require.True(t, seen)
	seen, _ = b.saw(http.MethodGet, "/api/v1/network/connections")
	require.True(t, seen)
	seen, token := b.saw(http.MethodPost, "/api/v1/injectTransaction")
	require.True(t, seen)
	require.Equal(t, "token-b", token)
	seen, _ = a.saw(http.MethodPost, "/api/v1/injectTransaction")
	require.False(t, seen)

	// Electrum servers: a list replaces them, a server that is not ssl:// or
	// tcp:// is refused.
	rec = rig.serve(http.MethodPut, "/api/v1/coins/nodes", `{"id":1,"node_url":"https://x.example"}`)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	rec = rig.serve(http.MethodPut, "/api/v1/coins/nodes", `{"id":1,"node_url":"tcp://c.example:50001, ssl://d.example:50002"}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"tcp://c.example:50001", "ssl://d.example:50002"}, rig.electrum.Servers())

	// A restart reads the choices back from the wallet directory.
	saved, err := os.ReadFile(filepath.Join(dir, nodeURLsFile)) //nolint:gosec // the test's own temporary directory
	require.NoError(t, err)
	require.Contains(t, string(saved), b.URL)
	again := newNodeRig(t, dir, a.URL)
	require.Equal(t, b.URL, again.list(t)[0].NodeURL)
	require.Equal(t, []string{"tcp://c.example:50001", "ssl://d.example:50002"}, again.electrum.Servers())

	// Going back to the defaults removes the file.
	require.Equal(t, http.StatusOK, again.serve(http.MethodPut, "/api/v1/coins/nodes", `{"id":0,"node_url":""}`).Code)
	require.Equal(t, http.StatusOK, again.serve(http.MethodPut, "/api/v1/coins/nodes", `{"id":1,"node_url":""}`).Code)
	require.Equal(t, a.URL, again.list(t)[0].NodeURL)
	_, err = os.Stat(filepath.Join(dir, nodeURLsFile))
	require.True(t, os.IsNotExist(err))
}

// The ui2 nodes page lists the coins and changes a node through the API.
func TestUI2Nodes(t *testing.T) {
	a := newFakeFiberNode(t, "SKY", "token-a")
	b := newFakeFiberNode(t, "SKY", "token-b")
	rig := newNodeRig(t, t.TempDir(), a.URL)

	body := rig.serve(http.MethodGet, "/coins", "").Body.String()
	require.Contains(t, body, `href="coins/nodes"`)

	body = rig.serve(http.MethodGet, "/coins/nodes", "").Body.String()
	require.Contains(t, body, "Skycoin (SKY)")
	require.Contains(t, body, `value="`+a.URL+`"`)
	require.Contains(t, body, "ssl://a.example:50002,ssl://b.example:50002")
	require.NotContains(t, body, `name="default"`, "no coin has left its default")

	rec := rig.serve(http.MethodPost, "/coins/nodes", url.Values{"id": {"0"}, "node_url": {b.URL}}.Encode())
	require.Equal(t, "nodes?done=node", rec.Header().Get("HX-Redirect"), rec.Body.String())
	body = rig.serve(http.MethodGet, "/coins/nodes?done=node", "").Body.String()
	require.Contains(t, body, `value="`+b.URL+`"`)
	require.Contains(t, body, `name="default"`)
	require.Contains(t, body, "The node has been changed.")

	rec = rig.serve(http.MethodPost, "/coins/nodes", url.Values{"id": {"0"}, "node_url": {"http://127.0.0.1:1"}}.Encode())
	require.Empty(t, rec.Header().Get("HX-Redirect"))
	require.Contains(t, rec.Body.String(), "the node did not answer")

	rec = rig.serve(http.MethodPost, "/coins/nodes", url.Values{"id": {"0"}, "node_url": {b.URL}, "default": {"1"}}.Encode())
	require.Equal(t, "nodes?done=node", rec.Header().Get("HX-Redirect"))
	require.Equal(t, a.URL, rig.table.coins[0].nodeURL())
}

package integration_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/skycoin-lite/liteclient"
	"github.com/skycoin/skycoin/src/ui2"
)

/* Drives the ui2 pages of a running `skycoin web` whose node is on a
throwaway chain, as static/bw.js does for a wallet kept in the browser. The
keys are derived and the transactions signed with skycoin-lite's liteclient,
the code the wasm cipher exports to bw.js. ci-scripts/web-wallet-joint-e2e.sh
and ci-scripts/web-wallet-send-e2e.sh start the chain and run these tests.

Set SKYCOIN_WALLET_E2E=1 to enable them.
Set SKYCOIN_WALLET_HOST to the web wallet's address, such as http://127.0.0.1:6433.
*/

func walletHost(t *testing.T) *url.URL {
	if os.Getenv("SKYCOIN_WALLET_E2E") != "1" {
		t.Skip("web wallet e2e tests are disabled, set SKYCOIN_WALLET_E2E=1")
	}
	host := os.Getenv("SKYCOIN_WALLET_HOST")
	require.NotEmpty(t, host, "SKYCOIN_WALLET_HOST is not set")
	u, err := url.Parse(strings.TrimSuffix(host, "/") + "/")
	require.NoError(t, err)
	return u
}

func env(t *testing.T, name string) string {
	t.Helper()
	v := os.Getenv(name)
	require.NotEmpty(t, v, name+" is not set")
	return v
}

// walletSite is the web wallet as the browser sees it.
type walletSite struct {
	t    *testing.T
	base *url.URL
}

func (s walletSite) url(p string) string { return s.base.ResolveReference(&url.URL{Path: p}).String() }

func (s walletSite) get(p string) string {
	s.t.Helper()
	resp, err := http.Get(s.url(p)) //nolint:gosec,noctx // the test's own server
	require.NoError(s.t, err)
	defer resp.Body.Close() //nolint:errcheck
	body, err := io.ReadAll(resp.Body)
	require.NoError(s.t, err)
	require.Equal(s.t, http.StatusOK, resp.StatusCode, p)
	return string(body)
}

// post sends a form as htmx does, with a fresh CSRF token as ui2.js adds.
func (s walletSite) post(p string, form url.Values) string {
	s.t.Helper()
	var tok struct {
		Token string `json:"csrf_token"`
	}
	if resp, err := http.Get(s.url("api/v1/csrf")); err == nil { //nolint:gosec,noctx // the test's own server
		_ = json.NewDecoder(resp.Body).Decode(&tok) //nolint:errcheck // a node without CSRF has no token
		resp.Body.Close()                           //nolint:errcheck,gosec
	}
	req, err := http.NewRequest(http.MethodPost, s.url(p), strings.NewReader(form.Encode())) //nolint:noctx
	require.NoError(s.t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.Header.Set("Origin", strings.TrimSuffix(s.base.String(), "/"))
	if tok.Token != "" {
		req.Header.Set("X-CSRF-Token", tok.Token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(s.t, err)
	defer resp.Body.Close() //nolint:errcheck
	body, err := io.ReadAll(resp.Body)
	require.NoError(s.t, err)
	require.Equal(s.t, http.StatusOK, resp.StatusCode, "%s: %s", p, body)
	return string(body)
}

// attr is the unescaped value of the first attribute name in body.
func attr(t *testing.T, body, name string) string {
	t.Helper()
	m := regexp.MustCompile(name + `="([^"]*)"`).FindStringSubmatch(body)
	require.Len(t, m, 2, "no %s in %s", name, body)
	return html.UnescapeString(m[1])
}

// browserWallet is a deterministic wallet loaded from seed as bw.js stores
// it: its addresses, their keys and the summary it posts.
type browserWallet struct {
	label string
	addrs []liteclient.Address
}

func browserWalletLoad(t *testing.T, label, seed string, n int) browserWallet {
	t.Helper()
	addrs, err := liteclient.GenerateAddresses(hex.EncodeToString([]byte(seed)), n)
	require.NoError(t, err)
	return browserWallet{label: label, addrs: addrs}
}

func (w browserWallet) id() string { return w.addrs[0].Address }

// summary is the public part bw.js posts, with the first n addresses.
func (w browserWallet) summary(t *testing.T, n int) string {
	t.Helper()
	s := ui2.BrowserWallet{ID: w.id(), Label: w.label, Type: "deterministic", Encrypted: true}
	for i, a := range w.addrs[:n] {
		s.Addresses = append(s.Addresses, ui2.BrowserAddress{Address: a.Address, Index: i})
	}
	b, err := json.Marshal(s)
	require.NoError(t, err)
	return string(b)
}

func (w browserWallet) secret(t *testing.T, address string) string {
	t.Helper()
	for _, a := range w.addrs {
		if a.Address == address {
			return a.Secret
		}
	}
	require.Fail(t, "not an address of the wallet", "%s is not in %s", address, w.label)
	return ""
}

// txSign signs the inputs the transaction review asks the browser wallet to
// sign, as bw.js signInputs does: each signature is over
// sha256(inner hash, input hash) and goes in the input's place in the raw
// transaction.
func (w browserWallet) txSign(t *testing.T, review string) string {
	t.Helper()
	var job ui2.BrowserSignJob
	require.NoError(t, json.Unmarshal([]byte(attr(t, review, "data-bw-tx-sign")), &job))
	require.NotEmpty(t, job.Inputs, "nothing for %s to sign", w.label)
	raw := job.Raw
	for _, in := range job.Inputs {
		data, err := hex.DecodeString(job.Inner + in.Hash)
		require.NoError(t, err)
		sum := sha256.Sum256(data)
		sig, err := liteclient.SignHash(hex.EncodeToString(sum[:]), w.secret(t, in.Address))
		require.NoError(t, err)
		start := (4 + 1 + 32 + 4 + in.Index*65) * 2
		raw = raw[:start] + sig + raw[start+130:]
	}
	return raw
}

// rawTx is the hex transaction a page shows in a textarea.
func rawTx(t *testing.T, body string) string {
	t.Helper()
	m := regexp.MustCompile(`<textarea[^>]*>\s*([0-9a-f]{100,})\s*</textarea>`).FindStringSubmatch(body)
	require.Len(t, m, 2, "no raw transaction in %s", body)
	return m[1]
}

// waitFor polls f every second until it holds or timeout passes.
func waitFor(t *testing.T, timeout time.Duration, msg string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(timeout); time.Now().Before(end); time.Sleep(time.Second) {
		if f() {
			return
		}
	}
	require.Fail(t, msg)
}

// browserSite is the web wallet at SKYCOIN_WALLET_HOST, whose node keeps no
// wallets, so the pages keep them in the browser.
func browserSite(t *testing.T) walletSite {
	site := walletSite{t: t, base: walletHost(t)}
	require.Contains(t, site.get(""), `data-bw-page="list"`, "the node keeps wallets, so the pages are not in browser mode")
	return site
}

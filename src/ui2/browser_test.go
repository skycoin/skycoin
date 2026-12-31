package ui2

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/api"
	"github.com/skycoin/skycoin/src/readable"
)

func (f *fakeNode) Balance(addrs []string) (*api.BalanceResponse, error) {
	out := &api.BalanceResponse{Addresses: readable.AddressBalances{}}
	for _, b := range f.balances {
		for _, a := range addrs {
			if p, ok := b.Addresses[a]; ok {
				out.Addresses[a] = p
				out.Confirmed.Coins += p.Confirmed.Coins
				out.Confirmed.Hours += p.Confirmed.Hours
				out.Predicted.Coins += p.Predicted.Coins
				out.Predicted.Hours += p.Predicted.Hours
			}
		}
	}
	return out, nil
}

// browserWallet is the public part bw.js would post for the send fixture's
// wallet, kept in a browser.
func browserWallet(x sendFixture) BrowserWallet {
	return BrowserWallet{
		ID: x.spent, Label: "B", Type: "bip44", Encrypted: true, XPub: "xpub-test",
		Addresses: []BrowserAddress{
			{Address: x.spent, Chain: "external", Index: 0},
			{Address: x.unused, Chain: "external", Index: 1},
			{Address: x.change, Chain: "change", Index: 0},
		},
	}
}

func jsonOf(t *testing.T, v any) string {
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

func TestParseBrowserWallets(t *testing.T) {
	x := sendNode(t)
	w := browserWallet(x)
	ws, err := ParseBrowserWallets(jsonOf(t, []BrowserWallet{w}))
	require.NoError(t, err)
	require.Equal(t, []BrowserWallet{w}, ws)

	bad := w
	bad.Addresses = append([]BrowserAddress{}, w.Addresses...)
	bad.Addresses[1].Address = "nope"
	_, err = ParseBrowserWallets(jsonOf(t, []BrowserWallet{bad}))
	require.Error(t, err)
	bad = w
	bad.ID = x.unused
	_, err = ParseBrowserWallets(jsonOf(t, []BrowserWallet{bad}))
	require.Error(t, err, "the id is the first address")
	_, err = ParseBrowserWallet("{")
	require.Error(t, err)
}

func TestBrowserPages(t *testing.T) {
	x := sendNode(t)
	h := Handler(x.n, Options{})
	require.Contains(t, get(t, h, "/").Body.String(), `href="wallet?id=s.wlt"`, "a node that keeps wallets lists them")

	x.n.browser = true
	body := get(t, h, "/").Body.String()
	require.Contains(t, body, `data-bw-page="list"`)
	require.Contains(t, body, `hx-post="bw/list"`)
	require.Contains(t, get(t, h, "/bw/wallet?id="+x.spent).Body.String(), `data-bw-id="`+x.spent+`"`)

	w := browserWallet(x)
	body = postForm(h, "/bw/list", url.Values{"wallets": {jsonOf(t, []BrowserWallet{w})}}).Body.String()
	require.Contains(t, body, `href="bw/wallet?id=`+x.spent+`"`)
	require.Contains(t, body, "5.000000")

	body = postForm(h, "/bw/wallet/view", url.Values{"wallet": {jsonOf(t, w)}}).Body.String()
	require.Contains(t, body, `data-copy="xpub-test"`)
	require.Contains(t, body, "Account xPub")
	require.Equal(t, 1, strings.Count(body, "Exposed key"))
	require.Contains(t, body, "Move coins")
	require.Contains(t, body, `hx-post="bw/txns"`)

	body = postForm(h, "/bw/txns", url.Values{"wallet": {jsonOf(t, w)}}).Body.String()
	require.Contains(t, body, `id="txns"`)
	require.Equal(t, 1, strings.Count(body, ">Received<"))
	require.Equal(t, 1, strings.Count(body, ">Sent<"), "the change does not make a send a receipt")

	require.Contains(t, postForm(h, "/bw/wallet/view", url.Values{"wallet": {"{}"}}).Body.String(), "could not read")
}

func TestBrowserCreateHasNoNames(t *testing.T) {
	h := Handler(sendNode(t).n, Options{})
	for _, path := range []string{"/bw/new", "/bw/load"} {
		body := get(t, h, path).Body.String()
		i, j := strings.Index(body, `<form id="bw-create"`), strings.Index(body, "</form>")
		form := body[i:]
		form = form[:strings.Index(form, "</form>")]
		require.Positive(t, j)
		require.NotRegexp(t, regexp.MustCompile(`\sname=`), form, "%s: a named field could be submitted", path)
		require.Contains(t, form, `id="bw-password"`)
		require.Contains(t, body, "assets/scripts/wasm_exec.js")
	}
}

func TestBrowserOptionsHaveNoNames(t *testing.T) {
	x := sendNode(t)
	x.n.browser = true
	h := Handler(x.n, Options{})
	body := postForm(h, "/bw/wallet/view", url.Values{"wallet": {jsonOf(t, browserWallet(x))}}).Body.String()
	start := strings.Index(body, `id="wallet-options"`)
	require.Positive(t, start)
	opts := body[start : start+strings.Index(body[start:], "</section>")]
	addrs := body[strings.Index(body, `id="address-ops"`):strings.Index(body, `<table`)]
	for _, op := range []string{"address", "scan"} {
		require.Contains(t, addrs, `data-bw-op="`+op+`"`, "above the address list")
	}
	require.NotRegexp(t, regexp.MustCompile(`\sname=`), addrs, "no address field can be posted")
	for _, op := range []string{"rename", "seed", "password", "reset", "delete"} {
		require.Contains(t, opts, `data-bw-op="`+op+`"`)
	}
	require.NotRegexp(t, regexp.MustCompile(`\sname=`), opts, "no option field can be posted")
	require.NotContains(t, opts, "<form class=\"form\" hx-", "bw.js handles them")

	page := get(t, h, "/bw/wallet?id="+x.spent+"&done=reset").Body.String()
	require.Contains(t, page, "Password successfully changed.")
	require.Contains(t, page, `data-msg-wrong-seed=`)
}

func TestBrowserCreateOptionsAndAppPassword(t *testing.T) {
	x := sendNode(t)
	x.n.browser = true
	h := Handler(x.n, Options{})
	load := get(t, h, "/bw/load").Body.String()
	for _, want := range []string{`<option value="pq">`, `id="bw-temp"`, `id="bw-passphrase"`} {
		require.Contains(t, load, want)
	}
	create := get(t, h, "/bw/new").Body.String()
	require.Contains(t, create, `id="bw-passphrase"`, "a passphrase on create too")
	require.NotContains(t, create, `id="bw-temp"`)
	require.Contains(t, create, `data-bw-erase=`)

	page := get(t, h, "/bw/app-password?done=remove").Body.String()
	require.Contains(t, page, "The app password was removed.")
	for _, op := range []string{"set", "change", "remove"} {
		require.Contains(t, page, `data-bw-app="`+op+`"`)
	}
	require.NotRegexp(t, regexp.MustCompile(`<(input|textarea|select)[^>]*\sname=`), page)
	require.Contains(t, get(t, h, "/settings").Body.String(), `href="bw/app-password"`)

	w := browserWallet(x)
	w.Temporary = true
	body := postForm(h, "/bw/list", url.Values{"wallets": {jsonOf(t, []BrowserWallet{w})}}).Body.String()
	require.Contains(t, body, ">Temporary<")
	body = postForm(h, "/bw/wallet/view", url.Values{"wallet": {jsonOf(t, w)}}).Body.String()
	require.Contains(t, body, `data-bw-op="scan"`)
}

// A bip44 browser wallet with a second account shows its xpub, its own
// address card, and the account in the new address form.
func TestBrowserAccounts(t *testing.T) {
	x := sendNode(t)
	x.n.browser = true
	h := Handler(x.n, Options{})
	w := browserWallet(x)
	w.Accounts = []BrowserAccount{{Index: 0, Name: "Account 0", XPub: "xpub-test"}, {Index: 1, Name: "Savings", XPub: "xpub-one"}}
	w.Addresses = append(w.Addresses, BrowserAddress{Address: x.toFresh, Chain: "external", Index: 0, Account: 1})
	ws, err := ParseBrowserWallets(jsonOf(t, []BrowserWallet{w}))
	require.NoError(t, err)
	require.Equal(t, uint32(1), ws[0].Addresses[3].Account)

	body := postForm(h, "/bw/wallet/view", url.Values{"wallet": {jsonOf(t, w)}}).Body.String()
	require.Contains(t, body, `data-copy="xpub-one"`)
	require.Contains(t, body, "m/44'/8000'/1'")
	require.Contains(t, body, "Savings")
	main := body[strings.Index(body, `id="wallet-options"`):]
	require.Contains(t, main, `data-bw-op="account"`)
	require.Contains(t, body, `<select data-f="account"><option value="0">`)
	require.Contains(t, body, `<option value="1">`)

	// The account's address is in its own card, not in account 0's list.
	accts := body[strings.Index(body, "<h2>Savings</h2>"):]
	require.Contains(t, accts[:strings.Index(accts, `id="wallet-options"`)], x.toFresh)
	list := body[strings.Index(body, `<h2>Addresses</h2>`):strings.Index(body, "<h2>Savings</h2>")]
	require.NotContains(t, list, x.toFresh)
}

func TestBrowserBackup(t *testing.T) {
	x := sendNode(t)
	x.n.browser = true
	h := Handler(x.n, Options{})
	w := browserWallet(x)
	w.Accounts = []BrowserAccount{{Index: 0}, {Index: 1}}
	other := newAddr()
	w.Addresses = append(w.Addresses, BrowserAddress{Address: other, Chain: "external", Index: 0, Account: 1})

	require.Contains(t, get(t, h, "/settings").Body.String(), `href="backup"`)
	body := get(t, h, "/backup").Body.String()
	require.Contains(t, body, `hx-post="bw/backup"`)
	require.NotContains(t, body, "Wallet directory", "a browser keeps no wallet directory")

	body = postForm(h, "/bw/backup", url.Values{"wallets": {jsonOf(t, []BrowserWallet{w})}}).Body.String()
	name, href := BrowserAddressesFile(w)
	require.Equal(t, "B.txt", name)
	require.Contains(t, body, `download="B.txt"`)
	require.Contains(t, body, `href="`+string(href)+`"`)
	want := strings.Join([]string{x.spent, x.unused, x.change, other}, "\n")
	got, err := url.PathUnescape(strings.TrimPrefix(string(href), "data:text/plain;charset=utf-8,"))
	require.NoError(t, err)
	require.Equal(t, want, got, "every account's addresses, one per line")
	require.Contains(t, body, `href="bw/wallet?id=`+w.ID+`#wallet-options"`)

	require.Contains(t, postForm(h, "/bw/backup", url.Values{"wallets": {"nope"}}).Body.String(), "could not read")
}

// bw.js turns off the .form around each nameless password field on an insecure
// page, so every such field needs one, and the page needs the reason's text.
func TestBrowserInsecureFormLock(t *testing.T) {
	x := sendNode(t)
	x.n.browser = true
	h := Handler(x.n, Options{})
	wallet := url.Values{"wallet": {jsonOf(t, browserWallet(x))}}
	bodies := map[string]string{"view": postForm(h, "/bw/wallet/view", wallet).Body.String()}
	x.n.err = api.NewClientError("403 Forbidden", http.StatusForbidden, "Endpoint is disabled")
	for _, path := range []string{"/bw/new", "/bw/load", "/bw/app-password", "/bw/send?id=" + x.spent, "/tx"} {
		bodies[path] = get(t, h, path).Body.String()
		require.Contains(t, bodies[path], `data-insecure="The browser cannot save a wallet on this page`, path)
		require.Contains(t, bodies[path], `data-insecure-form="This form is turned off`, path)
	}
	password := regexp.MustCompile(`<input type="password"[^>]*>`)
	for path, body := range bodies {
		fields := password.FindAllStringIndex(body, -1)
		require.NotEmpty(t, fields, path)
		for _, at := range fields {
			before := body[:at[0]]
			require.Greater(t, strings.LastIndex(before, `class="form"`), strings.LastIndex(before, "</form>"),
				"%s: %s", path, body[at[0]:at[1]])
		}
	}
	script := get(t, h, "/static/bw.js").Body.String()
	require.Contains(t, script, "getAttribute('data-insecure-form')")
	require.Contains(t, script, "addEventListener('htmx:afterSwap', formsLock)")
}

// Loading a wallet is named after its seed, so it does not read as opening a
// wallet that was saved before.
func TestLoadNamesSeed(t *testing.T) {
	x := sendNode(t)
	node := Handler(x.n, Options{})
	browserNode := sendNode(t).n
	browserNode.browser = true
	browser := Handler(browserNode, Options{})
	for lang, want := range map[string]string{"en": "Restore from seed", "es": "Restaurar desde semilla", "zh": "从种子恢复"} {
		require.Equal(t, want, catalog.T(lang, "create.load-title"))
		require.Equal(t, want, catalog.T(lang, "create.load-button"))
	}
	for name, body := range map[string]string{
		"node list": get(t, node, "/").Body.String(), "node form": get(t, node, "/load").Body.String(),
		"browser list": get(t, browser, "/").Body.String(), "browser form": get(t, browser, "/bw/load").Body.String(),
	} {
		require.Contains(t, body, "Restore from seed", name)
		require.NotContains(t, body, "Load wallet", name)
	}
}

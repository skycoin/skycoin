package integration_test

import (
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

/* Reads the server rendered explorer (src/explorerui) of a running
`skycoin explorer` whose node uses src/api/integration/testdata/blockchain-180.db.
ci-scripts/explorer-e2e.sh starts both and runs these tests.

Set SKYCOIN_EXPLORER_E2E=1 to enable them.
Set SKYCOIN_EXPLORER_HOST to the explorer's address, such as http://127.0.0.1:8621.
*/

func explorerE2EEnabled() bool {
	return os.Getenv("SKYCOIN_EXPLORER_E2E") == "1"
}

func explorerHost(t *testing.T) *url.URL {
	if !explorerE2EEnabled() {
		t.Skip("explorer e2e tests are disabled, set SKYCOIN_EXPLORER_E2E=1")
	}
	host := os.Getenv("SKYCOIN_EXPLORER_HOST")
	require.NotEmpty(t, host, "SKYCOIN_EXPLORER_HOST is not set")
	u, err := url.Parse(strings.TrimSuffix(host, "/") + "/")
	require.NoError(t, err)
	return u
}

// htmlNode is an element, or a text node when tag is empty.
type htmlNode struct {
	tag   string
	attrs map[string]string
	kids  []*htmlNode
	text  string
}

// htmlParse reads the well formed HTML that templ writes. encoding/xml in its
// HTML mode is enough for it, so the tests need no new dependency.
func htmlParse(r io.Reader) (*htmlNode, error) {
	d := xml.NewDecoder(r)
	d.Strict = false
	d.AutoClose = xml.HTMLAutoClose
	d.Entity = xml.HTMLEntity
	root := &htmlNode{tag: "#document"}
	stack := []*htmlNode{root}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return root, nil
		}
		if err != nil {
			return nil, err
		}
		top := stack[len(stack)-1]
		switch tok := tok.(type) {
		case xml.StartElement:
			n := &htmlNode{tag: strings.ToLower(tok.Name.Local), attrs: map[string]string{}}
			for _, a := range tok.Attr {
				n.attrs[strings.ToLower(a.Name.Local)] = a.Value
			}
			top.kids = append(top.kids, n)
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			top.kids = append(top.kids, &htmlNode{text: string(tok)})
		}
	}
}

func (n *htmlNode) classed(class string) bool {
	for _, c := range strings.Fields(n.attrs["class"]) {
		if c == class {
			return true
		}
	}
	return false
}

// match is a simple selector: a tag, an id, classes and attributes such as
// "a.-link", "#content", "a[rel=prev]" or "div.-row.-xs-only".
func (n *htmlNode) match(sel string) bool {
	if n.tag == "" {
		return false
	}
	var attrs []string
	if i := strings.Index(sel, "["); i >= 0 {
		attrs = strings.Split(strings.Trim(sel[i:], "[]"), "][")
		sel = sel[:i]
	}
	parts := strings.Split(sel, ".")
	tag, id, withID := strings.Cut(parts[0], "#")
	if tag != "" && tag != n.tag {
		return false
	}
	if withID && n.attrs["id"] != id {
		return false
	}
	for _, c := range parts[1:] {
		if !n.classed(c) {
			return false
		}
	}
	for _, a := range attrs {
		k, v, _ := strings.Cut(a, "=")
		if n.attrs[k] != v {
			return false
		}
	}
	return true
}

// all returns the descendants matching a space separated chain of simple
// selectors, in document order, like querySelectorAll.
func (n *htmlNode) all(chain string) []*htmlNode {
	sels := strings.Fields(chain)
	found := []*htmlNode{n}
	for _, sel := range sels {
		var next []*htmlNode
		seen := map[*htmlNode]bool{}
		for _, f := range found {
			f.walk(func(d *htmlNode) {
				if d != f && !seen[d] && d.match(sel) {
					seen[d] = true
					next = append(next, d)
				}
			})
		}
		found = next
	}
	return found
}

// children returns the direct child elements matching one simple selector.
func (n *htmlNode) children(sel string) []*htmlNode {
	var out []*htmlNode
	for _, k := range n.kids {
		if k.match(sel) {
			out = append(out, k)
		}
	}
	return out
}

func (n *htmlNode) walk(f func(*htmlNode)) {
	f(n)
	for _, k := range n.kids {
		k.walk(f)
	}
}

// textContent is the visible text with spaces collapsed.
func (n *htmlNode) textContent() string {
	var b strings.Builder
	n.walk(func(d *htmlNode) {
		if d.tag == "" {
			b.WriteString(d.text)
		}
	})
	return strings.Join(strings.Fields(strings.ReplaceAll(b.String(), " ", " ")), " ")
}

// explorerPage is one fetched page.
type explorerPage struct {
	url    *url.URL
	status int
	doc    *htmlNode
}

func explorerClient(follow bool) *http.Client {
	c := &http.Client{Timeout: 30 * time.Second}
	if !follow {
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return c
}

// pageGet fetches a path below the explorer root, following redirects.
func pageGet(t *testing.T, path string) *explorerPage {
	return pageGetURL(t, explorerURL(t, path))
}

func pageGetURL(t *testing.T, u *url.URL) *explorerPage {
	t.Helper()
	resp, err := explorerClient(true).Get(u.String())
	require.NoError(t, err)
	defer func() { require.NoError(t, resp.Body.Close()) }()
	doc, err := htmlParse(resp.Body)
	require.NoError(t, err, u.String())
	return &explorerPage{url: resp.Request.URL, status: resp.StatusCode, doc: doc}
}

// redirectGet fetches a path and returns the status and the resolved Location.
func redirectGet(t *testing.T, path string) (int, *url.URL) {
	t.Helper()
	u := explorerURL(t, path)
	resp, err := explorerClient(false).Get(u.String())
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	loc, err := resp.Location()
	if err != nil {
		return resp.StatusCode, nil
	}
	return resp.StatusCode, loc
}

// linkFollow fetches what a link on the page points at. Links are relative to
// the page's <base>, as in a browser.
func (p *explorerPage) linkFollow(t *testing.T, a *htmlNode) *explorerPage {
	t.Helper()
	href, ok := a.attrs["href"]
	require.True(t, ok, "link has no href")
	base := p.url
	if b := p.doc.all("base"); len(b) > 0 {
		bu, err := url.Parse(b[0].attrs["href"])
		require.NoError(t, err)
		base = base.ResolveReference(bu)
	}
	ref, err := url.Parse(href)
	require.NoError(t, err)
	return pageGetURL(t, base.ResolveReference(ref))
}

// one returns the single first match of a selector chain and fails when
// nothing matches.
func (p *explorerPage) one(t *testing.T, chain string) *htmlNode {
	t.Helper()
	found := p.doc.all(chain)
	require.NotEmpty(t, found, "nothing matches %q on %s", chain, p.url)
	return found[0]
}

func (p *explorerPage) text(t *testing.T, chain string) string {
	t.Helper()
	return p.one(t, chain).textContent()
}

// numberLeading is the number a text starts with, without thousands commas,
// as the specs read "999,990 SKY" or "+100 SKY".
func numberLeading(t *testing.T, s string) float64 {
	t.Helper()
	f := strings.Fields(s)
	require.NotEmpty(t, f, "no number in %q", s)
	v, err := strconv.ParseFloat(strings.ReplaceAll(f[0], ",", ""), 64)
	require.NoError(t, err, "no number in %q", s)
	return v
}

// timeValid checks a <time> the way the specs check a date: it has a machine
// readable moment and shows a readable date.
func timeValid(t *testing.T, n *htmlNode) {
	t.Helper()
	tm := n.all("time")
	require.NotEmpty(t, tm, "no <time> in %q", n.textContent())
	_, err := time.Parse(time.RFC3339, tm[0].attrs["datetime"])
	require.NoError(t, err)
	_, err = time.Parse("2006-01-02 15:04:05", tm[0].textContent())
	require.NoError(t, err, "shown date %q", tm[0].textContent())
}

// detailsRows are the labeled rows of the page's details table.
func (p *explorerPage) detailsRows(t *testing.T) []*htmlNode {
	t.Helper()
	return p.one(t, ".element-details").children(".-row")
}

func rowValue(t *testing.T, row *htmlNode) string {
	t.Helper()
	v := row.children(".value")
	require.Len(t, v, 1)
	return v[0].textContent()
}

// txLinks are the addresses in one column of a transaction box, 0 for the
// inputs and 1 for the outputs, joined as the specs join them.
func txLinks(t *testing.T, tx *htmlNode, column int) string {
	t.Helper()
	cols := tx.all(".-data .cols2")
	require.NotEmpty(t, cols)
	sides := cols[0].children("div")
	require.Len(t, sides, 2)
	var addrs []string
	for _, a := range sides[column].all("a.-link") {
		addrs = append(addrs, a.textContent())
	}
	return strings.Join(addrs, ",")
}

// balanceSum adds every coin and hour figure in the page's transaction boxes,
// which is what the specs' "coins amount" adds up.
func balanceSum(t *testing.T, p *explorerPage) float64 {
	t.Helper()
	var sum float64
	for _, b := range p.doc.all(".-balance") {
		var parts []string
		for _, k := range b.kids {
			if !k.match("span.-transparent") {
				parts = append(parts, k.textContent())
			}
		}
		sum += numberLeading(t, strings.Join(parts, ""))
	}
	return sum
}

func (p *explorerPage) title(t *testing.T) string {
	t.Helper()
	return p.text(t, ".element-details-wrapper h1")
}

func (p *explorerPage) message(t *testing.T) string {
	t.Helper()
	return p.text(t, "#content .message")
}

// explorerURL resolves a path and query below the explorer root.
func explorerURL(t *testing.T, path string) *url.URL {
	t.Helper()
	ref, err := url.Parse(strings.TrimPrefix(path, "/"))
	require.NoError(t, err)
	return explorerHost(t).ResolveReference(ref)
}

// first is the first descendant matching a selector chain. It fails the test
// when nothing matches.
func (n *htmlNode) first(t *testing.T, chain string) *htmlNode {
	t.Helper()
	found := n.all(chain)
	require.NotEmpty(t, found, "nothing matches %q", chain)
	return found[0]
}

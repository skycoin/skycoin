package commands

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/skycoin/skycoin/src/explorerui"
)

// assetRef finds the files a page or stylesheet loads: icons, stylesheets,
// search.xml, scripts, images, the link preview image and CSS url() values.
var assetRef = regexp.MustCompile(`(?:<link rel="(?:icon|stylesheet|search)"[^>]*href|<script [^>]*src|<img [^>]*src|<meta property="og:image" content)="([^"]+)"|url\('([^':]+)'\)`)

// nodeStubServe answers the node API with empty results.
func nodeStubServe(t *testing.T) *httptest.Server {
	t.Helper()
	reply := func(w io.Writer, s string) {
		if _, err := io.WriteString(w, s); err != nil {
			t.Error(err)
		}
	}
	node := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/csrf":
			http.NotFound(w, r) // CSRF off, as api.Client.CSRF allows
		case strings.HasPrefix(r.URL.Path, "/api/v2/"):
			reply(w, `{"data":{}}`)
		case r.URL.Path == "/api/v1/pendingTxs", r.URL.Path == "/api/v1/transactions", r.URL.Path == "/api/v1/address_uxouts":
			reply(w, `[]`)
		default:
			reply(w, `{}`)
		}
	}))
	t.Cleanup(node.Close)
	return node
}

// TestUIRoutesWithoutAngular serves the explorer, which has no Angular build,
// and fetches every file the ui pages load.
func TestUIRoutesWithoutAngular(t *testing.T) {
	node := nodeStubServe(t)

	mux := http.NewServeMux()
	ui := explorerui.Handler(explorerui.NewClient(node.URL+"/"), explorerui.Options{})
	uiRoutesAdd(mux.Handle, ui)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	get := func(u string) (int, string) {
		t.Helper()
		resp, err := http.Get(u) //nolint:gosec // the test server's own URL
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(b)
	}

	pages := []string{
		"/app/blocks/1",
		"/app/address/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8/1",
		"/app/unconfirmedtransactions",
	}
	want := map[string]bool{
		// Browsers and crawlers ask for these whatever the page links.
		srv.URL + "/favicon.ico": true,
		srv.URL + "/search.xml":  true,
	}
	for _, p := range pages {
		pageURL, err := url.Parse(srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		_, body := get(pageURL.String())
		base := pageURL
		if m := regexp.MustCompile(`<base href="([^"]+)"`).FindStringSubmatch(body); m != nil {
			base = pageURL.ResolveReference(&url.URL{Path: m[1]})
		}
		for _, m := range assetRef.FindAllStringSubmatch(body, -1) {
			ref, err := url.Parse(m[1] + m[2])
			if err != nil {
				t.Fatal(err)
			}
			if u := base.ResolveReference(ref); strings.HasPrefix(u.String(), srv.URL) {
				want[u.String()] = true
			}
		}
	}
	if !want[srv.URL+"/"+explorerui.Asset(context.Background(), "qrcode.min.js")] {
		t.Error("the address page did not load qrcode.min.js, so the node stub no longer renders it")
	}

	// Stylesheets load fonts and images of their own.
	for u := range want {
		if !strings.Contains(u, ".css") {
			continue
		}
		cssURL, err := url.Parse(u)
		if err != nil {
			t.Fatal(err)
		}
		_, body := get(u)
		for _, m := range assetRef.FindAllStringSubmatch(body, -1) {
			ref, err := url.Parse(m[1] + m[2])
			if err != nil {
				t.Fatal(err)
			}
			want[cssURL.ResolveReference(ref).String()] = true
		}
	}

	for u := range want {
		if code, _ := get(u); code != http.StatusOK {
			t.Errorf("%s: %d, want 200 without the Angular build", strings.TrimPrefix(u, srv.URL), code)
		}
	}
	if !want[srv.URL+"/"+explorerui.Asset(context.Background(), "img/og-skycoin.png")] {
		t.Error("the pages have no link preview image, so the node stub is not Skycoin")
	}
	for _, p := range []string{"/assets/fonts/x.woff2", "/main.js", "/index.html"} {
		if code, body := get(srv.URL + p); code != http.StatusNotFound || !strings.Contains(body, "Page not found") {
			t.Errorf("%s: %d, want the ui's 404 page", p, code)
		}
	}
	if len(want) < 10 {
		t.Errorf("found %d assets, want the stylesheet, scripts, icons and images", len(want))
	}
}

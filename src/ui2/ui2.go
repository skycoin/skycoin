// Package ui2 src/ui2/ui2.go c3-ui-wallet
//
// Package ui2 is a server rendered wallet GUI built with templ and htmx. It
// sits beside the Angular wallet and reads the node through its REST API
// client, so any host holding an api.Client can serve it.
//
// Never use html/template or text/template here: they panic under TinyGo.
package ui2

import (
	"context"
	"embed"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
)

//go:generate go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate
//go:generate goimports -w -local github.com/skycoin/skycoin .

// HTMXVersion is the vendored static/htmx.min.js, the same file skywire's ui2
// serves.
const HTMXVersion = "2.0.11"

//go:embed static
var static embed.FS

var staticFS, _ = fs.Sub(static, "static") //nolint:errcheck // fails only for an invalid path

var assets = NewAssets(staticFS)

// Asset is the URL of a static file, relative to the page's <base>, carrying
// its content hash so it can be cached for good.
func Asset(name string) string {
	return assets.URL(name)
}

// BaseFor is the relative path from a request path, as seen below the mount
// point, back to the mount point. Every URL in a page is relative to it.
func BaseFor(path string) string {
	n := strings.Count(path, "/") - 1
	if n <= 0 {
		return "./"
	}
	return strings.Repeat("../", n)
}

// Page is what every page and fragment needs to render.
type Page struct {
	Base string
	Lang string
	Root string
	// Build is the BuildID the page was served with.
	Build string
	// Coin is the coin the pages are about, and Coins every coin the host
	// offers, when it serves several.
	Coin  *Coin
	Coins []Coin
	// Card is the absolute URL of the link preview image, empty when unknown.
	Card string
	// Price is where the page reads the USD price of its coin. Its ID is
	// empty when the coin has none.
	Price PriceTicker
}

// Gateway is the gateway of the page's coin, empty for a Skycoin or fiber coin.
func (p *Page) Gateway() string {
	if p.Coin == nil {
		return ""
	}
	return p.Coin.Gateway()
}

type pageKey struct{}

func with(ctx context.Context, p Page) context.Context {
	return context.WithValue(ctx, pageKey{}, &p)
}

// From is the Page in ctx, or an English page rooted at "./".
func From(ctx context.Context) *Page {
	if p, ok := ctx.Value(pageKey{}).(*Page); ok {
		return p
	}
	return &Page{Base: "./", Lang: "en"}
}

// T translates key into the page language. args are name, value pairs that
// fill {{ name }} placeholders.
func T(ctx context.Context, key string, args ...string) string {
	return catalog.T(From(ctx).Lang, key, args...)
}

// CardURL is the absolute URL of the link preview image asset, which chat
// apps need. base is the page's Base and origin its public scheme://host. It
// is empty when origin is.
func CardURL(origin, requestURI, base, asset string) string {
	if origin == "" {
		return ""
	}
	page, err := url.Parse(origin + requestURI)
	if err != nil {
		return ""
	}
	rel, err := url.Parse(base + asset)
	if err != nil {
		return ""
	}
	return page.ResolveReference(rel).String()
}

// RequestOrigin is the scheme://host the request was made to.
func RequestOrigin(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = h
	}
	return scheme + "://" + host
}

// PriceTicker names where the browser reads a coin's USD price, as the
// Angular wallet's price.service.ts did: a coin id at coinpaprika or coingecko.
type PriceTicker struct {
	ID     string
	Source string
}

// SourceName is "coingecko" or "coinpaprika", the source the price is read
// from. Any other source falls back to coinpaprika, as in the Angular wallet.
func (t PriceTicker) SourceName() string {
	if t.Source == "coingecko" {
		return "coingecko"
	}
	return "coinpaprika"
}

// faviconServe answers /favicon.ico, which browsers ask for at the root
// whatever a page links.
func faviconServe(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, assets, "favicon.ico")
}

// cipherRoutesAdd serves the cipher wasm and its loader where the pages load
// them when Handler is mounted at the site root.
func cipherRoutesAdd(mux *http.ServeMux) {
	mux.HandleFunc("/assets/scripts/skycoin-lite.wasm", cipherwasm.ModuleServe)
	mux.HandleFunc("/assets/scripts/wasm_exec.js", cipherwasm.LoaderServe)
}

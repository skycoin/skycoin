package ui2

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestOwnAssets fetches every file a page and its stylesheet load from the
// pages' own handler, so none comes from the Angular wallet's build. Only the
// cipher wasm and its loader are left to the host, at the site root.
func TestOwnAssets(t *testing.T) {
	x := sendNode(t)
	x.n.browser = true
	h := Handler(x.n, Options{})
	body := get(t, h, "/bw/wallet?id="+x.spent).Body.String()
	css := get(t, h, "/static/ui2.css").Body.String()
	bw := get(t, h, "/static/bw.js").Body.String()

	host := map[string]bool{"assets/scripts/wasm_exec.js": true, "assets/scripts/skycoin-lite.wasm": true}
	urls := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:src|href|data-qr-script)="([^"#]+)"`).FindAllStringSubmatch(body, -1) {
		urls[strings.Split(m[1], "?")[0]] = true
	}
	for _, m := range regexp.MustCompile(`url\('([^']+)'\)`).FindAllStringSubmatch(css, -1) {
		urls["static/"+m[1]] = true
	}
	for _, m := range regexp.MustCompile(`fetch\('([^']+)'\)`).FindAllStringSubmatch(bw, -1) {
		urls[m[1]] = true
	}
	require.True(t, urls["static/favicon.ico"] && urls["static/icon-192.png"] && urls["static/qrcode.min.js"], urls)
	require.True(t, urls["static/fonts/MaterialIcons-Regular.woff2"] && urls["static/bip39-word-list.json"], urls)

	for u := range urls {
		if !strings.HasPrefix(u, "static/") && !strings.HasPrefix(u, "assets/") && u != "favicon.ico" {
			continue
		}
		if host[strings.TrimPrefix(u, "./")] {
			continue
		}
		require.False(t, strings.HasPrefix(u, "assets/"), "%s comes from the Angular wallet's build", u)
		rr := get(t, h, "/"+u)
		require.Equal(t, http.StatusOK, rr.Code, u)
		require.NotEmpty(t, rr.Body.Len(), u)
	}

	rr := get(t, h, "/favicon.ico")
	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, get(t, h, "/static/favicon.ico").Body.String(), rr.Body.String())
}

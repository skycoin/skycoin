package ui2

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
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

func TestCipherRoutes(t *testing.T) {
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, err := zw.Write([]byte("\x00asm"))
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	cipherwasm.Register(gz.Bytes(), []byte("// loader"))
	defer cipherwasm.Register(nil, nil)
	h := Handler(testNode(), Options{Classic: "ignored/"})
	rr := get(t, h, "/assets/scripts/wasm_exec.js")
	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, "// loader", rr.Body.String())
	require.Equal(t, "\x00asm", get(t, h, "/assets/scripts/skycoin-lite.wasm").Body.String())

	body := get(t, h, "/").Body.String()
	require.NotContains(t, body, "ignored/", "the Angular wallet is gone, so Classic is not linked")
	require.NotContains(t, body, "angular/")

	for p, own := range map[string]bool{
		"/coins": true, "/coins/nodes": true, "/favicon.ico": true, "/static/ui2.css": true,
		"/assets/scripts/wasm_exec.js": true, "/": false, "/send": false, "/assets/x": false,
	} {
		require.Equal(t, own, hostPath(p), p)
	}
}

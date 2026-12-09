package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/api"
	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
)

func TestMountUIs(t *testing.T) {
	var asked []string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		var h api.HealthResponse
		h.CoinName, h.Version.Version = "skycoin", "0.28.8"
		h.BlockchainMetadata.Head.BkSeq = 4321
		switch r.URL.Path {
		case "/api/v1/health":
			_ = json.NewEncoder(w).Encode(h) //nolint:errcheck
		case "/api/v1/blockchain/progress":
			_, _ = w.Write([]byte(`{"current":4321,"highest":4321,"peers":[]}`)) //nolint:errcheck
		case "/api/v1/network/connections":
			_, _ = w.Write([]byte(`{"connections":[]}`)) //nolint:errcheck
		default:
			http.NotFound(w, r)
		}
	})
	mountUIs(mux)
	h := sameOriginWrites(mux)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/status", nil))
	require.Equal(t, http.StatusOK, rr.Code)
	require.Contains(t, rr.Body.String(), "4321", "the page reads the node through the /api proxy")
	require.Contains(t, asked, "/api/v1/health")

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, rr.Code)
	require.True(t, strings.Contains(rr.Body.String(), `data-bw-page="list"`), "a node without the wallet API gets the browser wallets")

	req := httptest.NewRequest(http.MethodPost, "/bw/send/inject", strings.NewReader("rawtx=00"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	require.Equal(t, http.StatusForbidden, rr.Code, "the same-origin check covers the pages")
}

// The pages are at the root with their own assets and the cipher, and the
// paths the pages and the Angular wallet were at move to the root.
func TestMountUIsPaths(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", http.NotFound)
	mountUIs(mux)
	cipherwasm.Register([]byte("gz"), []byte("// loader"))
	defer cipherwasm.Register(nil, nil)

	for _, tc := range []struct {
		path, want, location string
		code                 int
	}{
		{path: "/favicon.ico", code: http.StatusOK},
		{path: "/assets/scripts/wasm_exec.js", want: "// loader", code: http.StatusOK},
		{path: "/ngsw-worker.js", want: "unregister", code: http.StatusOK},
		{path: "/angular/ngsw-worker.js", want: "unregister", code: http.StatusOK},
		{path: "/angular/", location: "/", code: http.StatusMovedPermanently},
		{path: "/angular/main.js", location: "/", code: http.StatusMovedPermanently},
		{path: "/ui2/wallet?id=a", location: "/wallet?id=a", code: http.StatusMovedPermanently},
		{path: "/ui2/", location: "/", code: http.StatusMovedPermanently},
	} {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
		require.Equal(t, tc.code, rr.Code, tc.path)
		require.Contains(t, rr.Body.String(), tc.want, tc.path)
		require.Equal(t, tc.location, rr.Header().Get("Location"), tc.path)
	}
}

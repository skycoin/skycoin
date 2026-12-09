package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAngularRedirects(t *testing.T) {
	// The server registers both prefixes, with and without the slash.
	mux := http.NewServeMux()
	uiRoutesAdd(mux.Handle, http.NotFoundHandler())

	for _, p := range []string{"/angular", "/angular/", "/classic", "/classic/app/block/5"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusMovedPermanently {
			t.Errorf("%s: %d, want 301", p, w.Code)
		}
	}

	for from, to := range map[string]string{
		"/app/blocks":   "/app/blocks",
		"/app/blocks/7": "/app/blocks/7",
		"/app/block/5":  "/app/block/5",
		"/app/address/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8":                                  "/app/address/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8",
		"/app/address/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8/2":                                "/app/address/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8/2",
		"/app/transaction/662835cc081e037561e1fe05860fdc4b426f6be562565bfaa8ec91be5675064a": "/app/transaction/662835cc081e037561e1fe05860fdc4b426f6be562565bfaa8ec91be5675064a",
		"/app/unconfirmedtransactions":                                                      "/app/unconfirmedtransactions",
		"/app/richlist":                                                                     "/app/richlist",
		"/app/richlist/3":                                                                   "/app/richlist/3",
		"/app/unspent/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8":                                  "/app/unspent/2iNNt6fm9LszSWe51693BeyNUKX34pPaLx8",
		"/app/search/1234":                                                                  "/app/search/1234",
		"/app/block/5/extra":                                                                "/app/block/5",
		"/app/unconfirmedtransactions/x":                                                    "/app/unconfirmedtransactions",
		"/app/block":                                                                        "/",
		"/app/transaction":                                                                  "/",
		"/app/address":                                                                      "/",
		"/app/unspent":                                                                      "/",
		"/app/search":                                                                       "/",
		"/app":                                                                              "/",
		"/app/nothing/1":                                                                    "/",
		"/node/x":                                                                           "/",
		"":                                                                                  "/",
		"/":                                                                                 "/",
		"/index.html":                                                                       "/",
		"/favicon.ico":                                                                      "/",
		"/app/search/a.b":                                                                   "/",
		"/app/block/5.html":                                                                 "/",
		"/app/address/x%2F..%2F..":                                                          "/app/address/x",
		"//evil.example/app/block/5":                                                        "/",
		"/app/block/%40evil.example":                                                        "/",
		"/app/blocks/2?lang=es":                                                             "/app/blocks/2",
	} {
		for _, prefix := range []string{"/angular", "/classic"} {
			w := httptest.NewRecorder()
			angularRedirect(prefix).ServeHTTP(w, httptest.NewRequest(http.MethodGet, prefix+from, nil))
			if got := w.Header().Get("Location"); w.Code != http.StatusMovedPermanently || got != to {
				t.Errorf("%s%s: %d to %q, want 301 to %q", prefix, from, w.Code, got, to)
			}
		}
	}
}

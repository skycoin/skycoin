package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestHandler(t *testing.T) {
	defer cipherwasm.Register(nil, nil)

	h, err := Handler()
	if err != nil {
		t.Fatal(err)
	}

	w := get(t, h, "/")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<app-root>") {
		t.Fatalf("/ returned %d, want the wallet's index.html", w.Code)
	}

	w = get(t, h, "/manifest.webmanifest")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/manifest+json" {
		t.Errorf("manifest returned %d with type %q", w.Code, w.Header().Get("Content-Type"))
	}

	cipherwasm.Register(nil, nil)
	if w := get(t, h, "/assets/scripts/wasm_exec.js"); w.Code != http.StatusNotFound {
		t.Errorf("wasm_exec.js returned %d with no cipher registered, want 404", w.Code)
	}
	cipherwasm.Register([]byte("gz"), []byte("// loader"))
	if w := get(t, h, "/assets/scripts/wasm_exec.js"); w.Body.String() != "// loader" {
		t.Errorf("wasm_exec.js returned %q, want the registered loader", w.Body.String())
	}
}

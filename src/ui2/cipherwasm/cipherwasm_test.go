package cipherwasm

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegister(t *testing.T) {
	origGz, origJS := moduleGz, loaderJS
	defer Register(origGz, origJS)

	Register(nil, nil)
	if Registered() || Version() != "" {
		t.Errorf("nothing registered: Registered() = %v, Version() = %q", Registered(), Version())
	}

	// Both halves are required: a wasm without the matching loader, or a
	// loader with no wasm, fails in the browser rather than at the route.
	Register([]byte("gz"), nil)
	if Registered() {
		t.Error("only the wasm was registered, but Registered() is true")
	}
	Register(nil, []byte("js"))
	if Registered() {
		t.Error("only the loader was registered, but Registered() is true")
	}

	Register([]byte("gz"), []byte("js"))
	if !Registered() {
		t.Error("both halves registered, but Registered() is false")
	}
	before := Version()
	Register([]byte("gz2"), []byte("js"))
	if Version() == before {
		t.Error("Version did not change with the wasm")
	}
}

func get(t *testing.T, f http.HandlerFunc, gzipOK bool) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if gzipOK {
		r.Header.Set("Accept-Encoding", "gzip;q=1.0, br")
	}
	w := httptest.NewRecorder()
	f(w, r)
	return w
}

func TestServe(t *testing.T) {
	origGz, origJS := moduleGz, loaderJS
	defer Register(origGz, origJS)

	Register(nil, nil)
	for name, f := range map[string]http.HandlerFunc{"module": ModuleServe, "loader": LoaderServe} {
		if w := get(t, f, true); w.Code != http.StatusNotFound {
			t.Errorf("%s returned %d with no cipher registered, want 404", name, w.Code)
		}
	}

	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write([]byte("\x00asm")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	Register(gz.Bytes(), []byte("// loader"))

	w := get(t, ModuleServe, true)
	if w.Header().Get("Content-Encoding") != "gzip" || !bytes.Equal(w.Body.Bytes(), gz.Bytes()) {
		t.Error("a gzip client did not get the wasm as committed")
	}
	if w.Header().Get("Content-Type") != "application/wasm" {
		t.Errorf("the wasm has type %q", w.Header().Get("Content-Type"))
	}

	w = get(t, ModuleServe, false)
	if w.Header().Get("Content-Encoding") != "" || w.Body.String() != "\x00asm" {
		t.Error("a client without gzip did not get the decompressed wasm")
	}

	w = get(t, LoaderServe, false)
	if w.Body.String() != "// loader" || w.Header().Get("Content-Type") != "application/javascript" {
		t.Errorf("the loader returned %q with type %q", w.Body.String(), w.Header().Get("Content-Type"))
	}
}

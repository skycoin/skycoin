// Package cipherwasm src/ui2/cipherwasm/cipherwasm.go c1-ui-wallet
//
// Package cipherwasm holds the skycoin-lite cipher wasm and the wasm_exec.js
// loader of the toolchain that compiled it, and serves both to the wallet at
// /assets/scripts/skycoin-lite.wasm and /assets/scripts/wasm_exec.js.
//
// They are registered by the binary that carries them rather than embedded
// here, so a host that ships its own cipher links only that one. skycoin's
// binaries register theirs by importing cmd/skycoin-web/wasmassets.
package cipherwasm

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/skycoin/skycoin/src/skycoin-lite/wasmgz"
)

var (
	moduleGz []byte
	loaderJS []byte
	version  string
)

// Register supplies the gzipped cipher wasm and its wasm_exec.js loader.
// Without them both routes answer 404.
func Register(gz, loader []byte) {
	moduleGz = gz
	loaderJS = loader
	version = ""
	if !Registered() {
		return
	}
	h := sha256.New()
	h.Write(gz)
	h.Write(loader)
	version = hex.EncodeToString(h.Sum(nil))[:16]
}

// Registered reports whether a cipher wasm and its loader are available.
func Registered() bool { return len(moduleGz) > 0 && len(loaderJS) > 0 }

// Version is a hash of the registered cipher wasm and its loader, empty when
// none is registered.
func Version() string { return version }

// ModuleServe serves the cipher wasm, gzipped as committed to any client that
// accepts that.
func ModuleServe(w http.ResponseWriter, r *http.Request) {
	if !Registered() {
		http.Error(w, "no cipher wasm is registered in this build", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/wasm")
	if acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(moduleGz) //nolint:errcheck
		return
	}

	wasm, err := wasmgz.Decompress(moduleGz)
	if err != nil {
		http.Error(w, "could not decompress the wasm cipher: "+err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(wasm) //nolint:errcheck
}

// LoaderServe serves the cipher's wasm_exec.js loader.
func LoaderServe(w http.ResponseWriter, _ *http.Request) {
	if !Registered() {
		http.Error(w, "no cipher wasm is registered in this build", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/javascript")
	_, _ = w.Write(loaderJS) //nolint:errcheck
}

// acceptsGzip reports whether the client will decompress a gzipped response.
func acceptsGzip(r *http.Request) bool {
	for _, encoding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.EqualFold(strings.TrimSpace(strings.SplitN(encoding, ";", 2)[0]), "gzip") {
			return true
		}
	}

	return false
}

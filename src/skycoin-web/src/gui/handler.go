// Package gui src/skycoin-web/src/gui/handler.go c1-ui-wallet
package gui

import (
	"io/fs"
	"net/http"
	"path"

	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
)

// Handler serves the embedded web wallet and its cipher wasm from the site
// root. The wallet talks to the node API on the same origin, so it needs
// nothing else from the server.
func Handler() (http.Handler, error) {
	dist, err := fs.Sub(DistFS, "dist")
	if err != nil {
		return nil, err
	}
	return HandlerFS(dist), nil
}

// HandlerFS serves the web wallet built into dist, such as a local build in
// place of the embedded one. The cipher wasm comes from cipherwasm.
func HandlerFS(dist fs.FS) http.Handler {
	files := http.FileServer(http.FS(dist))

	mux := http.NewServeMux()
	mux.HandleFunc("/assets/scripts/skycoin-lite.wasm", cipherwasm.ModuleServe)
	mux.HandleFunc("/assets/scripts/wasm_exec.js", cipherwasm.LoaderServe)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Go does not know this extension, and browsers want the manifest type.
		if path.Ext(r.URL.Path) == ".webmanifest" {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		files.ServeHTTP(w, r)
	})

	return mux
}

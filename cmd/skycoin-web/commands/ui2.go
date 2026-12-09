// Package commands cmd/skycoin-web/commands/ui2.go c4-ui-wallet
package commands

import (
	"net/http"

	"github.com/skycoin/skycoin/src/api"
	"github.com/skycoin/skycoin/src/ui2"
	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
)

// mountUIs serves the server rendered wallet at the root. The pages' API
// client calls mux's /api routes in process, so it reaches the node through
// the same proxy, node choice and dialer as any other client. The paths the
// pages were tried at, and the Angular wallet's, move to the root.
func mountUIs(mux *http.ServeMux) {
	client := api.HandlerClient(mux, "localhost")
	mux.Handle("/", ui2.Handler(client, ui2.Options{Coins: ui2.NewCoinHost(mux, "localhost"), Build: cipherwasm.Version}))
	mux.Handle("/ui2/", api.MovedPrefix("/ui2", ""))
	api.AngularRedirect(mux)
}

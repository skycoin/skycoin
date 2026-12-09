//go:build tinygo

// Package wasmassets cmd/skycoin-web/wasmassets/wasmassets_tinygo.go c4-ui-wallet
package wasmassets

import (
	wasmtinygo "github.com/skycoin/skycoin/src/skycoin-lite/wasm-tinygo"
	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
)

func init() {
	cipherwasm.Register(wasmtinygo.WasmFileGz, wasmtinygo.WasmExecJS)
}

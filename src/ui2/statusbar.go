// Package ui2 src/ui2/statusbar.go c3-ui-wallet
package ui2

import "strconv"

// Bar is the strip under the top bar that warns about the node, as the
// Angular wallet's header does.
type Bar struct {
	Unreachable bool
	Syncing     bool
	Current     uint64
	Highest     uint64
	Percent     string
	NoPeers     bool
	Pending     uint64
	NoCSRF      bool
}

// Any reports whether the strip has anything to show.
func (b Bar) Any() bool {
	return b.Unreachable || b.Syncing || b.NoPeers || b.Pending > 0 || b.NoCSRF
}

// LoadBar reads the node's health and sync progress.
func LoadBar(n Node) Bar {
	h, err := n.Health()
	if err != nil {
		return Bar{Unreachable: true}
	}
	b := Bar{
		NoPeers: h.OpenConnections == 0,
		// CSRF guards only the wallet API, so a node without it has nothing to warn about.
		NoCSRF: !h.CSRFEnabled && h.WalletAPIEnabled,
	}
	// Only the user's own pending transactions are worth a warning. A browser
	// wallet's addresses never reach this request, so it shows none here.
	if h.BlockchainMetadata.Unconfirmed > 0 && h.WalletAPIEnabled {
		if ws, err := nodeWallets(n); err == nil {
			b.Pending = uint64(len(LoadPending(n, ws, false).Rows))
		}
	}
	if p, err := n.BlockchainProgress(); err == nil && p.Highest > p.Current {
		b.Syncing, b.Current, b.Highest = true, p.Current, p.Highest
		b.Percent = strconv.FormatFloat(float64(p.Current)*100/float64(p.Highest), 'f', 1, 64)
	}
	return b
}

package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/skycoin-lite/liteclient"
	"github.com/skycoin/skycoin/src/ui2"
)

// shownCoins is the balance the wallet list shows for w with n addresses.
func shownCoins(t *testing.T, site walletSite, w browserWallet, n int) float64 {
	t.Helper()
	body := site.post("bw/list", url.Values{"wallets": {"[" + w.summary(t, n) + "]"}})
	m := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(w.label) + `.*?([0-9]+\.[0-9]+)`).FindStringSubmatch(body)
	if len(m) != 2 {
		return -1
	}
	v, err := strconv.ParseFloat(m[1], 64)
	require.NoError(t, err)
	return v
}

// outputsAt says whether the node has an unspent output at address.
func outputsAt(t *testing.T, node, address string) bool {
	t.Helper()
	resp, err := http.Get(strings.TrimSuffix(node, "/") + "/api/v1/outputs?addrs=" + address) //nolint:gosec,noctx // the test's own node
	if err != nil {
		return false
	}
	defer resp.Body.Close() //nolint:errcheck
	var out struct {
		HeadOutputs []json.RawMessage `json:"head_outputs"`
	}
	b, err := io.ReadAll(resp.Body)
	return err == nil && json.Unmarshal(b, &out) == nil && len(out.HeadOutputs) > 0
}

// TestIntegrationWebWalletJoint follows the old joint.e2e-spec.ts: it loads
// the customer and vendor seeds as browser wallets, creates the joint
// transaction as the customer, signs it as each party and broadcasts it.
// ci-scripts/web-wallet-joint-e2e.sh sets the JOINT_* variables from the
// chain it funded and checks the confirmed outputs.
func TestIntegrationWebWalletJoint(t *testing.T) {
	site := browserSite(t)
	customer := browserWalletLoad(t, "customer", env(t, "JOINT_CUSTOMER_SEED"), 2)
	vendor := browserWalletLoad(t, "vendor", env(t, "JOINT_VENDOR_SEED"), 2)
	back, paid := env(t, "JOINT_CUSTOMER_BACK"), env(t, "JOINT_VENDOR_PAID")

	t.Run("the seeds derive the node wallets' addresses", func(t *testing.T) {
		require.Equal(t, []string{env(t, "JOINT_CUSTOMER_ADDR"), back}, []string{customer.addrs[0].Address, customer.addrs[1].Address})
		require.Equal(t, []string{env(t, "JOINT_VENDOR_ADDR"), paid}, []string{vendor.addrs[0].Address, vendor.addrs[1].Address})
	})
	t.Run("the wallet list shows the funded outputs", func(t *testing.T) {
		require.InDelta(t, 0.002, shownCoins(t, site, customer, 2), 1e-9)
		require.InDelta(t, 0.001, shownCoins(t, site, vendor, 2), 1e-9)
	})
	t.Run("the joint page lists the browser wallets", func(t *testing.T) {
		require.Contains(t, site.get("joint"), `id="bw-tx-wallet"`)
	})
	t.Run("the customer's outputs list the carrier", func(t *testing.T) {
		body := site.post("bw/joint/outputs", url.Values{"wallet": {customer.summary(t, 2)}})
		require.Contains(t, body, env(t, "JOINT_CUSTOMER_UX"))
	})

	body := site.post("joint/create", url.Values{
		"id": {customer.id()}, "mine": {env(t, "JOINT_CUSTOMER_UX")}, "theirs": {env(t, "JOINT_VENDOR_UX")},
		"to": {back, paid}, "coins": {"0.002", "0.001"}, "hours": {"0", env(t, "JOINT_PAY")},
	})
	raw := rawTx(t, body)

	review := func(w browserWallet, raw string) string {
		return site.post("tx/review", url.Values{"rawtx": {raw}, "wallet": {w.summary(t, 2)}})
	}
	body = review(customer, raw)
	require.Contains(t, body, "0 of 2 inputs signed")
	raw = customer.txSign(t, body)
	body = review(customer, raw)
	require.Contains(t, body, "1 of 2 inputs signed", "the customer signed")
	require.NotContains(t, body, "data-bw-tx-sign", "the customer has nothing left to sign")

	raw = vendor.txSign(t, review(vendor, raw))
	require.Contains(t, review(vendor, raw), "2 of 2 inputs signed", "the vendor signed")

	require.NoError(t, os.WriteFile(env(t, "JOINT_OUT_FILE"), []byte(raw), 0o600))
	body = site.post("tx/broadcast", url.Values{"rawtx": {raw}})
	require.NotContains(t, body, `class="error"`, body)
}

// TestIntegrationWebWalletSend follows the old send.e2e-spec.ts: it sends
// from a deterministic browser wallet twice, signed with the page's cipher
// and then as an unsigned transaction signed on the transactions page, and
// checks each time that the change goes to the wallet's next address and the
// wallet shows all its coins. ci-scripts/web-wallet-send-e2e.sh sets the
// SEND_* variables from its chain.
func TestIntegrationWebWalletSend(t *testing.T) {
	site := browserSite(t)
	addrs := strings.Split(env(t, "SEND_ADDRS"), ",")
	require.Len(t, addrs, 3)
	to, node := env(t, "SEND_TO"), env(t, "SEND_NODE")
	w := browserWalletLoad(t, "sender", env(t, "SEND_SEED"), 3)
	for i := range addrs {
		require.Equal(t, addrs[i], w.addrs[i].Address, "address %d of the seed", i)
	}

	// confirmed waits until the change at address confirms and the wallet,
	// with its first n addresses, shows coins.
	confirmed := func(address string, n int, coins float64) {
		waitFor(t, 2*time.Minute, "the transaction did not confirm", func() bool { return outputsAt(t, node, address) })
		waitFor(t, 90*time.Second, "the wallet does not show its coins", func() bool { return shownCoins(t, site, w, n) == coins })
	}
	// form is a send of coins to the destination with the change to the
	// wallet's next address, as bw.js fills it for a wallet of n addresses.
	form := func(n int, coins string) url.Values {
		return url.Values{
			"wallet": {w.summary(t, n)}, "to": {to}, "coins": {coins},
			"fresh_change": {addrs[n]}, "fresh_receive": {addrs[n]},
		}
	}
	// changeChecked reads the unsigned transaction bw.js would sign and
	// checks it pays the destination and sends the change to fresh.
	changeChecked := func(s string, coins, change uint64, fresh string) ui2.SignRequest {
		var r ui2.SignRequest
		require.NoError(t, json.Unmarshal([]byte(s), &r))
		paid := map[string]uint64{}
		for _, o := range r.Outputs {
			paid[o.Address] += o.Coins
		}
		require.Equal(t, map[string]uint64{to: coins, fresh: change}, paid)
		return r
	}

	require.Equal(t, 10.0, shownCoins(t, site, w, 1), "the loaded wallet shows its coins")

	t.Run("a send signed with the page's cipher pays its change to the next address", func(t *testing.T) {
		body := site.post("bw/send/review", form(1, "3"))
		s := changeChecked(attr(t, body, "data-bw-sign"), 3_000_000, 7_000_000, addrs[1])
		inputs := make([]liteclient.TransactionInput, 0, len(s.Inputs))
		for _, in := range s.Inputs {
			inputs = append(inputs, liteclient.TransactionInput{Hash: in.Hash, Secret: w.secret(t, in.Address), Address: in.Address})
		}
		ins, err := json.Marshal(inputs)
		require.NoError(t, err)
		outs, err := json.Marshal(s.Outputs)
		require.NoError(t, err)
		raw, err := liteclient.PrepareTransaction(string(ins), string(outs))
		require.NoError(t, err)

		body = site.post("bw/send/inject", url.Values{"id": {w.id()}, "rawtx": {raw}})
		require.Contains(t, body, `href="bw/wallet?id=`+w.id()+`"`, body)
		confirmed(addrs[1], 2, 7)
	})

	t.Run("an unsigned send signed on the transactions page pays its change to the next address", func(t *testing.T) {
		f := form(2, "2")
		f.Set("unsigned", "1")
		body := site.post("bw/send/review", f)
		changeChecked(attr(t, body, "data-bw-unsigned-tx"), 2_000_000, 5_000_000, addrs[2])
		unsigned := rawTx(t, body)

		review := func(raw string) string {
			return site.post("tx/review", url.Values{"rawtx": {raw}, "wallet": {w.summary(t, 2)}})
		}
		signed := w.txSign(t, review(unsigned))
		require.NotEqual(t, unsigned, signed)
		require.NotContains(t, review(signed), "data-bw-tx-sign", "every input is signed")

		body = site.post("tx/broadcast", url.Values{"rawtx": {signed}})
		require.NotContains(t, body, `class="error"`, body)
		confirmed(addrs[2], 3, 5)
	})
}

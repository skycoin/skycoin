// Package integration_test checks the explorer pages against blockchain-180.
// Each test follows one spec in explorer/test/specs and each subtest one
// of its it() cases.
package integration_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	block5Hash   = "114fe60587a158428a47e0f9571d764f495912c299aa4e67fc88004cf21b0c24"
	block4Hash   = "415e47348a1e642cb2e31d00ee500747d3aed0336aabfff7d783ed21465251c7"
	block5TxID   = "0579e7727627cd9815a8a8b5e1df86124f45a4132cc0dbd00d2f110e4f409b69"
	genesisAddr  = "R6aHqKWSQfvpdo2fGSrq4F1RYXkBWR9HHJ"
	testAddr     = "2A2YC8kxWnUDbscpzZ6UPfNAmx5ddKBeYNs"
	testAddrTxID = "b29222c08f10b8bc4ea18981519a3b0e02b9c9cec63ee28d9ffa2efcaf2a8e5a"
	badAddr      = "24ooGeabUGQLnJmoyviqA8h2y7Cgz2CY4x8"
)

func blockRows(t *testing.T, p *explorerPage) []*htmlNode {
	t.Helper()
	return p.doc.all("#blocks .table a.-row")
}

func pageCurrent(t *testing.T, p *explorerPage) string {
	t.Helper()
	return p.text(t, "nav.pagination .current")
}

func TestIntegrationExplorerBlocks(t *testing.T) {
	p := pageGet(t, "/")
	require.Equal(t, http.StatusOK, p.status)
	require.True(t, strings.HasSuffix(p.url.Path, "/app/blocks/1"), p.url.Path)

	t.Run("title for big screens", func(t *testing.T) {
		require.Equal(t, "Blocks", p.text(t, ".blocks-head h1.-not-xs"))
	})
	t.Run("first title for small screens", func(t *testing.T) {
		require.Equal(t, "Stats", p.text(t, ".blocks-head h1.-xs-only"))
	})
	t.Run("second title for small screens", func(t *testing.T) {
		require.Equal(t, "Blocks", p.text(t, "h2.-xs-only"))
	})

	links := p.doc.all(".blocks-head a.-link")
	require.Len(t, links, 3)
	t.Run("Explorer API link", func(t *testing.T) {
		require.Equal(t, "Explorer API", links[0].textContent())
		require.Equal(t, http.StatusOK, p.linkFollow(t, links[0]).status)
	})
	t.Run("Unconfirmed Transactions link", func(t *testing.T) {
		require.Equal(t, "Unconfirmed Transactions", links[1].textContent())
	})
	t.Run("Rich List link", func(t *testing.T) {
		require.Equal(t, "Rich List", links[2].textContent())
	})

	t.Run("5 stats labels", func(t *testing.T) {
		require.Len(t, p.doc.all(".blocks-head .-label"), 5)
	})
	t.Run("valid stat values", func(t *testing.T) {
		values := p.doc.all(".blocks-head .-value")
		require.Len(t, values, 5)
		for _, v := range values {
			require.Greater(t, numberLeading(t, v.textContent()), 0.0)
		}
	})

	rows := blockRows(t, p)
	t.Run("10 block rows", func(t *testing.T) {
		require.Len(t, rows, 10)
	})
	t.Run("valid block times", func(t *testing.T) {
		for _, r := range rows {
			timeValid(t, r.first(t, ".c-time span.-not-xs"))
		}
	})
	t.Run("valid block numbers", func(t *testing.T) {
		for i, r := range rows {
			require.Equal(t, float64(180-i), numberLeading(t, r.first(t, ".c-num").textContent()))
		}
	})
	t.Run("valid transaction counts", func(t *testing.T) {
		for _, r := range rows {
			require.Greater(t, numberLeading(t, r.first(t, ".c-txs").textContent()), 0.0)
		}
	})
	t.Run("valid block hashes", func(t *testing.T) {
		for _, r := range rows {
			require.Len(t, r.first(t, ".c-hash").textContent(), 64)
		}
	})

	t.Run("pagination control", func(t *testing.T) {
		require.Len(t, p.doc.all("nav.pagination"), 1)
		require.Equal(t, "1", pageCurrent(t, p))
	})

	var next, last *explorerPage
	t.Run("next page has 10 blocks", func(t *testing.T) {
		next = p.linkFollow(t, p.one(t, "nav.pagination a.-next"))
		require.Equal(t, "2", pageCurrent(t, next))
		require.Len(t, blockRows(t, next), 10)
		require.Equal(t, "170", blockRows(t, next)[0].first(t, ".c-num").textContent())
	})
	t.Run("previous page has 10 blocks", func(t *testing.T) {
		require.NotNil(t, next)
		prev := next.linkFollow(t, next.one(t, "nav.pagination a.-previous"))
		require.Equal(t, "1", pageCurrent(t, prev))
		require.Len(t, blockRows(t, prev), 10)
	})
	t.Run("last page has at least 1 block", func(t *testing.T) {
		last = p.linkFollow(t, p.one(t, "nav.pagination a.-last"))
		require.Equal(t, "19", pageCurrent(t, last))
		require.NotEmpty(t, blockRows(t, last))
		require.Equal(t, "0", blockRows(t, last)[len(blockRows(t, last))-1].first(t, ".c-num").textContent())
		require.Empty(t, last.doc.all("nav.pagination a.-next"))
	})
	t.Run("first page has 10 blocks", func(t *testing.T) {
		require.NotNil(t, last)
		first := last.linkFollow(t, last.one(t, "nav.pagination a.-first"))
		require.Equal(t, "1", pageCurrent(t, first))
		require.Len(t, blockRows(t, first), 10)
	})
	t.Run("page button 2 has 10 blocks", func(t *testing.T) {
		var button *htmlNode
		for _, a := range p.doc.all("nav.pagination a.-page") {
			if a.textContent() == "2" {
				button = a
			}
		}
		require.NotNil(t, button)
		second := p.linkFollow(t, button)
		require.Equal(t, "2", pageCurrent(t, second))
		require.Len(t, blockRows(t, second), 10)
	})
}

func TestIntegrationExplorerBlockDetails(t *testing.T) {
	p := pageGet(t, "app/block/5")
	require.Equal(t, http.StatusOK, p.status)

	t.Run("title", func(t *testing.T) {
		require.Equal(t, "Block Details", p.title(t))
	})
	rows := p.detailsRows(t)
	t.Run("6 details rows", func(t *testing.T) {
		require.Len(t, rows, 6)
	})
	t.Run("block height", func(t *testing.T) {
		require.Equal(t, "5", rowValue(t, rows[0]))
	})
	t.Run("valid timestamp", func(t *testing.T) {
		timeValid(t, rows[1])
	})
	t.Run("size", func(t *testing.T) {
		require.Equal(t, 317.0, numberLeading(t, rowValue(t, rows[2])))
	})
	hashes := p.doc.all(".element-details .-row a.-link")
	require.Len(t, hashes, 2)
	t.Run("block hash", func(t *testing.T) {
		require.Equal(t, block5Hash, hashes[0].textContent())
	})
	t.Run("parent block hash", func(t *testing.T) {
		require.Equal(t, block4Hash, hashes[1].textContent())
	})
	t.Run("amount", func(t *testing.T) {
		require.Equal(t, 999990.0, numberLeading(t, rowValue(t, rows[5])))
	})

	tx := p.one(t, ".transaction")
	t.Run("transaction ID", func(t *testing.T) {
		require.Equal(t, block5TxID, tx.first(t, ".title-main a").textContent())
	})
	t.Run("transaction inputs", func(t *testing.T) {
		require.Equal(t, genesisAddr+","+genesisAddr, txLinks(t, tx, 0))
	})
	t.Run("transaction outputs", func(t *testing.T) {
		require.Equal(t, genesisAddr+",2fGC7kwAM9yZyEF1QqBqp8uo9RUsF6ENGJF", txLinks(t, tx, 1))
	})
	t.Run("coins amount", func(t *testing.T) {
		require.Equal(t, 2013866.0, balanceSum(t, p))
	})

	t.Run("previous block button", func(t *testing.T) {
		require.Equal(t, "Previous block", p.text(t, "a.nav-button[rel=prev] span.-not-xs"))
	})
	t.Run("next block button", func(t *testing.T) {
		require.Equal(t, "Next block", p.text(t, "a.nav-button[rel=next] span.-not-xs"))
	})
	var prev *explorerPage
	t.Run("previous block button navigates", func(t *testing.T) {
		prev = p.linkFollow(t, p.one(t, "a.nav-button[rel=prev]"))
		require.Equal(t, block4Hash, prev.doc.first(t, ".element-details .-row a.-link").textContent())
	})
	t.Run("next block button navigates", func(t *testing.T) {
		require.NotNil(t, prev)
		next := prev.linkFollow(t, prev.one(t, "a.nav-button[rel=next]"))
		require.Equal(t, block5Hash, next.doc.first(t, ".element-details .-row a.-link").textContent())
	})

	t.Run("error message", func(t *testing.T) {
		e := pageGet(t, "app/block/-1")
		require.Equal(t, http.StatusNotFound, e.status)
		require.Equal(t, `The block "-1" does not exist`, e.message(t))
	})
}

func TestIntegrationExplorerTransactionDetail(t *testing.T) {
	p := pageGet(t, "app/transaction/"+block5TxID)
	require.Equal(t, http.StatusOK, p.status)

	t.Run("title", func(t *testing.T) {
		require.Equal(t, "Transaction", p.title(t))
	})
	rows := p.detailsRows(t)
	t.Run("3 details rows", func(t *testing.T) {
		require.Len(t, rows, 3)
	})
	t.Run("size", func(t *testing.T) {
		require.Equal(t, 317.0, numberLeading(t, rowValue(t, rows[1])))
	})
	t.Run("block number", func(t *testing.T) {
		require.Equal(t, "5", rows[2].first(t, "a").textContent())
	})

	tx := p.one(t, ".transaction")
	t.Run("transaction ID", func(t *testing.T) {
		require.Equal(t, block5TxID, tx.first(t, ".title-main a").textContent())
	})
	t.Run("valid transaction date", func(t *testing.T) {
		timeValid(t, tx.first(t, ".-date"))
	})
	t.Run("transaction inputs", func(t *testing.T) {
		require.Equal(t, genesisAddr+","+genesisAddr, txLinks(t, tx, 0))
	})
	t.Run("transaction outputs", func(t *testing.T) {
		require.Equal(t, genesisAddr+",2fGC7kwAM9yZyEF1QqBqp8uo9RUsF6ENGJF", txLinks(t, tx, 1))
	})
	t.Run("coins amount", func(t *testing.T) {
		require.Equal(t, 2013866.0, balanceSum(t, p))
	})

	t.Run("error message", func(t *testing.T) {
		e := pageGet(t, "app/transaction/0579e7727627cd9815a8a8b5e1df86124f45a4132cc0dbd00d2f110e4f409b68")
		require.Equal(t, http.StatusNotFound, e.status)
		require.Equal(t, "Unable to find the transaction", e.message(t))
	})
}

func TestIntegrationExplorerAddressDetail(t *testing.T) {
	p := pageGet(t, "app/address/"+testAddr)
	require.Equal(t, http.StatusOK, p.status)
	require.True(t, strings.HasSuffix(p.url.Path, "/app/address/"+testAddr+"/1"), p.url.Path)

	t.Run("title", func(t *testing.T) {
		require.Equal(t, testAddr, p.text(t, ".element-details-wrapper h1.-not-xs"))
	})
	t.Run("title for small screens", func(t *testing.T) {
		require.Equal(t, "Address", p.text(t, ".element-details-wrapper h1.-xs-only"))
	})
	rows := p.detailsRows(t)
	t.Run("6 details rows", func(t *testing.T) {
		require.Len(t, rows, 6)
	})
	t.Run("address for small screens", func(t *testing.T) {
		require.True(t, rows[0].classed("-xs-only"))
		require.Equal(t, testAddr, rowValue(t, rows[0]))
	})
	t.Run("number of transactions", func(t *testing.T) {
		require.Equal(t, "1", rowValue(t, rows[1]))
	})
	t.Run("received amount", func(t *testing.T) {
		require.Equal(t, 100.0, numberLeading(t, rowValue(t, rows[3])))
	})
	t.Run("sent amount", func(t *testing.T) {
		require.Equal(t, 0.0, numberLeading(t, rowValue(t, rows[4])))
	})
	t.Run("current balance", func(t *testing.T) {
		require.Equal(t, 100.0, numberLeading(t, p.text(t, ".balance-container div")))
	})

	tx := p.one(t, ".transaction")
	t.Run("transaction ID", func(t *testing.T) {
		require.Equal(t, testAddrTxID, tx.first(t, ".title-main a").textContent())
	})
	t.Run("valid transaction date", func(t *testing.T) {
		timeValid(t, tx.first(t, ".-date"))
	})
	t.Run("transaction inputs", func(t *testing.T) {
		require.Equal(t, genesisAddr, txLinks(t, tx, 0))
	})
	t.Run("transaction outputs", func(t *testing.T) {
		require.Equal(t, genesisAddr+","+testAddr, txLinks(t, tx, 1))
	})
	t.Run("coins amount", func(t *testing.T) {
		require.Equal(t, 1655151.0, balanceSum(t, p))
	})
	variation := tx.first(t, ".-balance-variation").children("div")
	require.Len(t, variation, 3)
	t.Run("initial address balance", func(t *testing.T) {
		require.Equal(t, 0.0, numberLeading(t, strings.TrimPrefix(variation[1].textContent(), "Initial coins balance: ")))
	})
	t.Run("final address balance", func(t *testing.T) {
		require.Equal(t, 100.0, numberLeading(t, strings.TrimPrefix(variation[2].textContent(), "Final coins balance: ")))
	})
	t.Run("balance variation", func(t *testing.T) {
		label := tx.first(t, ".title-main .-label").textContent()
		require.Equal(t, 100.0, numberLeading(t, label))
		require.True(t, strings.HasPrefix(label, "+"), label)
	})

	t.Run("error message", func(t *testing.T) {
		e := pageGet(t, "app/address/"+badAddr)
		require.Equal(t, http.StatusNotFound, e.status)
		require.Equal(t, "Invalid address", e.message(t))
	})
}

func TestIntegrationExplorerUnconfirmedTransactions(t *testing.T) {
	p := pageGet(t, "app/unconfirmedtransactions")
	require.Equal(t, http.StatusOK, p.status)

	t.Run("title", func(t *testing.T) {
		require.Equal(t, "Unconfirmed Transactions", p.title(t))
	})
	rows := p.detailsRows(t)
	t.Run("4 details rows", func(t *testing.T) {
		require.Len(t, rows, 4)
	})
	t.Run("number of transactions", func(t *testing.T) {
		require.Equal(t, "1", rowValue(t, rows[0]))
	})
	t.Run("total size", func(t *testing.T) {
		require.Equal(t, 220.0, numberLeading(t, rowValue(t, rows[1])))
	})
	t.Run("valid newest date", func(t *testing.T) {
		timeValid(t, rows[2])
	})
	t.Run("valid oldest date", func(t *testing.T) {
		timeValid(t, rows[3])
	})

	tx := p.one(t, ".transaction")
	t.Run("transaction ID", func(t *testing.T) {
		require.Equal(t, "701d23fd513bad325938ba56869f9faba19384a8ec3dd41833aff147eac53947", tx.first(t, ".title-main a").textContent())
	})
	t.Run("valid transaction date", func(t *testing.T) {
		timeValid(t, tx.first(t, ".-date"))
	})
	t.Run("transaction inputs", func(t *testing.T) {
		require.Equal(t, genesisAddr, txLinks(t, tx, 0))
	})
	t.Run("transaction outputs", func(t *testing.T) {
		require.Equal(t, genesisAddr+",212mwY3Dmey6vwnWpiph99zzCmopXTqeVEN", txLinks(t, tx, 1))
	})
	t.Run("coins amount", func(t *testing.T) {
		require.Equal(t, 63915681.0, balanceSum(t, p))
	})
}

func TestIntegrationExplorerRichlist(t *testing.T) {
	p := pageGet(t, "app/richlist")
	require.Equal(t, http.StatusOK, p.status)

	t.Run("title", func(t *testing.T) {
		require.Equal(t, "Rich List", p.text(t, "#content h1"))
	})
	rows := p.doc.all(".table.richlist a.-row")
	t.Run("50 entries", func(t *testing.T) {
		require.Len(t, rows, 50)
	})
	t.Run("valid entry numbers", func(t *testing.T) {
		for i, r := range rows[:20] {
			require.Equal(t, float64(i+1), numberLeading(t, r.first(t, ".c-rank").textContent()))
		}
	})
	t.Run("valid addresses", func(t *testing.T) {
		for _, r := range rows[:20] {
			require.Greater(t, len(r.first(t, ".c-addr").textContent()), 26)
		}
	})
	t.Run("valid amounts", func(t *testing.T) {
		for _, r := range rows[:20] {
			require.Greater(t, numberLeading(t, r.first(t, ".c-coins").textContent()), 0.0)
		}
	})
}

func TestIntegrationExplorerUnspentOutputs(t *testing.T) {
	p := pageGet(t, "app/unspent/"+testAddr)
	require.Equal(t, http.StatusOK, p.status)

	t.Run("title", func(t *testing.T) {
		require.Equal(t, "Unspent Outputs", p.title(t))
	})
	rows := p.detailsRows(t)
	t.Run("4 details rows", func(t *testing.T) {
		require.Len(t, rows, 4)
	})
	t.Run("address", func(t *testing.T) {
		require.Equal(t, testAddr, p.text(t, ".element-details-wrapper .element-details .-link"))
	})
	t.Run("number of outputs", func(t *testing.T) {
		require.Equal(t, "1", rowValue(t, rows[1]))
	})
	t.Run("number of coins", func(t *testing.T) {
		require.Equal(t, 100.0, numberLeading(t, rowValue(t, rows[2])))
	})

	out := p.one(t, ".transaction")
	t.Run("origin transaction ID", func(t *testing.T) {
		require.Equal(t, testAddrTxID, out.first(t, ".title-main a").textContent())
	})
	t.Run("valid transaction date", func(t *testing.T) {
		timeValid(t, out.first(t, ".-date"))
	})
	t.Run("output hash", func(t *testing.T) {
		require.Equal(t, "0b5e5259c276ac949de97062492ea6dc93ae6215c8dd1615862907e3c3ae9cf0", out.first(t, ".-body .mono").textContent())
	})
	t.Run("coins amount", func(t *testing.T) {
		require.Equal(t, "Coins: 100", out.first(t, ".-balance").textContent())
	})

	t.Run("error message", func(t *testing.T) {
		e := pageGet(t, "app/unspent/"+badAddr)
		require.Equal(t, http.StatusNotFound, e.status)
		require.Equal(t, "Invalid address", e.message(t))
	})
}

func TestIntegrationExplorerSearch(t *testing.T) {
	home := pageGet(t, "/")
	form := home.one(t, "form.search-bar")
	require.Equal(t, "app/search", form.attrs["action"])
	require.Equal(t, "get", form.attrs["method"])
	require.Len(t, form.all("input[name=q]"), 1)

	cases := []struct {
		name, term, target, title string
	}{
		{"block by hash", block5Hash, "app/block/5", "Block Details"},
		{"transaction by hash", block5TxID, "app/transaction/" + block5TxID, "Transaction"},
		{"block by number", "5", "app/block/5", "Block Details"},
		{"address", "24ooGeabUGQLnJmoyviqA8h2y7Cgz2CY4x7", "app/address/24ooGeabUGQLnJmoyviqA8h2y7Cgz2CY4x7", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, loc := redirectGet(t, "app/search?q="+c.term)
			require.Equal(t, http.StatusFound, status)
			require.NotNil(t, loc)
			require.Equal(t, explorerURL(t, c.target).Path, loc.Path)

			p := pageGetURL(t, loc)
			require.Equal(t, http.StatusOK, p.status)
			if c.title != "" {
				require.Equal(t, c.title, p.title(t))
			} else {
				require.Equal(t, c.term, p.text(t, ".element-details-wrapper h1.-not-xs"))
			}
		})
	}
}

func TestIntegrationExplorerNavigation(t *testing.T) {
	blocks := pageGet(t, "/")
	links := blocks.doc.all(".blocks-head a.-link")
	require.Len(t, links, 3)

	t.Run("blocks page to rich list", func(t *testing.T) {
		require.Equal(t, "Rich List", blocks.linkFollow(t, links[2]).text(t, "#content h1"))
	})
	t.Run("blocks page to unconfirmed transactions", func(t *testing.T) {
		require.Equal(t, "Unconfirmed Transactions", blocks.linkFollow(t, links[1]).title(t))
	})

	var block *explorerPage
	t.Run("blocks page to block details", func(t *testing.T) {
		block = blocks.linkFollow(t, blocks.one(t, "#blocks .table a.-row"))
		require.Equal(t, "Block Details", block.title(t))
	})
	t.Run("block details to transaction detail", func(t *testing.T) {
		require.NotNil(t, block)
		tx := block.linkFollow(t, block.one(t, ".transaction .title-main a"))
		require.Equal(t, "Transaction", tx.title(t))
	})

	var addr *explorerPage
	t.Run("block details to address detail", func(t *testing.T) {
		require.NotNil(t, block)
		sides := block.one(t, ".transaction .-data .cols2").children("div")
		require.Len(t, sides, 2)
		addr = block.linkFollow(t, sides[1].first(t, "a.-link"))
		require.Equal(t, http.StatusOK, addr.status)
		require.NotEmpty(t, addr.text(t, ".element-details-wrapper h1.-not-xs"))
	})
	t.Run("address detail to unspent outputs", func(t *testing.T) {
		require.NotNil(t, addr)
		unspent := addr.linkFollow(t, addr.one(t, ".element-details-wrapper .element-details .-link"))
		require.Equal(t, "Unspent Outputs", unspent.title(t))
	})
}

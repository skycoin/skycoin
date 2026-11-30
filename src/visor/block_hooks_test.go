package visor

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/coin"
	"github.com/skycoin/skycoin/src/params"
	"github.com/skycoin/skycoin/src/testutil"
	"github.com/skycoin/skycoin/src/visor/dbutil"
	"github.com/skycoin/skycoin/src/visor/historydb"
)

// TestVisorBlockHooks checks that BlockBodyFinish sees and sets the body of
// a block the publisher makes, and that a block BlockCheck refuses is not executed.
func TestVisorBlockHooks(t *testing.T) {
	db, shutdown := prepareDB(t)
	defer shutdown()

	bc, err := NewBlockchain(db, BlockchainConfig{Pubkey: genPublic})
	require.NoError(t, err)
	unconfirmed, err := NewUnconfirmedTransactionPool(db)
	require.NoError(t, err)

	cfg := NewConfig()
	cfg.BlockPublisher = true
	cfg.BlockchainPubkey = genPublic
	cfg.BlockchainSeckey = genSecret
	cfg.GenesisAddress = genAddress
	v := &Visor{Config: cfg, unconfirmed: unconfirmed, blockchain: bc, db: db, history: historydb.New()}

	gb := addGenesisBlockToVisor(t, v)
	uxs := coin.CreateUnspents(gb.Head, gb.Body.Transactions[0])
	txn := makeSpendTxn(t, uxs, []cipher.SecKey{genSecret}, testutil.MakeAddress(), 1e6)
	blockHooksInject(t, v, txn)

	var finished coin.Transactions
	v.Config.BlockBodyFinish = func(head *coin.SignedBlock, txns coin.Transactions) (coin.Transactions, error) {
		require.Equal(t, gb.HashHeader(), head.HashHeader())
		finished = txns
		return txns, nil
	}
	refused := errors.New("refused")
	v.Config.BlockCheck = func(coin.SignedBlock) error { return refused }

	_, err = v.CreateAndExecuteBlock()
	require.Equal(t, refused, err)
	require.Len(t, finished, 1)
	require.Equal(t, txn.Hash(), finished[0].Hash())
	headSeq, _, err := v.HeadBkSeq()
	require.NoError(t, err)
	require.Equal(t, uint64(0), headSeq)

	var checked coin.SignedBlock
	v.Config.BlockCheck = func(b coin.SignedBlock) error {
		checked = b
		return nil
	}
	sb, err := v.CreateAndExecuteBlock()
	require.NoError(t, err)
	require.Equal(t, sb.HashHeader(), checked.HashHeader())
	headSeq, _, err = v.HeadBkSeq()
	require.NoError(t, err)
	require.Equal(t, uint64(1), headSeq)

	v.Config.BlockBodyFinish = func(*coin.SignedBlock, coin.Transactions) (coin.Transactions, error) {
		return nil, refused
	}
	var change coin.UxArray
	for _, ux := range coin.CreateUnspents(sb.Head, sb.Body.Transactions[0]) {
		if ux.Body.Address == genAddress {
			change = append(change, ux)
		}
	}
	txn = makeSpendTxn(t, change, []cipher.SecKey{genSecret}, testutil.MakeAddress(), 1e6)
	blockHooksInject(t, v, txn)
	err = db.Update("", func(tx *dbutil.Tx) error {
		_, err := v.createBlock(tx, sb.Time()+10)
		return err
	})
	require.Equal(t, refused, err)
}

// blockHooksInject puts txn in the unconfirmed pool of v.
func blockHooksInject(t *testing.T, v *Visor, txn coin.Transaction) {
	require.NoError(t, v.db.Update("", func(tx *dbutil.Tx) error {
		_, softErr, err := v.unconfirmed.InjectTransaction(tx, v.blockchain, txn, params.MainNetDistribution, v.Config.UnconfirmedVerifyTxn)
		require.Nil(t, softErr)
		return err
	}))
}

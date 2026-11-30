// Package visor src/visor/config.go c2-coin-visor
package visor

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/cipher/pqsig"
	"github.com/skycoin/skycoin/src/coin"
	"github.com/skycoin/skycoin/src/params"
)

// Config configuration parameters for the Visor
type Config struct {
	// Is this a block publishing node
	BlockPublisher bool

	// Public key of the blockchain
	BlockchainPubkey cipher.PubKey

	// Secret key of the blockchain (required if block publisher)
	BlockchainSeckey cipher.SecKey

	// PQBlocks makes blocks from a fork height carry an ML-DSA-44 signature as well
	PQBlocks coin.PQBlockRule
	// BlockchainPQSeckey signs those blocks (required if block publisher and PQBlocks is set)
	BlockchainPQSeckey pqsig.SecKey
	// PQAddressForkSeq is the first block that may hold post-quantum spends and
	// payments to post-quantum (version 1) addresses. Zero means never.
	PQAddressForkSeq uint64

	// MultiSigner makes blocks from a fork height need k of N signer signatures
	// instead of the one BlockchainPubkey signature. A block publisher is then a
	// signer, with BlockchainSeckey its own key in the list.
	MultiSigner coin.MultiSignerRule

	// Transaction verification parameters used for unconfirmed transactions
	UnconfirmedVerifyTxn params.VerifyTxn
	// Transaction verification parameters used when creating a block
	CreateBlockVerifyTxn params.VerifyTxn
	// Maximum size of a block, in bytes for creating blocks
	MaxBlockTransactionsSize uint32

	// Coin distribution parameters (necessary for txn verification)
	Distribution params.Distribution

	// Where the blockchain is saved
	BlockchainFile string
	// Where the block signatures are saved
	BlockSigsFile string

	//address for genesis
	GenesisAddress cipher.Address
	// Genesis block sig
	GenesisSignature cipher.Sig
	// Genesis block timestamp
	GenesisTimestamp uint64
	// Number of coins in genesis block
	GenesisCoinVolume uint64
	// enable arbitrating mode
	Arbitrating bool

	// BlockBodyFinish, when set, gets the transactions of each block the publisher
	// makes and returns the ones the block holds. Skycoin leaves it nil.
	BlockBodyFinish func(head *coin.SignedBlock, txns coin.Transactions) (coin.Transactions, error)
	// BlockCheck, when set, sees each block before it is executed, on the publisher
	// and on every peer, and a block it refuses is not executed. Skycoin leaves it nil.
	BlockCheck func(b coin.SignedBlock) error
}

// NewConfig creates Config
func NewConfig() Config {
	c := Config{
		BlockPublisher: false,

		BlockchainPubkey: cipher.PubKey{},
		BlockchainSeckey: cipher.SecKey{},

		UnconfirmedVerifyTxn:     params.UserVerifyTxn,
		CreateBlockVerifyTxn:     params.UserVerifyTxn,
		MaxBlockTransactionsSize: params.UserVerifyTxn.MaxTransactionSize,

		GenesisAddress:    cipher.Address{},
		GenesisSignature:  cipher.Sig{},
		GenesisTimestamp:  0,
		GenesisCoinVolume: 0, //100e12, 100e6 * 10e6
	}

	return c
}

// Verify verifies the configuration
func (c Config) Verify() error {
	if c.BlockPublisher {
		if c.BlockchainSeckey.Null() {
			return errors.New("Cannot run as block publisher: the blockchain secret key is not set, use -blockchain-secret-key or blockchain_seckey_str in a fiber.toml loaded with FIBER_TOML")
		}
		pk, err := cipher.PubKeyFromSecKey(c.BlockchainSeckey)
		switch {
		case err != nil:
			return errors.New("Cannot run as block publisher: invalid seckey for pubkey")
		case c.MultiSigner.Enabled():
			if c.MultiSigner.SignerIndex(pk) < 0 {
				return errors.New("Cannot run as block signer: the blockchain seckey is not one of block_signers")
			}
		case c.BlockchainPubkey != pk:
			return errors.New("Cannot run as block publisher: invalid seckey for pubkey")
		}
		if len(c.PQBlocks.Pubkey) != 0 {
			if len(c.BlockchainPQSeckey) == 0 {
				return errors.New("Cannot run as block publisher: the post-quantum secret key is not set, use -blockchain-pq-secret-key or blockchain_pq_seckey_str")
			}
			pk, err := c.BlockchainPQSeckey.PubKey()
			if err != nil || !bytes.Equal(pk, c.PQBlocks.Pubkey) {
				return errors.New("Cannot run as block publisher: invalid post-quantum seckey for pubkey")
			}
		}
	}

	if len(c.PQBlocks.Pubkey) != 0 {
		if err := c.PQBlocks.Pubkey.Verify(); err != nil {
			return fmt.Errorf("invalid post-quantum blockchain pubkey: %v", err)
		}
	}

	if err := c.MultiSigner.Validate(); err != nil {
		return err
	}
	if c.MultiSigner.Enabled() && len(c.PQBlocks.Pubkey) != 0 {
		return errors.New("block_signers cannot be combined with post-quantum block signatures yet")
	}

	if err := c.UnconfirmedVerifyTxn.Validate(); err != nil {
		return err
	}

	if err := c.CreateBlockVerifyTxn.Validate(); err != nil {
		return err
	}

	if c.UnconfirmedVerifyTxn.BurnFactor < params.UserVerifyTxn.BurnFactor {
		return fmt.Errorf("UnconfirmedVerifyTxn.BurnFactor must be >= params.UserVerifyTxn.BurnFactor (%d)", params.UserVerifyTxn.BurnFactor)
	}

	if c.CreateBlockVerifyTxn.BurnFactor < params.UserVerifyTxn.BurnFactor {
		return fmt.Errorf("CreateBlockVerifyTxn.BurnFactor must be >= params.UserVerifyTxn.BurnFactor (%d)", params.UserVerifyTxn.BurnFactor)
	}

	if c.UnconfirmedVerifyTxn.MaxTransactionSize < params.UserVerifyTxn.MaxTransactionSize {
		return fmt.Errorf("UnconfirmedVerifyTxn.MaxTransactionSize must be >= params.UserVerifyTxn.MaxTransactionSize (%d)", params.UserVerifyTxn.MaxTransactionSize)
	}

	if c.CreateBlockVerifyTxn.MaxTransactionSize < params.UserVerifyTxn.MaxTransactionSize {
		return fmt.Errorf("CreateBlockVerifyTxn.MaxTransactionSize must be >= params.UserVerifyTxn.MaxTransactionSize (%d)", params.UserVerifyTxn.MaxTransactionSize)
	}

	if c.UnconfirmedVerifyTxn.MaxDropletPrecision < params.UserVerifyTxn.MaxDropletPrecision {
		return fmt.Errorf("UnconfirmedVerifyTxn.MaxDropletPrecision must be >= params.UserVerifyTxn.MaxDropletPrecision (%d)", params.UserVerifyTxn.MaxDropletPrecision)
	}

	if c.CreateBlockVerifyTxn.MaxDropletPrecision < params.UserVerifyTxn.MaxDropletPrecision {
		return fmt.Errorf("CreateBlockVerifyTxn.MaxDropletPrecision must be >= params.UserVerifyTxn.MaxDropletPrecision (%d)", params.UserVerifyTxn.MaxDropletPrecision)
	}

	if c.MaxBlockTransactionsSize < c.CreateBlockVerifyTxn.MaxTransactionSize {
		return errors.New("MaxBlockTransactionsSize must be >= CreateBlockVerifyTxn.MaxTransactionSize")
	}

	if err := c.Distribution.Validate(); err != nil {
		return err
	}

	return nil
}

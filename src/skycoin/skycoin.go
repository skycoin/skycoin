// Package skycoin src/skycoin/skycoin.go c3-coin-node
//
/*
Package skycoin implements the main daemon cmd's configuration and setup
*/
package skycoin

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"

	"github.com/blang/semver"
	"github.com/toqueteos/webbrowser"

	"github.com/skycoin/skycoin/src/api"
	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/cipher/crypto"
	"github.com/skycoin/skycoin/src/coin"
	"github.com/skycoin/skycoin/src/daemon"
	"github.com/skycoin/skycoin/src/kvstorage"
	"github.com/skycoin/skycoin/src/params"
	"github.com/skycoin/skycoin/src/readable"
	"github.com/skycoin/skycoin/src/skycoin-web/src/gui"
	"github.com/skycoin/skycoin/src/ui2"
	"github.com/skycoin/skycoin/src/ui2/cipherwasm"
	"github.com/skycoin/skycoin/src/util/apputil"
	"github.com/skycoin/skycoin/src/util/certutil"
	"github.com/skycoin/skycoin/src/util/droplet"
	"github.com/skycoin/skycoin/src/util/logging"
	"github.com/skycoin/skycoin/src/visor"
	"github.com/skycoin/skycoin/src/visor/dbutil"
	"github.com/skycoin/skycoin/src/wallet"
	"github.com/skycoin/skycoin/src/wallet/sweep"
)

var (
	// DBVerifyCheckpointVersion is a checkpoint for determining if DB verification should be run.
	// Any DB upgrading from less than this version to equal or higher than this version will be forced to verify.
	// Update this version checkpoint if a newer version requires a new verification run.
	DBVerifyCheckpointVersion       = "0.27.1"
	dbVerifyCheckpointVersionParsed semver.Version
)

// Coin represents a fiber coin instance
type Coin struct {
	config Config
	logger *logging.Logger
}

// Run starts the node
func (c *Coin) Run() error {
	var db *dbutil.DB
	var w *wallet.Service
	var v *visor.Visor
	var d *daemon.Daemon
	var s *kvstorage.Manager
	var gw *api.Gateway
	var webInterface *api.Server
	var retErr error
	errC := make(chan error, 10)

	if c.config.Node.Version {
		fmt.Println(c.config.Build.Version)
		return nil
	}

	logLevel, err := logging.LevelFromString(c.config.Node.LogLevel)
	if err != nil {
		err = fmt.Errorf("Invalid -log-level: %v", err)
		c.logger.Error(err)
		return err
	}

	logging.SetLevel(logLevel)

	if c.config.Node.ColorLog {
		logging.EnableColors()
	} else {
		logging.DisableColors()
	}

	var logFile *os.File
	if c.config.Node.LogToFile {
		var err error
		logFile, err = c.initLogFile()
		if err != nil {
			c.logger.Error(err)
			return err
		}
	}

	var fullAddress string
	scheme := "http"
	if c.config.Node.WebInterfaceHTTPS {
		scheme = "https"
	}
	host := fmt.Sprintf("%s:%d", c.config.Node.WebInterfaceAddr, c.config.Node.WebInterfacePort)

	if c.config.Node.ProfileCPU {
		f, err := os.Create(c.config.Node.ProfileCPUFile)
		if err != nil {
			c.logger.Error(err)
			return err
		}

		if err := pprof.StartCPUProfile(f); err != nil {
			c.logger.Error(err)
			return err
		}
		defer pprof.StopCPUProfile()
	}

	if c.config.Node.HTTPProf {
		go func() {
			if err := http.ListenAndServe(c.config.Node.HTTPProfHost, nil); err != nil { //nolint:gosec // HTTP profiling interface, intentional use
				c.logger.WithError(err).Errorf("Listen on HTTP profiling interface %s failed", c.config.Node.HTTPProfHost)
			}
		}()
	}

	var wg sync.WaitGroup

	quit := make(chan struct{})

	// Catch SIGINT (CTRL-C) (closes the quit channel)
	go apputil.CatchInterrupt(quit)

	// Catch SIGUSR1 (prints runtime stack to stdout)
	go apputil.CatchDebug()

	// Parse the current app version
	appVersion, err := c.config.Build.Semver()
	if err != nil {
		c.logger.WithError(err).Errorf("Version %s is not a valid semver", c.config.Build.Version)
		return err
	}

	c.logger.Infof("App version: %s", appVersion)
	c.logger.Infof("OS: %s", runtime.GOOS)
	c.logger.Infof("Arch: %s", runtime.GOARCH)

	if err := params.CheckEnv(); err != nil {
		return err
	}

	wconf, err := c.ConfigureWallet()
	if err != nil {
		return err
	}
	dconf := c.ConfigureDaemon()
	vconf, err := c.ConfigureVisor()
	if err != nil {
		return err
	}
	sconf := c.ConfigureStorage()

	// Open the database
	c.logger.Infof("Opening database %s", c.config.Node.DBPath)
	db, err = visor.OpenDB(c.config.Node.DBPath, c.config.Node.DBReadOnly)
	if err != nil {
		c.logger.Errorf("Database failed to open: %v. Is another skycoin instance running?", err)
		return err
	}

	defer func() {
		if db != nil {
			c.logger.Info("Closing database")
			if err := db.Close(); err != nil {
				c.logger.WithError(err).Error("Failed to close DB")
			}
		}

		c.logger.Info("Goodbye")

		if logFile != nil {
			if err := logFile.Close(); err != nil {
				fmt.Println("Failed to close log file")
			}
		}
	}()

	cf := dbCheckConfig{
		ForceVerify:         c.config.Node.VerifyDB,
		ResetCorruptDB:      c.config.Node.ResetCorruptDB,
		AppVersion:          appVersion,
		DBCheckpointVersion: &dbVerifyCheckpointVersionParsed,
	}

	dv := dbVerify{
		blockchainPubkey: c.config.Node.blockchainPubkey,
		pqBlocks:         coin.PQBlockRule{Pubkey: c.config.Node.blockchainPQPubkey, ForkSeq: c.config.Node.PQForkSeq},
		multiSigner:      c.config.Node.multiSigner,
		logger:           c.logger,
		quit:             quit,
	}

	db, err = checkAndUpdateDB(db, cf, &dv)
	if err != nil {
		return err
	}

	c.logger.Infof("Coinhour burn factor for user transactions is %d", params.UserVerifyTxn.BurnFactor)
	c.logger.Infof("Max transaction size for user transactions is %d", params.UserVerifyTxn.MaxTransactionSize)
	c.logger.Infof("Max decimals for user transactions is %d", params.UserVerifyTxn.MaxDropletPrecision)

	c.logger.Info("wallet.NewService")
	w, err = wallet.NewService(wconf)
	if err != nil {
		c.logger.WithError(err).Error("wallet.NewService failed")
		return err
	}

	c.logger.Info("visor.New")
	v, err = visor.New(vconf, db, w)
	if err != nil {
		c.logger.WithError(err).Error("visor.New failed")
		return err
	}

	c.logger.Info("daemon.New")
	d, err = daemon.New(dconf, v)
	if err != nil {
		c.logger.WithError(err).Error("daemon.New failed")
		return err
	}

	var sweeper *sweep.Service
	if wconf.EnableWalletAPI {
		c.logger.Info("sweep.NewService")
		sweeper, err = sweep.NewService(sweep.Config{Dir: wconf.WalletDir, Finder: v.TransactionsFinder()}, w, v, d)
		if err != nil {
			c.logger.WithError(err).Error("sweep.NewService failed")
			return err
		}
	}

	c.logger.Info("kvstorage.NewManager")
	s, err = kvstorage.NewManager(sconf)
	if err != nil {
		c.logger.WithError(err).Error("kvstorage.NewManager failed")
		return err
	}

	c.logger.Info("api.NewGateway")
	gw = api.NewGateway(d, v, w, s)

	if c.config.Node.WebInterface {
		webInterface, err = c.createGUI(gw, sweeper, host, quit)
		if err != nil {
			c.logger.WithError(err).Error("c.createGUI failed")
			return err
		}

		fullAddress = fmt.Sprintf("%s://%s", scheme, webInterface.Addr())
		c.logger.Critical().Infof("Full address: %s", fullAddress)
	}

	c.logger.Info("visor.Init")
	wasGenesisEmpty := c.config.Node.GenesisSignatureStr == ""

	if err := v.Init(); err != nil {
		c.logger.WithError(err).Error("visor.Init failed")
		return err
	}

	// If genesis signature was empty before Init, get it from the genesis block that was just created
	if wasGenesisEmpty {
		gb, err := v.GetBlock(0) // Genesis block is always seq 0
		if err != nil {
			c.logger.WithError(err).Warning("Failed to get genesis block")
		} else if gb != nil {
			c.config.Node.GenesisSignatureStr = gb.Sig.Hex()
		}
	}

	// If genesis block was just created, write genesis info to fiber.toml
	if wasGenesisEmpty && c.config.Node.GenesisSignatureStr != "" {
		if err := c.config.Node.WriteFiberTomlGenesis(c.config.Node.GenesisSignatureStr); err != nil {
			c.logger.WithError(err).Warning("Failed to update fiber.toml with genesis info")
		} else {
			c.logger.Info("Updated fiber.toml with genesis credentials (address, pubkey, signature)")
		}
	}

	wg.Add(1)
	go func() {
		defer wg.Done()

		c.logger.Info("daemon.Run")
		if err := d.Run(); err != nil {
			c.logger.WithError(err).Error("daemon.Run failed")
			errC <- err
		}
	}()

	stopSweeper := make(chan struct{})
	if sweeper != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sweeper.Run(stopSweeper)
		}()
	}

	if c.config.Node.WebInterface {
		cancelLaunchBrowser := make(chan struct{})

		wg.Add(1)
		go func() {
			defer wg.Done()

			c.logger.Info("webInterface.Serve")
			if err := webInterface.Serve(); err != nil {
				close(cancelLaunchBrowser)
				c.logger.WithError(err).Error("webInterface.Serve failed")
				errC <- err
			}
		}()

		if c.config.Node.LaunchBrowser {
			go func() {
				select {
				case <-cancelLaunchBrowser:
					c.logger.Warning("Browser launching canceled")

					// Wait a moment just to make sure the http interface is up
				case <-time.After(time.Millisecond * 100):
					c.logger.Infof("Launching System Browser with %s", fullAddress)
					if err := webbrowser.Open(fullAddress); err != nil {
						c.logger.WithError(err).Error("webbrowser.Open failed")
					}
				}
			}()
		}
	}

	select {
	case <-quit:
	case retErr = <-errC:
		c.logger.WithError(err).Error("Received error from errC (something prior has failed)")
	}

	c.logger.Info("Shutting down...")

	if webInterface != nil {
		c.logger.Info("Closing web interface")
		webInterface.Shutdown()
	}

	c.logger.Info("Closing daemon")
	d.Shutdown()
	close(stopSweeper)

	c.logger.Info("Waiting for goroutines to finish")
	wg.Wait()

	return retErr
}

// NewCoin returns a new fiber coin instance
func NewCoin(config Config, logger *logging.Logger) *Coin {
	return &Coin{
		config: config,
		logger: logger,
	}
}

func (c *Coin) initLogFile() (*os.File, error) {
	logDir := filepath.Join(c.config.Node.DataDirectory, "logs")
	if err := createDirIfNotExist(logDir); err != nil {
		c.logger.WithError(err).Errorf("createDirIfNotExist(%s) failed", logDir)
		return nil, fmt.Errorf("createDirIfNotExist(%s) failed: %v", logDir, err)
	}

	// open log file
	tf := "2006-01-02-030405"
	logfile := filepath.Join(logDir, fmt.Sprintf("%s-v%s.log", time.Now().Format(tf), c.config.Build.Version))

	f, err := os.OpenFile(logfile, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600) //nolint:gosec // Log file creation
	if err != nil {
		c.logger.WithError(err).Errorf("os.OpenFile(%s) failed", logfile)
		return nil, err
	}

	hook := logging.NewWriteHook(f)
	logging.AddHook(hook)

	return f, nil
}

// ConfigureVisor sets the visor config values
func (c *Coin) ConfigureVisor() (visor.Config, error) {
	vc := visor.NewConfig()

	// Use distribution addresses from fiber.toml if available, otherwise use hardcoded MainNetDistribution
	if len(c.config.Node.distributionAddresses) > 0 {
		vc.Distribution = params.Distribution{
			MaxCoinSupply:        c.config.Node.distributionMaxCoinSupply,
			InitialUnlockedCount: c.config.Node.distributionUnlockedCount,
			UnlockAddressRate:    c.config.Node.distributionUnlockRate,
			UnlockTimeInterval:   c.config.Node.distributionUnlockInterval,
			Addresses:            c.config.Node.distributionAddresses,
		}
		if err := vc.Distribution.Validate(); err != nil {
			return visor.Config{}, fmt.Errorf("invalid distribution: %w", err)
		}
	} else {
		vc.Distribution = params.MainNetDistribution
	}

	vc.BlockPublisher = c.config.Node.RunBlockPublisher
	vc.Arbitrating = c.config.Node.RunBlockPublisher

	vc.BlockchainPubkey = c.config.Node.blockchainPubkey
	vc.BlockchainSeckey = c.config.Node.blockchainSeckey
	vc.PQBlocks = coin.PQBlockRule{Pubkey: c.config.Node.blockchainPQPubkey, ForkSeq: c.config.Node.PQForkSeq}
	vc.BlockchainPQSeckey = c.config.Node.blockchainPQSeckey
	vc.PQAddressForkSeq = c.config.Node.PQAddressForkSeq
	vc.MultiSigner = c.config.Node.multiSigner

	vc.UnconfirmedVerifyTxn = c.config.Node.UnconfirmedVerifyTxn
	vc.CreateBlockVerifyTxn = c.config.Node.CreateBlockVerifyTxn
	vc.MaxBlockTransactionsSize = c.config.Node.MaxBlockTransactionsSize

	vc.GenesisAddress = c.config.Node.genesisAddress
	vc.GenesisSignature = c.config.Node.genesisSignature
	vc.GenesisTimestamp = c.config.Node.GenesisTimestamp
	vc.GenesisCoinVolume = c.config.Node.GenesisCoinVolume

	return vc, nil
}

// ConfigureWallet sets the wallet config values
func (c *Coin) ConfigureWallet() (wallet.Config, error) {
	wc := wallet.NewConfig()

	wc.WalletDir = c.config.Node.WalletDirectory
	_, wc.EnableWalletAPI = c.config.Node.enabledAPISets[api.EndpointsWallet]
	_, wc.EnableSeedAPI = c.config.Node.enabledAPISets[api.EndpointsInsecureWalletSeed]

	// Initialize wallet default crypto type
	cryptoType, err := crypto.CryptoTypeFromString(c.config.Node.WalletCryptoType)
	if err != nil {
		return wallet.Config{}, fmt.Errorf("wallet crypto type: %w", err)
	}

	wc.CryptoType = cryptoType

	bc := c.config.Node.Fiber.Bip44Coin
	wc.Bip44Coin = &bc

	return wc, nil
}

// ConfigureStorage sets the key-value storage config values
func (c *Coin) ConfigureStorage() kvstorage.Config {
	sc := kvstorage.NewConfig()

	sc.StorageDir = c.config.Node.KVStorageDirectory
	_, sc.EnableStorageAPI = c.config.Node.enabledAPISets[api.EndpointsStorage]
	sc.EnabledStorages = c.config.Node.EnabledStorageTypes

	return sc
}

// ConfigureDaemon sets the daemon config values
func (c *Coin) ConfigureDaemon() daemon.Config {
	dc := daemon.NewConfig()

	dc.Pool.DefaultConnections = c.config.Node.DefaultConnections
	dc.Pool.MaxConnections = c.config.Node.MaxConnections
	dc.Pool.MaxOutgoingConnections = c.config.Node.MaxOutgoingConnections
	dc.Pool.MaxDefaultPeerOutgoingConnections = c.config.Node.MaxDefaultPeerOutgoingConnections
	dc.Pool.MaxIncomingConnections = c.config.Node.MaxIncomingConnections
	dc.Pool.MaxIncomingMessageLength = c.config.Node.MaxIncomingMessageLength
	dc.Pool.MaxOutgoingMessageLength = c.config.Node.MaxOutgoingMessageLength

	dc.Pex.DataDirectory = c.config.Node.DataDirectory
	dc.Pex.Disabled = c.config.Node.DisablePEX
	dc.Pex.NetworkDisabled = c.config.Node.DisableNetworking
	dc.Pex.Max = c.config.Node.PeerlistSize
	dc.Pex.DownloadPeerList = c.config.Node.DownloadPeerList
	dc.Pex.PeerListURL = c.config.Node.PeerListURL
	dc.Pex.DisableTrustedPeers = c.config.Node.DisableDefaultPeers
	dc.Pex.CustomPeersFile = c.config.Node.CustomPeersFile
	dc.Pex.DefaultConnections = c.config.Node.DefaultConnections

	dc.Daemon.MaxOutgoingMessageLength = uint64(c.config.Node.MaxOutgoingMessageLength) //nolint:gosec
	dc.Daemon.MaxIncomingMessageLength = uint64(c.config.Node.MaxIncomingMessageLength) //nolint:gosec
	dc.Daemon.MaxBlockTransactionsSize = c.config.Node.MaxBlockTransactionsSize
	dc.Daemon.MaxLastBlocksCount = c.config.Node.MaxLastBlocksCount
	dc.Daemon.DefaultConnections = c.config.Node.DefaultConnections
	dc.Daemon.DisableOutgoingConnections = c.config.Node.DisableOutgoingConnections
	dc.Daemon.DisableIncomingConnections = c.config.Node.DisableIncomingConnections
	dc.Daemon.DisableNetworking = c.config.Node.DisableNetworking
	dc.Daemon.LegacyPeerCompat = c.config.Node.LegacyPeerCompat
	dc.Daemon.Port = c.config.Node.Port
	dc.Daemon.Address = c.config.Node.Address
	dc.Daemon.LocalhostOnly = c.config.Node.LocalhostOnly
	dc.Daemon.MaxConnections = c.config.Node.MaxConnections
	dc.Daemon.MaxOutgoingConnections = c.config.Node.MaxOutgoingConnections
	dc.Daemon.DataDirectory = c.config.Node.DataDirectory
	dc.Daemon.LogPings = !c.config.Node.DisablePingPong
	dc.Daemon.BlockchainPubkey = c.config.Node.blockchainPubkey
	dc.Daemon.GenesisHash = c.config.Node.genesisHash
	dc.Daemon.UserAgent = c.config.Node.userAgent
	dc.Daemon.UnconfirmedVerifyTxn = c.config.Node.UnconfirmedVerifyTxn
	dc.Daemon.BlockRoundTimeout = c.config.Node.BlockRoundTimeout

	if c.config.Node.OutgoingConnectionsRate == 0 {
		c.config.Node.OutgoingConnectionsRate = time.Millisecond
	}
	dc.Daemon.OutgoingRate = c.config.Node.OutgoingConnectionsRate

	return dc
}

func (c *Coin) createGUI(gw *api.Gateway, sweeper *sweep.Service, host string, quit chan struct{}) (*api.Server, error) {
	config := api.Config{
		DisableCSRF:        c.config.Node.DisableCSRF,
		DisableHeaderCheck: c.config.Node.DisableHeaderCheck,
		DisableCSP:         c.config.Node.DisableCSP,
		ReadTimeout:        c.config.Node.HTTPReadTimeout,
		WriteTimeout:       c.config.Node.HTTPWriteTimeout,
		IdleTimeout:        c.config.Node.HTTPIdleTimeout,
		EnabledAPISets:     c.config.Node.enabledAPISets,
		HostWhitelist:      c.config.Node.hostWhitelist,
		Health: api.HealthConfig{
			BuildInfo: readable.BuildInfo{
				Version: c.config.Build.Version,
				Commit:  c.config.Build.Commit,
				Branch:  c.config.Build.Branch,
			},
			Fiber:            c.config.Node.Fiber,
			DaemonUserAgent:  c.config.Node.userAgent,
			BlockPublisher:   c.config.Node.RunBlockPublisher,
			BlockchainPubkey: c.config.Node.blockchainPubkey,
			PQBlocks:         coin.PQBlockRule{Pubkey: c.config.Node.blockchainPQPubkey, ForkSeq: c.config.Node.PQForkSeq},
			PQAddressForkSeq: c.config.Node.PQAddressForkSeq,
			MultiSigner:      c.config.Node.multiSigner,
		},
		Username:     c.config.Node.WebInterfaceUsername,
		Password:     c.config.Node.WebInterfacePassword,
		ShutdownChan: quit,
	}
	if sweeper != nil {
		config.Sweeper = sweeper
	}

	// -enable-gui and -web-wallet serve the same wallet. With the WALLET API set
	// it keeps the wallets in the node, and without it in the browser.
	if c.config.Node.EnableGUI || c.config.Node.WebWallet {
		if dir := c.config.Node.GUIDirectory; dir != "" {
			config.WebWallet = gui.HandlerFS(os.DirFS(dir))
		} else {
			wallet, err := gui.Handler()
			if err != nil {
				return nil, err
			}
			config.WebWallet = wallet
		}
		config.UI2 = func(client *api.Client) http.Handler {
			return ui2.Handler(client, ui2.Options{Build: cipherwasm.Version})
		}
	}

	var s *api.Server
	if c.config.Node.WebInterfaceHTTPS {
		// Verify cert/key parameters, and if neither exist, create them
		exists, err := checkCertFiles(c.config.Node.WebInterfaceCert, c.config.Node.WebInterfaceKey)
		if err != nil {
			c.logger.WithError(err).Error("checkCertFiles failed")
			return nil, err
		}

		if !exists {
			c.logger.Infof("Autogenerating HTTP certificate and key files %s, %s", c.config.Node.WebInterfaceCert, c.config.Node.WebInterfaceKey)
			if err := createCertFiles(c.config.Node.WebInterfaceCert, c.config.Node.WebInterfaceKey); err != nil {
				c.logger.WithError(err).Error("createCertFiles failed")
				return nil, err
			}

			c.logger.Infof("Created cert file %s", c.config.Node.WebInterfaceCert)
			c.logger.Infof("Created key file %s", c.config.Node.WebInterfaceKey)
		}

		s, err = api.CreateHTTPS(host, config, gw, c.config.Node.WebInterfaceCert, c.config.Node.WebInterfaceKey)
		if err != nil {
			c.logger.WithError(err).Error("Failed to start web")
			return nil, err
		}
	} else {
		var err error
		s, err = api.Create(host, config, gw)
		if err != nil {
			c.logger.WithError(err).Error("Failed to start web")
			return nil, err
		}
	}

	return s, nil
}

// checkCertFiles returns true if both cert and key files exist, false if neither exist,
// or returns an error if only one does not exist
func checkCertFiles(cert, key string) (bool, error) {
	doesFileExist := func(f string) (bool, error) {
		if _, err := os.Stat(f); err != nil {
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}

	certExists, err := doesFileExist(cert)
	if err != nil {
		return false, err
	}

	keyExists, err := doesFileExist(key)
	if err != nil {
		return false, err
	}

	switch {
	case certExists && keyExists:
		return true, nil
	case !certExists && !keyExists:
		return false, nil
	case certExists && !keyExists:
		return false, fmt.Errorf("certfile %s exists but keyfile %s does not", cert, key)
	default: // !certExists && keyExists
		return false, fmt.Errorf("keyfile %s exists but certfile %s does not", key, cert)
	}
}

func createCertFiles(certFile, keyFile string) error {
	org := "skycoin daemon autogenerated cert"
	validUntil := time.Now().Add(10 * 365 * 24 * time.Hour)
	cert, key, err := certutil.NewTLSCertPair(org, validUntil, nil)
	if err != nil {
		return err
	}

	if err := os.WriteFile(certFile, cert, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(keyFile, key, 0600); err != nil {
		_ = os.Remove(certFile) //nolint:errcheck
		return err
	}

	return nil
}

// ParseConfig prepare the config
func (c *Coin) ParseConfig() error {
	return c.config.postProcess()
}

// InitTransaction creates the genesis transaction
func InitTransaction(uxID string, genesisSecKey cipher.SecKey, dist params.Distribution) (coin.Transaction, error) {
	if err := dist.Validate(); err != nil {
		return coin.Transaction{}, fmt.Errorf("invalid distribution: %w", err)
	}

	var txn coin.Transaction

	output, err := cipher.SHA256FromHex(uxID)
	if err != nil {
		return coin.Transaction{}, fmt.Errorf("invalid uxid: %w", err)
	}
	if err := txn.PushInput(output); err != nil {
		return coin.Transaction{}, err
	}

	addrs, err := dist.AddressesDecoded()
	if err != nil {
		return coin.Transaction{}, err
	}
	for _, addr := range addrs {
		if err := txn.PushOutput(addr, dist.AddressInitialBalance()*droplet.Multiplier, 1); err != nil {
			return coin.Transaction{}, err
		}
	}

	if err := txn.SignInputs([]cipher.SecKey{genesisSecKey}); err != nil {
		return coin.Transaction{}, err
	}

	if err := txn.UpdateHeader(); err != nil {
		return coin.Transaction{}, err
	}

	if err := txn.Verify(); err != nil {
		return coin.Transaction{}, err
	}

	log.Printf("signature= %s", txn.Sigs[0].Hex())
	return txn, nil
}

func createDirIfNotExist(dir string) error {
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		return nil
	}

	return os.Mkdir(dir, 0750)
}

func init() {
	dbVerifyCheckpointVersionParsed = semver.MustParse(DBVerifyCheckpointVersion)
}

# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).

## Unreleased

### Added

- Browser wallets in ui2 have a backup page in Settings. It downloads a text
  file per wallet with the addresses of every account, one per line, and
  links to each wallet's seed.
- skycoin web's ui2 pages have a Nodes page, linked from Coins, that points
  each fiber coin at another node and sets Bitcoin's Electrum servers, as
  the Angular wallet's nodes page did. skycoin web reads the chosen node
  itself, through `--socks5-proxy` and with the node's own CSRF token, and
  keeps the choice in `node-urls.json` in the first wallet directory. The
  API is `GET` and `PUT /api/v1/coins/nodes`.
- Browser wallets in ui2 can add bip44 accounts, as node wallets can. Each
  new account's used addresses are found with the 20 address gap limit, a
  scan covers every account, and balance, sending and auto-move read all of
  them. The wasm cipher's `bip44AccountXPub` and `bip44Addresses` take an
  optional account index last, 0 when it is left out.
- ui2 shows an approximate USD value on the send form, the send review and
  the history, as the Angular wallet did. The browser reads the coin's
  `price_ticker_id` from coinpaprika or coingecko every 10 minutes and names
  the source beside the value. Nothing is shown when the price cannot be
  read.
- SkyDEX market responses carry a stable `message_code` and `params` beside the
  English `message`, so clients can show translated text. The codes are listed
  in `src/skydex/skydex-design.md`.
- `visor.Config` has two optional hooks for fiber chains that keep their own
  state in the blocks, such as CX chains. `BlockBodyFinish` sets the body of
  each block the publisher makes, and `BlockCheck` can refuse a block before
  it is executed. Both are nil on Skycoin, which behaves as before.
- The web wallet and its ui2 pages have a Simplified Chinese translation.
  Embedded in the Skywire dashboard the wallet starts in the dashboard
  language, and Coin Hours is translated wherever it is shown.
  `make check-lang-zh` runs in CI and fails when an English text has no
  Chinese entry.
- `skycoin explorer --files-folder <dir>` rebrands the server rendered explorer
  without a rebuild. Files in the folder replace the embedded static files,
  `search.xml` and translations, and `brand.json` sets the name, links, menu
  and footer. See `docs/clients/explorer.md`. A folder that does not exist
  now stops the explorer at startup. Operators: if `--files-folder` still
  names a deleted Angular build, remove the flag.

### Changed

- "Load wallet" in ui2 is now "Restore from seed" in every language, for browser
  and node wallets. It read like opening a wallet that was saved before.
- New addresses and Scan addresses of a browser wallet are above its address
  list, so a long list no longer hides them.
- The cipher wasm registry moved from `src/skycoin-web/src/gui` to
  `src/ui2/cipherwasm`, so it outlives the Angular wallet. `RegisterCipherWasm`,
  `CipherWasmRegistered`, `CipherWasmVersion`, `ServeCipherWasm` and
  `ServeWasmExecJS` are now `Register`, `Registered`, `Version`, `ModuleServe`
  and `LoaderServe` there. `cmd/skycoin-web/commands.RegisterCipherWasm` is
  unchanged.
- ui2 serves its own favicon, icon, fonts, QR code script and bip39 word
  list from its static files, and `/favicon.ico` at its mount point. It no
  longer loads them from the Angular wallet's build. Only the cipher wasm and
  its loader stay at the host's `/assets/scripts/`.

### Removed

- The Angular wallet in `src/skycoin-web`, with its committed build, the
  `gui` package that embedded it, its npm tooling and Dependabot entry, the
  shared ESLint base, `ci-scripts/check-onpush-marks.js`,
  `ci-scripts/web-wallet-check` and the `install-deps-ui`, `lint-ui`,
  `test-ui`, `build-ui`, `check-ui`, `check-onpush` and `check-lang` make
  targets. ui2 replaced it. The cipher wasm is in `src/ui2/cipherwasm`.
- The WebdriverIO web wallet specs in `ci-scripts/wallet-e2e` and
  `make install-deps-wallet-e2e`. `make test-web-wallet-joint-e2e` and
  `make test-web-wallet-send-e2e` now run Go tests in `src/ui2/integration`
  that drive the ui2 pages of `skycoin web` as a browser wallet does, with
  the keys and signatures of the wasm cipher's Go code. CI no longer runs
  the Angular wallet's lint, OnPush, Chinese catalog, unit test and bundle
  checks; ui2's catalogs are checked by its Go tests.
- The node (`-enable-gui`, `-web-wallet`) and `skycoin web` no longer serve
  the Angular wallet, and ui2 has no Classic wallet link. `/angular/...`
  redirects to the root with a 301, where ui2 opens the page of the Angular
  route in the fragment, such as `#/send` or `#/settings/backup`. The
  Angular service workers get a safety worker that unregisters them.
  `-gui-dir` and `skycoin web --gui-dir` are deprecated and do nothing.
  `ui2.Options.Classic` is ignored, and `api.Config.WebWallet`,
  `api.MountAngular` and `api.SafetyWorker` are gone; `api.AngularRedirect`
  serves the redirect. `gui_enabled` in `/api/v1/health` now says whether
  ui2 is served. Operators: remove `-gui-dir` or `--gui-dir` from unit files.
- The Angular wallet's buy page, with its purchase service and teller
  status pipe. It used swaplab.cc, whose API no longer answers, and its menu
  link was already hidden. ui2 never had the page.
- The Angular explorer in `explorer/`, with its committed build, npm tooling
  and browser e2e specs. The server rendered explorer replaced it.
- `skycoin explorer` no longer serves the Angular explorer. `/angular/...` and
  `/classic/...` redirect to the same page of the server rendered explorer,
  and paths no page has get its 404 page.

### Fixed

- ui2 turns off the browser wallet forms that need a seed or a password when the
  page is not secure, such as `http://` on a LAN address, and says why. They
  took the seed and then saved nothing, as browsers offer no WebCrypto there.
- A node built without version -ldflags, such as `skywire skycoin daemon`,
  reported the old 0.28.7 in `/api/v1/health`. The version now comes from
  the Go build info when -ldflags do not set it.
- Bip44 wallets kept in the browser in ui2 are scanned for used addresses
  when the wallet list, the history or the wallet's page opens. Coins sent to
  an address past the stored ones, such as Skywire rewards paid to an account
  xpub, did not show until Scan addresses was pressed.

## 0.28.8

### Added

- The node can sweep exposed addresses on its own. A rule per wallet, kept in
  `sweep.json` in the wallet directory and off by default, has two levels.
  Level 1 is one switch that moves the confirmed coins of every exposed
  address, on every block, to the next unused address of a later account,
  another wallet or a fixed address. Level 2 maps a source, one address or a
  bip44 account, to its own destination, and an address no mapping covers
  falls back to level 1 when it is on. An address is exposed when it belongs
  to an account whose xpub was shared or when it has sent, and the has sent
  inclusion can be turned off so a rule covers only what it lists. A sweep
  burns every coin hour of its inputs, the highest fee the rules allow, so a
  spend of the same outputs paid from their own hours can at best tie it. An
  encrypted wallet is swept only while the node holds its password in memory.
  A single address that never sent is never swept, and an exposed
  destination is refused.
  `skycoin-cli sweepRule [wallet]` shows the rule or sets it, with `--map`
  for level 2, and `sweepUnlock` and `sweepLock` hand the node the password
  of an encrypted wallet and take it back.
- The browser cipher, skycoin-lite, runs the same sweep rule code as the node
  through `sweepCheck` and `sweepPlan`, so a wallet kept in the browser can
  be swept by the page with the node's exposure, routing and fee rules.
- The ui2 and Angular wallets sweep wallets kept in the browser too. The
  rule is kept in the browser and the password only in the page's memory
  for the time chosen, so such a wallet is swept only while its page is open and
  unlocked, which also moves everything already waiting. Hardware wallets
  are left out, since the device must confirm every signature.
- The sweep panels of both web wallets show level 1 on top and the mappings,
  the has sent toggle, shared accounts and extra addresses under Advanced.
- A server rendered explorer, built with templ and htmx in the
  `src/explorerui` package, is now the explorer at `/` and the `/app/` paths.
  It serves every page of the Angular one at the same paths, the blocks list,
  blocks, transactions, addresses with their unspent outputs, unconfirmed
  transactions, the rich list and search, and every page renders without
  JavaScript. The Angular explorer moves to `/angular/`, where `/classic/`
  redirects, and the `/ui2/` paths it was tried at redirect to the plain ones.
- `/api/v1/richlist` takes `offset` to page through the list and returns
  `total`, the length of the whole list. The node builds the list once per
  block instead of on every request.
- Joint transactions in the CLI, where several wallets spend their own
  outputs in one transaction. `createJointTransaction` builds it unsigned from
  given outputs of any owner with coins and coin hours set by hand.
  `signTransaction` signs only the inputs the wallet owns, or those named with
  `--sign-indexes`, and says how many inputs are signed.
  `decodeRawTransaction --review` shows each input with its owner and whether
  it is signed, each output, the fee and whether the transaction is ready.
- A Joint transaction page in the web wallet, linked from Send. Create picks
  your outputs, takes the other party's output hashes and outputs with coins
  and coin hours set by hand, shows the fee against the minimum, and gives the
  unsigned transaction to copy. Co-sign reviews a pasted transaction, marks
  your inputs and outputs and which inputs are signed, signs only your inputs
  in a node wallet or in the browser, and broadcasts once every input is
  signed. The web wallet server's sign endpoint takes `sign_indexes` for this.
- A server rendered wallet at `/ui2/`, beside the Angular wallet, built with
  templ and htmx in the importable `src/ui2` package. It lists the node's
  wallets with their balances, addresses and history, and shows the node and
  blockchain status.
- `/ui2/` creates and loads wallets kept in the node, bip44 by default, with
  the new seed shown once and typed back before the wallet is made. A bip44
  wallet shows each account's Account xPub, the depth 3 key the Skywire
  reward system asks for, apart from its chain xPubs.
- `api.Client.WalletXPub` reads `GET /api/v1/wallet/xpub`.
- `/ui2/` sends coins from wallets kept in the node. The change goes to an
  unused address of the wallet unless one is named, and the review warns
  when the destination or the change address has been used, or when the
  destination has spent and so exposed its key. Addresses of the wallet
  that have spent and still hold coins are marked, with a way to move
  their coins to an unused address of the same wallet.
- On a node that keeps no wallets, as with `-web-wallet`, `/ui2/` lists, makes
  and loads wallets kept in the browser, in the classic wallet's storage format
  so each UI opens the other's wallets. A new browser wallet always has a
  password. Seeds, keys and passwords stay in the browser, which sends the
  server public data only.
- `/ui2/` sends from wallets kept in the browser, and moves coins off their
  exposed addresses. The node builds the unsigned transaction, and the page
  checks its outputs against the form before it signs with the wasm cipher.
  The change goes to a new address of the wallet.
- `skycoin-web` serves the same `/ui2/` beside its Angular wallet, reading the
  node through its own `/api` proxy. `api.HandlerClient` is an API client that
  calls a handler in process.
- skydex-client serves its server rendered UI, built with templ and htmx, at
  the root. The React UI moves to `/angular/`, and `/ui2/` redirects to the
  root.
- The server rendered wallet is the default at the root of the node GUI and
  of `skycoin web`. The Angular wallet moves to `/angular/`, rebuilt with that
  base, and `/ui2/` redirects to the root. Its assets stay at the root as
  well, and `/ngsw-worker.js` answers with Angular's safety worker so the
  service worker the old root wallet registered removes itself.
- `ui2.Options` has `Root`, where the pages find the API and the cipher, and
  `Classic` is only the link to the Angular wallet, `angular/` by default.
- The server rendered wallet supports the Skywallet at `/hw`: it sets up the
  device's seed, PIN, passphrase protection and label, adds its wallet to the
  browser in the Angular wallet's format, and sends with the device signing.
- A send too large for one transaction can go as several. `split` in
  `POST /api/v1/wallet/transaction` and `POST /api/v2/transaction` makes
  `transaction.CreateSplit` build every part at once from disjoint outputs,
  so no part spends another's change and all of them can be injected in
  any order. The CLI, ui2 and skycoin-web send in parts this way.
- `/ui2/` gained the rest of the Angular wallet's pages: settings, backup,
  outputs and pending transactions, offline, unsigned and joint
  transactions, password reset, bip44 accounts, address QR codes and
  payment links, a QR scanner, post-quantum and temporary browser wallets,
  and under `skycoin web` pages for Bitcoin, Ether and ERC-20 tokens.
- `/api/v1/version` reports the build commit of a node built without
  `-ldflags`, so a develop build can be told apart from the last tag.
- An open `/ui2/` tab reloads itself onto a new build of the node. It checks
  `/build` every minute and on focus, and waits while a send, a dialog,
  unlocked keys or typed input would be lost, showing a notice instead.

### Changed

- Exported booleans and predicates no longer start with is or has, for
  example `Wallet.IsEncrypted` is now `Encrypted` and
  `Transaction.IsFullySigned` is now `FullySigned`. JSON keys and wire
  names are unchanged. Code importing these packages must be updated.
- Startup, config, encoder and gnet code returns errors where it panicked
  on bad input, such as a bad `USER_*` override or `fiber.toml` key.
  `params.Distribution` accessors and the config constructors now return
  an error.
- The module and CI build with Go 1.27.3.
- Go dependencies are updated, among them modernc.org/sqlite 1.63.0,
  modernc.org/libc 1.82.13, klauspost/compress 1.20.5 and sirupsen/logrus
  at its master branch.

### Fixed

- The node now scans every skycoin bip44 and xpub wallet it keeps for used
  addresses past its last one, at start and on each new block, with a gap of
  20. A reward paid to the next index of an account xpub showed up only after
  a manual scan or in the Angular wallet, never in the ui2 wallet or the CLI.
- The web wallet with `--wallet-dir` passed `/api/v1/wallet/scan` on to the
  remote node, which has no such wallet and refuses the endpoint, so its
  wallets could not be scanned at all. It now scans them itself, asking the
  node which addresses received coins, and scans every bip44 and xpub wallet
  it keeps at start and once a minute with a gap of 20.
- The hardware wallet signer sent each input's address index as a path of
  that many zeros, so the device signed index 0 inputs with no key and others
  with the key of index 0. It now sends the index itself.
- A bip44 or xpub wallet showed no balance for coins sent to addresses past
  the ones it listed, as reward payouts to new xpub indexes are. The web wallet
  looked for used addresses only when a wallet was made. It now looks with each
  balance refresh while the node is in sync, for wallets kept in the browser
  and in the node, and each wallet's options have Scan Addresses. The node's
  bip44 and xpub `ScanAddresses` and `/api/v1/wallet/scan` keep scanning
  until `num` addresses in a row are unused, the BIP44 gap limit, where they
  stopped after the first `num` before.
- `cli nextAddress` and new xpub wallets derive a bip44 account xpub (depth 3)
  to its external chain, m/44'/8000'/0'/0/i, the addresses other wallets scan.
  They derived m/44'/8000'/0'/i before. A chain xpub (depth 4) works as before.
  An existing xpub wallet keeps its stored chain and logs a warning if it was
  made from an account xpub. Make a new xpub wallet to get the right addresses.
- The web wallet sent the change of a deterministic wallet kept in the browser
  back to the address it spent from. It now goes to the wallet's next
  address, which is added to the wallet once the transaction is sent. The
  advanced send form fills that address in as the change address, where it
  can be changed. A bip44 wallet's new change address is now also added only
  once the transaction is sent.
- Unlocking an encrypted deterministic browser wallet uses the next seed
  after its addresses, not an older stored one.
- `/ui2/` warned that CSRF was not working on any node with CSRF off, such
  as node.skycoin.com, where the wallet API is off and the wallets live in
  the browser. It now warns only when the wallet API is on, as the Angular
  wallet does. A host app such as the skywire hypervisor can turn the
  skycoin-web warning off with `NODE_CSRF_GUARDS_ACCESS`.
- skycoin-web no longer spins for an hour on a send when the node cannot be
  reached. The node check is retried, and a send fails with a message after
  30 seconds.
- skydex-client refuses cross-site writes on its whole control API. Before,
  only the `/ui2` client had the same-origin check.

## 0.28.7

### Added

- `encoder.DeserializeRawNoCopy` and `encoder.DeserializeRawToValueNoCopy`
  decode without copying the input first, for callers that own it.
- `POST /api/v1/wallet/newAccount` adds an account to a bip44 wallet.
- `GET /api/v1/wallet/xpub` also returns the first 5 addresses the key
  derives, and skycoin-web lists them under each xpub.
- `skycoin-cli sweep` moves every coin in a wallet to one new address, whose
  public key has never been revealed.
- `send`, `createRawTransaction` and `createRawTransactionV2` warn when a
  destination address has already spent, since its public key is on the
  blockchain.
- Post-quantum block signatures. With `blockchain_pq_pubkey_str` and
  `pq_fork_seq` set, every block from that height must also carry an ML-DSA-44
  signature by the post-quantum publisher key. Peers on protocol version 3 pass
  the signatures to each other ahead of the blocks, and older peers keep
  following the chain on the secp256k1 signature alone. `skycoin cli pqKeyGen`
  makes the key pair, and `/health` reports the rule. Off by default.
- Post-quantum addresses. From `pq_address_fork_seq`, coins can go to version 1
  addresses, which hash an ML-DSA-44 public key, and type 1 transactions spend
  them with a witness carried beside the transaction. Peers on protocol version
  4 pass the witnesses to each other. Older nodes stop at the first block with a
  type 1 transaction. `skycoin cli pqAddressGen` and `skycoin cli pqSend` make
  and spend these addresses. Off by default.
- A `pq` wallet type. It derives ML-DSA-44 keys from its seed and holds version
  1 addresses, and it can be encrypted, recovered and used to send coins like a
  deterministic wallet. `skycoin cli walletCreate -t pq` creates one.
  A send that needs more post-quantum inputs than fit the transaction size
  limit fails at once and says so. The skycoin-lite cipher derives and signs
  for pq wallets.
- The startup database check, and `cli checkdb`, verify the post-quantum block
  signatures as well. With `FIBER_TOML` set, `cli checkdb` takes the publisher
  keys from that coin's config, so it now works for fibercoins; before, it
  checked every database against skycoin's key.
- Multi-signer blocks for fiber chains, stage 1 of
  `docs/multi-signer-fiber.md`. With `block_signers` set, blocks from
  `multi_signer_fork_seq` are proposed in turn by the listed signers and are
  final once `block_signer_threshold` of them have signed. A signer signs at
  most one block per height. Peers on protocol version 5 pass the proposals and
  signatures to each other, and the block endpoints and `/health` show the
  signers. Off by default.
- skycoin-web holds and sends Ether, ERC-20 tokens and Bitcoin, adds fiber
  coins and tokens, and makes bip44 and post-quantum wallets in the browser.
  It also gains offline signing, bulk send, a QR scanner in the send form, seed
  backup, a network page and a Skywallet settings page, and installs as a PWA.

### Changed

- The node's wallet GUI is now skycoin-web, the wallet `skycoin web` serves.
  `-enable-gui` serves it with the wallets kept in the node, and `-web-wallet`
  serves it without the `WALLET` API set, with the wallets kept in the browser.
  `-gui-dir` now takes a skycoin-web build directory. The old GUI in
  `src/gui/static` is gone; its features moved into skycoin-web, except the
  exchange page, whose service no longer answers, and firmware updates, which
  the Skywallet tools do.
- Change goes to a new address by default, in the node and in the CLI.
  Deterministic and xpub wallets generate their next address for it, as bip44
  wallets already used their change chain, so a spend no longer sends coins
  back to an address whose public key it has just revealed. Collection wallets
  keep the old default. An unsigned request from an encrypted deterministic
  wallet must now name a change address, because generating one needs the
  password.
- The module needs Go 1.27, for `crypto/mldsa`.
- The TinyGo build of the skycoin-lite cipher is built with the 0magnet TinyGo
  fork at 0.43.0. TinyGo 0.41 does not support Go 1.27, and the 0.42 fork
  crashes in LLVM on `crypto/mldsa`.
- The hardware wallet protobuf messages and firmware moved into this module.
- The repository is licensed AGPL-3.0, and the front end manifests say so.

### Fixed

- skycoin-web encrypts a wallet created with a password in the wallet service.
  The onboarding form ignored the password and wrote the seed in plain text.
- A wallet created in skycoin-web shows its accounts, xpub keys and encrypt
  option without a page reload.
- skycoin-web adds a change address when asked for one. It ignored the `chain`
  parameter and always added an external address.
- The node and the CLI report their real version. Since 0.27.1 every build
  reported 0.27.1 in `/api/v1/version`, `/health` and the peer user agent. The
  release workflow now stamps the tag into the version. The node records its
  version in the database, so an older build refuses a database 0.28.7 opened.
- skycoin-web refuses cross-origin writes and no longer allows any origin.

## 0.28.6

### Added

- New wallets default to BIP44 (HD, multicoin-capable). The API exposes the
  account-level xpub, and both wallet GUIs nest addresses under it with their
  derivation paths.
- SkyDEX exchange engine (`skydex-market`, `skydex-client`).
- `/health` reports `blockchain_pubkey`.
- The default binary, the web wallet and the explorer build with TinyGo; the
  release adds a TinyGo archive for linux/amd64.
- skycoin-lite's wasm cipher can be registered from any wasm program and
  reports the toolchain and commit it was built from.
- Web wallet: optional password on create, custom node, `--socks5-proxy`,
  node and electrum health checks, a known-servers list, sub-path deployment.
- `--pprofmode` / `--pprofaddr` for the explorer and web wallet.
- A documentation site (MkDocs) and a security policy.

### Changed

- skycoin no longer depends on skywire: the utility packages it used are
  inlined. `go run github.com/skycoin/skycoin@latest` failed on 0.28.5 because
  the skywire version it required no longer verifies.
- The three Angular front-ends use the esbuild `@angular/build` builder,
  OnPush change detection and strict TypeScript; all three are built, linted
  and tested in CI.
- The web wallet serves with `net/http` instead of gin; the API streams JSON
  instead of buffering it, and one gzip middleware (klauspost/compress/gzhttp)
  replaces two.
- skycoin-lite returns errors instead of panicking.
- The goreleaser path and the Electron client are removed.
- Every Go and npm dependency is updated to its latest working version.

### Fixed

- Untrusted input no longer panics or exhausts memory.
- `walletKeyExport` works on an unencrypted BIP44 wallet; address generation
  for collection wallets no longer underflows.
- gnet: `sendLoop` no longer spins on a closed queue, callbacks run outside the
  strand, and a data race in the tests is gone.
- The web wallet signs server-managed wallets on the server again instead of
  asking for a seed.
- secp256k1 ECDH allocates ~41% less.

## 0.28.5

### Added

- **BIP44 Chain Selection**
  - `/api/v1/wallet/newAddress` now accepts `chain` parameter (`external`/`change`) and `account` parameter for BIP44 wallets
  - CLI `walletAddAddresses` has `--chain` flag for generating on external or change chain
  - GUI wallet shows "New Address" button for both external and change address sections

- **Node Shutdown API**
  - `POST /api/v1/shutdown` endpoint for graceful node shutdown (NET_CTRL API set)
  - CLI `halt` command to shut down a running node via RPC

- **FIBER_TOML Help Menus**
  - All help menus (top-level, daemon, cli, web, explorer) dynamically update ASCII art and descriptions based on `FIBER_TOML` env var
  - Default RPC port in CLI help reflects the fibercoin's configured `web_interface_port`

- **Newcoin Templates**
  - `newcoin templates` subcommand to export embedded templates for customization
  - `--template-dir` flag in `createcoin` now functional (was dead code)

- **Fibercoin Integration Test**
  - CI test exercising full fibercoin lifecycle: genesis wallet, fiber.toml, distribution, block publishing
  - Tests BIP44 chain selection via API
  - Tests `distributeGenesis` end-to-end

- **Custom GUI Override**
  - `skycoin web` now has `--gui-dir` flag to serve custom GUI instead of embedded

### Changed

- **Release Workflow**
  - Replaced goreleaser with direct `go install` builds for proper version embedding
  - All platforms build in parallel with matrix strategy
  - No repository checkout needed for builds (only specific files fetched when needed)
  - macOS `.pkg` installers built inline via `pkgbuild`
  - Updated to Go 1.26

- **API Client**
  - Removed `DisallowUnknownFields()` from JSON decoders for forward compatibility (older clients can talk to newer nodes)

- **Peer Connection Logging**
  - "Already connected to this peer" no longer logged as a warning (silently skipped)

### Fixed

- **fiber.toml Empty String Overrides**
  - Setting `peer_list_url = ""`, `explorer_url = ""`, `default_connections = []`, etc. in fiber.toml now correctly overrides hardcoded defaults (previously ignored empty values)

- **Windows Release Build**
  - Added msys2 mingw64 to PATH for `pkg-config` to find `libusb-1.0.pc`
  - Fixed MSI installer expecting separate `skyhw.exe` (now included in combined binary)

- **cmd/release CGO Split**
  - Hardware wallet import behind `cgo` build tag so `cmd/release` builds with `CGO_ENABLED=0`

- **Flaky Windows Test**
  - Increased `wait()` timeout in `TestStopListen` for slow CI runners

### Security

- Bumped `fast-xml-parser` to 5.5.7 in `/explorer`
- Bumped `flatted` to 3.4.2 in `/src/gui/static` and `/src/skycoin-web`
- Removed deprecated `protractor` from `/explorer` (eliminated 10 vulnerabilities)
- Ran `npm audit fix` across all npm directories
- Updated golangci-lint to v2.11.3 for Go 1.26 compatibility
- Updated GitHub Actions to Node.js 24 compatible versions

## 0.28.1

### Added

- **Explorer & Web Wallet**
  - `skycoin explorer` subcommand - blockchain explorer with embedded compiled UI
  - `skycoin web` subcommand - thin client web wallet using WebAssembly (skycoin-lite)
  - Embedded GUI sources for both wallet and explorer (Go embed directives)
  - Explorer runs standalone on port 8001, connects to skycoin node on port 6420
  - Web wallet provides lightweight browser-based access without full node

- **Hardware Wallet Integration**
  - Hardware wallet daemon and CLI integration in `cmd/hardware-wallet/` (binary: `skyhw`)
  - Hardware wallet binary (`skyhw`) included in Linux amd64 releases
  - Comprehensive hardware wallet setup documentation for Linux, macOS, and Windows
  - CI testing for hardware wallet utilities with libusb dependency
  - Restrict hardware-wallet to linux/amd64 only (build tag)

- **Release Infrastructure**
  - GitHub Actions workflow for automated releases on tag push
  - GoReleaser configurations for multi-platform builds
    - Linux: amd64, 386, arm64, arm, armhf, riscv64
    - macOS: amd64, arm64
    - Windows: amd64, 386, arm64
  - Changelog generator script (`ci_scripts/changelog.sh`) using GitHub CLI
  - Token permissions to CI workflow for enhanced security

- **CLI/Command Improvements**
  - Version display and build info flags (`--bv`, `--info`) to main command
  - Cobra-based CLI with standard help format
  - Embed template files in newcoin binary

- **Newcoin/Fibercoin Enhancements**
  - `FIBER_TOML` environment variable for runtime fibercoin configuration
  - Skycoin daemon can now run a fibercoin node by specifying `FIBER_TOML=/path/to/fibercoin/fiber.toml`
  - Optimized newcoin and fibercoin creation process
  - Dynamic ASCII art generation using calvin.AsciiFont
  - Dynamic help menu ASCII art and coin name based on FIBER_TOML
  - Complete automated fibercoin blockchain initialization
  - Allow external module lookups in newcoin make target

- **Documentation**
  - Add DEVELOPMENT.md and DOCKER.md documentation
  - Add dependency graph visualization to docs
  - Update CLI documentation with actual command outputs and coinhour conversions
  - Update documentation to reflect modern skycoin CLI structure and Go 1.23+ requirement

- **API Endpoints**
  - `/api/v1/wallet/xpub` API endpoint to get xpub key of a bip44 wallet
  - `/api/v1/transactions/num` to get total transactions number
  - `POST /api/v1/wallet/createTemp` API to create a temporary wallet
  - `POST /api/v1/wallet/scan` API to scan wallet addresses ahead (default 20)
  - `GET /api/v2/transactions` API to get transactions with pagination
  - `qr_uri_prefix` field to `/api/v1/health` endpoint
  - `src_txid` to verbose transaction inputs (affects multiple APIs)
  - `calculated_hours` to `/api/v1/uxout` and `/api/v1/address_uxouts`

- **CLI Commands**
  - `walletCreateTemp` command to create a temporary wallet
  - `walletScanAddresses` command to scan wallet addresses ahead
  - `private-keys` param to `walletCreate`, `walletCreateTemp`, and `walletNewAddresses` commands

- **Frontend/GUI**
  - Format number input fields with commas (e.g., 1,111,111 instead of 1111111)
  - Update Chinese translations to adjust for new GUI changes
  - Update GUI dist files (multiple frontend rebuilds)
  - Embed bip44 account manager instead of using it as member variable
  - Remove all unused unit test files from GUI folder
  - General improvements for the GUI (see #2589)
  - Bump Electron from 15.2.0 to 22.3.25
  - Bump axios from 0.21.1 to 1.6.0
  - Multiple security dependency updates:
    - json5 from 1.0.1 to 1.0.2
    - express from 4.17.1 to 4.18.2
    - qs from 6.5.2 to 6.5.3
    - decode-uri-component from 0.2.0 to 0.2.2
    - loader-utils from 1.4.0 to 1.4.2
    - socket.io-parser from 4.0.4 to 4.0.5
    - moment from 2.29.1 to 2.29.4
    - eventsource from 1.1.0 to 1.1.1
    - nanoid from 3.1.25 to 3.3.4
    - follow-redirects from 1.14.2 to 1.15.0
    - async from 2.6.3 to 2.6.4
    - minimist from 1.2.5 to 1.2.6
    - karma from 6.3.4 to 6.3.16
    - url-parse from 1.5.3 to 1.5.10
    - engine.io from 4.1.1 to 4.1.2
    - log4js from 6.3.0 to 6.4.0
    - nth-check from 2.0.0 to 2.0.1
    - handlebars from 4.0.11 to 4.5.3

- **Flags**
  - `-max-last-blocks-count` flag to limit `/api/v1/last_blocks` results (default 256, fixes OOM panic)
  - `-max-incoming-connection` flag to control maximum allowed incoming connections

- **Testing**
  - Go 1.14+ version support
  - Optimize GitHub Actions CI caching

### Changed

- **CLI/Command Structure**
  - Complete migration to Cobra-based CLI framework
  - Use Cobra standard help format for all commands
  - Remove hardcoded skycoin references from flag descriptions
  - Use lowercase for ASCII art and wallet name in help menu
  - Fix CLI help flag redefinition panic

- **Versioning & Build**
  - Implement buildinfo-based versioning for `cmd/skycoin-wallet/` and `cmd/hardware-wallet/`
  - Update GoReleaser configurations to match skywire release structure and naming conventions
  - Update GoReleaser ldflags to use buildinfo package for version injection
  - Remove documentation files from release archives

- **Binary Names**
  - Hardware wallet binary renamed from `skyhw-daemon` to `skyhw`

- **Configuration**
  - Fix newcoin config-file flag default to `config/fiber.toml`

- **Frontend/GUI**
  - Embed GUI sources into binary using Go embed directives
  - Rebuild skycoin wallet GUI with fixes
  - Fix embedded GUI implementation
  - Revise embedded GUI structure
  - Make GUI work with Node.js 12 and latest hardware wallet daemon
  - Fix web GUI operation in Docker container
  - GUI get the uri prefix from the API
  - GUI update electron and electron builder
  - GUI General improvements for the front-end, see [#2589](https://github.com/skycoin/skycoin/pull/2589)
  - GUI exchange page has been disabled (Swaplab integration not working)
  - Fix Node.js 20 / OpenSSL 3.0 compatibility for UI tests
  - Regenerate package-lock.json after dependency updates
  - Fix npm dependency conflict: upgrade jasmine-core to 3.10.0
  - Update Spanish and Chinese translations
  - Make GUI work with latest version of hardware wallet daemon

- **API Changes**
  - `POST /api/v1/wallet/encrypt` encrypts wallets without 'cryptoType' field using default crypto type
  - Include change addresses for bip44 wallets in `/api/v1/wallet` endpoint
  - `private-keys` param added to `/api/v1/wallet/create`, `/api/v1/wallet/createTemp`, and `/api/v1/wallet/newAddress`

- **CLI Command Changes**
  - `listWallets` removed the `[directory]` argument
  - `encryptWallet`/`decryptWallet` show wallet details after operation
  - `encryptWallet`/`decryptWallet` only return non-sensitive data (no seeds, secrets, private keys)
  - `walletBalance`, `createRawTransactionV2`, `showSeed` use wallet filename instead of full path
  - `createRawTransactionV2` accepts wallet filename instead of full path
  - `walletKeyExport` -p flag replaced with --path, -p now shorthand for --password
  - `walletCreate` changes:
    - Removed `-wallet-file` flag (filename auto-generated)
    - Result consistent with `/api/v1/wallet/create` API response
    - Encrypt wallet by default with password prompt
    - Removed `coin/c` and `crypto-type/x` flags
    - Added `scan` flag to scan ahead addresses with transaction history

- **Code Structure**
  - Move package `src/wallet/crypto` to `src/cipher/crypto`
  - Run `make format` - fix import ordering and formatting
  - Apply formatting from newcoin template generation

- **CI/Build**  
  - Consolidate CI workflows into single 3-job workflow (Linux, macOS, Windows)
  - Remove all Travis CI references
  - Use golangci-lint-action for linting
  - Start Xvfb before UI tests
  - Disable golangci-lint on Windows CI
  - Skip UI e2e tests in CI (Protractor deprecated)
  - Skip test-386 on macOS (Darwin)

### Fixed

- **Explorer & GUI Fixes**
  - Fix wallet balance not showing in GUI - variable shadowing bug
  - Fix explorer opening issue in Electron
  - Fix explorer --node-addr flag being ignored
  - Fix missing unconfirmed transactions from `/explorer/address`
  - Fix CalculatedHours for `/explorer/address`
  - Fix TestDisableGUIAPI 404 message expectation

- **Emergency Wipe**: #2579 Add emergency wipe option for the Skywallet
- **Temporary Wallet Load**: #1109 Temporary wallet load feature
- Fix CLI error message format by removing SilenceErrors
- Fix Windows test failure in TestChooseSpendsMaximizeUxOuts
- Fix TestPoolBroadcastMessage flaky test on 386 architecture
- Fix test failures in droplet and gnet packages
- Fix unit test failures in api and gnet packages
- Fix CORS test failures
- Fix flaky TestPexAddPeers test
- Fix skycoin_test.go for cobra-based flag parsing
- Fix integration test flag parsing
- Fix transaction create test: genesis UTXOs must have null source txn
- Update integration test scripts to use GNU-style flags (--flag)
- Fix 32-bit test failure: ensure slice has minimum length
- Fix integration tests: set ldflags to correct package
- Fix CLI integration test binary compilation
- Fix CLI test: remove flag parsing that conflicts with Cobra
- Filter test flags from CLI test binary before Cobra parses args
- Strip GOCOVERDIR warning from CLI integration test output
- Fix GOCOVERDIR warning regex to preserve error message newlines
- Fix API integration test 404 message expectation
- Fix TestDisableGUIAPI 404 message expectation
- Fix newcoin test file generation
- Apply formatting to root.go after newcoin generation
- Fix coin.template formatting to match goimports output
- Fix Windows CI test failures
- Fix golangci-lint errors in pool_test.go
- Fix formatting and go vet warnings
- Fix all remaining linter issues
- Fix linter issues: add exported var comments and improve file permissions
- Add nolint comments for remaining gosec warnings

### Removed

- Remove endpoint `/api/v2/metrics` (prometheus dependency removed, no longer supported)
- Remove duplicate skycoin_test.go from commands directory
- Remove unused imports in command.template

## [0.27.0] - 2019-11-26

### Added

- Add `createRawTransactionV2` CLI command, which calls the API of `/wallet/transaction` to create the transaction and can create then unsigned transaction. Once the API's performance issue has been fixed, we will replace the `createRawTransaction` with it.
- Add `signTransaction` CLI command to sign transaction.
- Do windows electron builds by travis and abandon the appveyor
- Migrate `skycoin.net` to `skycoin.com`
- Migrate project path to `SkycoinProject/skycoin`
- Use transaction history when scanning wallet addresses, instead of the current address balance
- Document the daemon's CLI options
- Add the ability to save transaction notes
- Add CLI `encodeJsonTransaction` command to retrieve raw transaction given its JSON representation
- Add `package bip44`, implementing the bip44 spec https://github.com/bitcoin/bips/blob/master/bip-0044.mediawiki
- Codesign daemon and standalone binaries
- Add a guided method for entering the seeds in the GUI
- Add new wallet type `collection` for wallets that are an arbitrary collection of private keys, rather than generated from a seed
- Add new wallet type `bip44` for hierarchical deterministic (HD) wallets obeying the bip44 protocol.
  The Skycoin bip44 `coin` number is `8000`.
  `bip44` wallets avoid address reuse, generating a new change address for each transaction.
  Affects APIs are `POST /api/v1/wallet`, `GET /api/v1/wallets`, `GET /api/v1/wallet`, `POST /api/v1/wallet/seed` and `POST /api/v1/wallet/recover`.
  Refer to the [API documentation](./src/api/README.md) for API changes.
  `bip44` wallets support bip39 "seed passphrases".
  More details are explained in https://github.com/skycoin/skycoin/wiki/Wallet-File-Formats-and-Types
- `cli walletCreate` support for `bip44` wallets added
- Add `bip44_coin` field to `GET /api/v1/health` `fiber` params
- Add the "bulk send" option to the GUI advanced form
- Add `cli walletKeyExport` command to export `xpub`, `xprv`, `pub` and `prv` key from a `bip44` wallet
- Add `xpub` type wallet, which can generate addresses without exposing private keys
- Add `block_publisher` flag to `/api/v1/health`
- Add `no_broadcast` option to `POST /api/v1/injectTransaction` to disable broadcast of the transaction. The transaction will only be added to the local pool.
- Add `cli distributeGenesis` command to split the genesis block into distribution addresses when setting up a new fiber coin

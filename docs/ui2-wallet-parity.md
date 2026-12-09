# ui2 wallet parity

The node and `skycoin web` serve the server rendered wallet (`src/ui2`, templ
and htmx) at the root. It replaced the Angular wallet (`src/skycoin-web`),
which is removed: `/angular/...` redirects to the root with a 301,
and `static/ui2.js` opens the ui2 page of the Angular route in the fragment,
so `/angular/#/settings/backup` lands on `backup`. The `/ui2/` paths the
server rendered wallet was first served at redirect to the root too. This
table records how ui2 compares with the Angular wallet it replaced.

ui2 runs in two modes. With the WALLET API set (`-enable-gui`) the node
keeps the wallets ("node" below). Without it (`-web-wallet`) the wallets are
kept in the browser in the Angular wallet's own format, and `static/bw.js`
signs with the wasm cipher ("browser" below).

present: does what the Angular page does. partial: the core is there, the
notes say what is not. missing: not started. n/a: does not apply in that mode.

## Wallets

| feature | Angular | node | browser | notes |
|---|---|---|---|---|
| wallet list, total balance | wallets | present | present | |
| create, 12 or 24 word seed, deterministic or bip44 | create-wallet | present | present | |
| load from seed, address scan | create-wallet | present | present | |
| non standard seed | create-wallet | present | present | |
| bip39 seed passphrase on create and load | create-wallet | present | present | |
| post-quantum (ML-DSA-44) wallet type | create-wallet | present | present | browser: addresses checked against the node, a post-quantum spend is not tested |
| load temporarily | create-wallet | present | partial | browser: kept encrypted in the tab's sessionStorage until it closes, where Angular keeps it unencrypted in memory until a reload |
| address list, balances, hide empty, filter | wallet-detail | present | present | |
| copy address | wallet-detail | present | present | |
| QR code of an address, with a requested amount | qr-code | present | present | drawn with qrcode.min.js, in ui2's static files |
| exposed address marks, move coins | wallet-detail | present | present | |
| exposed addresses banner with a count | wallet-detail | present | present | |
| address history and outputs links | wallet-detail | present | present | |
| new address | wallet-options | present | present | |
| scan for addresses | wallet-options | present | present | |
| add bip44 account, addresses per account | wallet-detail | present | present | browser: the next account is derived in the wasm cipher with the seed, and its used addresses are found 20 past the last one. A scan covers every account, and balance, send and sweep read them all. Derivation checked against the node wallet for accounts 0 to 2 |
| rename | change-name | present | present | |
| encrypt, decrypt | wallet-options | present | partial | by design ui2 never stores a browser wallet decrypted: it sets or changes the password but does not remove it |
| delete | wallet-options | n/a | present | Angular only drops a node wallet from its list |
| account and chain xpubs | wallet-detail | present | present | |
| reset password with the seed | reset-password | present | present | |

## Sending

| feature | Angular | node | browser | notes |
|---|---|---|---|---|
| one destination, review, sign, broadcast | send-form | present | present | |
| wallet password at send | password-dialog | present | present | |
| change address | send-form-advanced | present | present | |
| warnings for spent, reused and own destinations | send-verify | present | present | a ui2 addition |
| several destinations | send-form-advanced | present | present | |
| pick source addresses or outputs | send-form-advanced | present | present | |
| hours allocation (auto share factor, manual) | send-form-advanced | present | present | |
| fee presets slow, normal, fast | send-form | present | n/a | BTC and ETH sends only, see multi-coin |
| send all available coins | send-form | present | present | |
| personal note | send-form | present | present | |
| fill from a `skycoin:` link | enter-link | present | present | |
| scan a QR code | qr-scan-dialog | present | present | camera or image, decoded with vendored jsQR 1.4.0; the camera path is untested here, the image path is |
| USD value | send-form, history | present | present | the browser reads the coin's `price_ticker_id` from coinpaprika or coingecko, as the Angular wallet did, every 10 minutes and after 30 seconds on a failure. It is labelled approximate with its source, and nothing is shown without a price under 20 minutes old. The node makes no third party request for its visitors |
| bulk send from CSV | bulk-send | present | present | lines pasted into the form |
| unsigned transaction | offline-tx | present | present | |
| sign a transaction | offline-tx | present | present | |
| broadcast a raw transaction | offline-tx | present | present | the transactions page needs no wallet to broadcast |
| joint transactions, create and co-sign | joint-transaction | present | present | |

## History

| feature | Angular | node | browser | notes |
|---|---|---|---|---|
| history of one wallet | history | present | present | on the wallet page |
| history of every wallet | history | present | present | |
| filter by wallet or address | history | present | present | ui2 also searches by transaction ID |
| transaction detail | transaction-detail | present | present | inputs, outputs, hours sent and burned |
| notes on transactions | history | present | present | shared with the Angular wallet through localStorage |
| cached copy when the node does not answer | history | present | present | the last good unsearched first page, kept in this browser |

## Settings and status

| feature | Angular | node | browser | notes |
|---|---|---|---|---|
| sync progress, height, last block | header, blockchain | present | present | ui2 status page |
| coin supply | blockchain | present | present | on the status page |
| peers | network | present | present | on the status page |
| pending transactions, mine or all | pending-transactions | present | present | |
| remove a pending transaction from the pool | pending-transactions | present | present | |
| unspent outputs | outputs | present | present | |
| backup, show seed | backup | present | present | node: needs INSECURE_WALLET_SEED; browser: on the wallet page, decrypted in bw.js |
| save addresses | backup | present | present | browser: the backup page downloads a text file per wallet with the addresses of every account, one per line |
| wallet directory | backup | present | n/a | browser: the wallets are kept in the browser, not in a folder on disk |
| node URL per coin | nodes | present | partial | skycoin web: the Nodes page points each fiber coin at another node and sets the Bitcoin Electrum servers, read by skycoin web through its proxy and kept in `node-urls.json` with `--wallet-dir`, until a restart without it. A node serving its own pages reads only itself, since fetching a node each visitor names would let any visitor of a public node make it request any address. Angular instead had the browser call the chosen node, which needed CORS and CSRF off on that node. To read another node from a browser wallet, run skycoin web with that `--node-url` |
| Ethereum RPC servers and indexer | nodes | present | n/a | skycoin web |
| app password set, change, remove | app-password | n/a | present | the wallets inside stay encrypted with their own passwords |
| lock screen, erase | app-lock | n/a | present | |
| custom coins: fiber coins and ERC-20 tokens | coins | present | n/a | skycoin web with --wallet-dir |
| Skywallet | hardware-wallet | present | present | `/hw` and `static/hw.js` reach the Skywallet daemon on the browser's machine: seed generate, backup, check and restore, PIN, passphrase, label, wipe, add the wallet, device addresses and signing. Its wallet is kept in this browser in the Angular format. Firmware updates stay with the Skywallet tools, as in Angular |
| onboarding wizard on first run | onboarding | present | present | the wallet list opens on a create or load choice while there are none; the password is set in the create form, not a second step |
| node errors: unreachable, CSRF, no peers, syncing, pending | header | present | present | a strip under the top bar |
| language | select-language | present | present | |
| page outside a secure context warning | wallets | n/a | present | |

## Multi-coin

Multi-coin is skycoin web's: the coins it lists at `/api/v1/coins`, with Bitcoin
and Ethereum wallets kept by its wallet service (`--wallet-dir`). In ui2 the
"node" column is those server wallets; Angular keeps no Bitcoin or Ethereum
wallet in the browser either. The Bitcoin and Ethereum pages were checked only
with the repo's Go fakes (`cmd/skycoin-web/commands/ui2_coins_test.go`): a fake
`btc.Backend` and an httptest JSON-RPC node and indexer. A live check needs an
Electrum server or Bitcoin Core (testnet or regtest) and an Ethereum JSON-RPC
node with an Etherscan-style indexer, such as a local devnet.

| feature | Angular | node | browser | notes |
|---|---|---|---|---|
| coin picker | select-coin | present | n/a | |
| BTC wallets: create, load, legacy or segwit, balance, history, send with a fee preset | electrum backend | present | n/a | checked against a fake backend only |
| ETH and ERC-20 wallets: create, load, balance, history, send with a fee preset | eth backend | present | n/a | checked against a fake RPC node and indexer only |

## Out of scope

The buy page used swaplab.cc, whose API no longer answers. It was removed from
the Angular wallet too, and neither wallet has it.

## Status

Done. Of the 67 features above, none is missing. Three are partial in
browser mode, each by design and explained in its row: load temporarily,
removing a browser wallet's password, and the node URL. With that, the
Angular wallet's source, bundle, npm tooling and CI steps are removed. Its
WebdriverIO specs became Go tests in `src/ui2/integration`, run by
`ci-scripts/web-wallet-joint-e2e.sh` and `ci-scripts/web-wallet-send-e2e.sh`.

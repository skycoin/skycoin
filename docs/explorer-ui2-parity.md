# Removing the Angular explorer

`skycoin explorer` serves two explorer UIs. The server rendered one
(`src/explorerui`, templ and htmx) is the default at `/` and `/app/...`. The
Angular explorer in `explorer/` is served at `/angular/` from its committed
build `explorer/dist`, embedded by `explorer/explorer.go`. Old `/ui2/...`
URLs redirect to the root and `/classic/...` to `/angular/...`. Both UIs use
the same `/app/...` paths, so links into the explorer work in either.

This file is the checklist for removing the Angular explorer. Tick a line in
the pull request that does it. The parity table says what ui2 still lacks, and
the stages say what has to change outside `explorer/`.

The wallet has its own checklist in [ui2-wallet-parity.md](ui2-wallet-parity.md).
Its Angular source, `src/skycoin-web`, is a separate removal and is summarized
at the end.

Last audited against `develop` on 2026-12-09.

## Where explorer.skycoin.com comes from

explorer.skycoin.com and explorer.skycoin.net are served by `skywire skycoin explorer`
running as a systemd service on a deployment host behind Caddy. The command is
this repository's `cmd/explorer/commands`
vendored into skywire (`cmd/skycoin/commands/root.go` there). A change here
reaches the site after skywire bumps its skycoin dependency and the host
updates its skywire binary. There is no Dockerfile or CI deploy for the
explorer. The skycoin.com site only links to it.

The live site already serves ui2 at `/` and the Angular explorer at
`/angular/`. Other root paths (`/assets/...`) fall through to the Angular
build. Until skywire takes this change, `/search.xml` and `/favicon.ico` on
the live site also come from the Angular build.

## Stages

### Stage 1. ui2 owns its assets

- [x] Translations in `src/explorerui/i18n/{en,es,zh}.json`, embedded with
  explorerui. `TestTranslationsHaveEnglishKeys` checks them.
- [x] Fonts, logos, language flags, social icons and `qrcode.min.js` in
  `src/explorerui/static`, served at `static/`.
- [x] `search.xml`, embedded with explorerui (`src/explorerui/search.xml`)
  and served at the root by its handler, at the same URL as before.
- [x] `/favicon.ico` at the root, served by explorerui from
  `static/favicon.ico`.
- [x] A test that serves `cmd/explorer` with no Angular build and fails when a
  ui2 page loads a file that is not embedded with ui2.
  `TestUIRoutesWithoutAngular` fetches every icon, stylesheet, script, image,
  font and the link preview image the pages load. Other root paths, such as
  `/assets/...`, still fall through to the Angular build until stage 4.

### Stage 2. Close the parity gaps that block removal

- [x] Port the browser e2e suite to ui2. `src/explorerui/integration` makes
  the checks of `explorer/test/specs` as Go tests over the ui2 HTML, against
  the pinned blockchain-180 database. `ci-scripts/explorer-e2e.sh` runs them
  (`make test-explorer-e2e`, CI step "Explorer e2e"). The old specs still run
  against `/angular` with `explorer-e2e.sh angular`
  (`make test-explorer-e2e-angular`, CI step "Explorer e2e, Angular") until
  stage 5.

No user facing feature that explorer.skycoin.com relies on is missing. See
Blocking gaps below.

### Stage 3. Point every caller at ui2

- [x] `ci-scripts/web-wallet-joint-e2e.sh` and `web-wallet-send-e2e.sh` run
  WebdriverIO from their own package, `ci-scripts/wallet-e2e`, which holds the
  specs, the wdio configs and a lockfile with only the wdio packages
  (`make install-deps-wallet-e2e`, CI step "Install web wallet e2e
  dependencies"). They still drive the Angular wallet at `$WEB/angular/`.
- [x] skywire: nothing links to `/angular/` on the explorer. Its links
  (`pkg/wallet/coins`, rewards bot and server, `pkg/visor/ui2/rewards.templ`,
  the Android `WalletModels.kt`) use `/app/...` paths, which ui2 serves.
- [x] Node config `ExplorerURL` (`src/skycoin/config.go`, `readable.Fiber`)
  is a base URL only. No change.

### Stage 4. Remove the fallbacks to Angular

- [ ] `explorerui.Options.Classic`, `Page.Classic`, the footer link and the
  `ui2.classic` keys in `src/explorerui/i18n`.
- [ ] `cmd/explorer/commands/angular.go` (`angularHandler`, `angularPrefix`,
  the injected "New explorer" button) and the `/` fallback to Angular files
  in `root.go`. Keep `/angular/...` and `/classic/...` as 301 redirects to the
  same path at the root, as `/ui2/` is, for bookmarks.
- [ ] The `--files-folder` flag (`uiFilesFolder`), which only serves an
  Angular build. Keep it as a no-op for one release so unit files do not fail.
- [ ] Keep the explorer JSON API (`/api/...`, `apiEndpoints`), `api.html`,
  `/api/docs` and the `/block/`, `/transaction/`, `/address/` redirects. They
  are not Angular and outside users call them.

### Stage 5. Delete the Angular source, build and tooling

- [ ] `explorer/` with `explorer/dist`, `explorer/explorer.go` and the package
  `github.com/skycoin/skycoin/explorer`.
- [ ] Makefile `EXPLORER_DIR`, and `explorer` out of `ANGULAR_UI_DIRS` and
  `UI_DIST_DIRS` (`install-deps-ui`, `lint-ui`, `test-ui`, `build-ui`,
  `check-ui`, `check-onpush`), `test-explorer-e2e-angular`, and the
  `dist/test-out` cleanup comment.
- [ ] `explorer/test`, the `angular` suite of `ci-scripts/explorer-e2e.sh`,
  the "Explorer e2e, Angular" step and the `explorer/package-lock.json` cache
  path in `.github/workflows/ci.yml`. Keep the ui2 suite and its step.
- [ ] `.github/dependabot.yml` `/explorer` npm entry and its comments.
- [ ] `eslint.base.config.js` comment naming `/explorer`.
- [ ] Docs: `explorer/README.md` is copied to `docs/clients/explorer.md` by
  `scripts/docs-prepare.py` (nav in `mkdocs.yml`, path filter in
  `.github/workflows/docs.yml`). Replace it with a page about
  `skycoin explorer` and ui2. `docs/code-descriptors.md` `ui.explorer` c0,
  the README explorer lines, and this file.
- [ ] skywire: bump skycoin. The binary loses the embedded `explorer/dist`.
  Then update the `skycoin` host so explorer.skycoin.com runs it.
- [ ] Outside this repo: the skycoin/AUR `skycoin-explorer` package still
  builds the old skycoin/skycoin-explorer repo (last push 2024, npm and
  angular-cli). Retire it or point it at `skycoin explorer`. The
  skycoin/skycoin-explorer repo can be archived.

## Parity

Status is **yes** (present), **partial** (says what is missing), **no**
(missing) or **n/a** (internal to Angular, or replaced by server rendering).
ui2 routes are below the mount point, `/` on explorer.skycoin.com. API names
are the explorer API paths (`/api/<name>`) the Angular `ApiService` calls, or
the node's `/api/v1` and `v2` paths when a node URL is set.

| Angular route or part | Feature | Angular API calls | ui2 file, route | Status | Notes |
|---|---|---|---|---|---|
| `''` | redirect to the first blocks page | | `handler.go`, `/`, `/app/`, `/app/blocks` | yes | |
| `app/blocks/:page`, BlocksComponent | block list with height, time, transactions, hash, paging | `blocks`, `blockchain/metadata` | `pages.templ` BlocksPage, `data.go` LoadBlocks, `/app/blocks/{page}` | yes | ui2 also refreshes the list every 20 s while visible |
| `app/blocks/:page` | stats: current and total supply, current and total coin hours, height | `coinSupply`, `blockchain/metadata` | `pages.templ` BlocksPage | yes | |
| `app/blocks/:page` | links to unconfirmed transactions, rich list, Explorer API | | `pages.templ` | yes | `api.html` is served by `cmd/explorer`, not Angular |
| `app/block/:id`, BlockDetailsComponent | height, hash, parent hash, time, size, total amount, transactions, previous and next | `block?seq` | `pages.templ` BlockPage, `data.go` LoadBlock, `/app/block/{id}` | yes | |
| `app/address/:address` | redirect to page 1 | | `handler.go`, `/app/address/{address}` | yes | |
| `app/address/:address/:page`, AddressDetailComponent | balance, coin hours, total received and sent, transaction count, has sent, QR code with `skycoin:` prefix, tools | `currentBalance`, `balance`, `paginatedTransactions` or `transactions`, `address_uxouts` | `address.templ` AddressPage, `address.go` LoadAddress, `/app/address/{address}/{page}` | yes | QR prefix from the node's fiber config |
| `app/address/:address/:page` | transactions with initial and final balance, paging, many-transaction mode | same | same | yes | `TestAddressManyTxns` |
| `app/transaction/:txid`, TransactionDetailComponent | status, block link, size, fee, inputs and outputs | `transaction` | `pages.templ` TxPageView, `data.go` LoadTx, `/app/transaction/{txid}` | yes | |
| `app/unconfirmedtransactions`, UnconfirmedTransactionsComponent | count, size, newest and oldest, transactions | `pendingTxs` | `address.templ` UnconfirmedPage, `/app/unconfirmedtransactions` | yes | ui2 also refreshes every 20 s |
| `app/richlist[/:page]`, RichlistComponent | rich list with paging | `richlist` | `address.templ` RichlistPage, `/app/richlist`, `/app/richlist/{page}` | yes | |
| `app/unspent/:address`, UnspentOutputsComponent | outputs, totals, origin transaction, current hours and hours when created, first 100 then load all | `currentBalance` | `address.templ` UnspentPage, `/app/unspent/{address}` | yes | the rest behind a `<details>` |
| `app/search[/:term]`, SearchComponent, SearchService | address by length, 64 hex as block hash then transaction, number as block | `block?hash` | `data.go` Search, `/app/search?q=`, `/app/search/{term}` | yes | same rules, ui2 redirects with 302 |
| `node/:url`, NodeUrlComponent | point the browser at another node, kept in localStorage | node `/api/v1`, `/api/v2` | none | no | ui2 reads the node `skycoin explorer` proxies to. Run your own explorer instead. Nice to have |
| header, search bar | search box | | `layout.templ`, a GET form to `app/search` | yes | works without JavaScript |
| header, search bar | sync alert | `blockchain/progress` | `layout.templ`, `handler.go` render | yes | |
| header, `menu.ts` | skycoin.com menu | | `layout.templ` siteMenu, menu | yes | |
| header, LanguageSelectionComponent | en, es, zh | | `layout.templ`, `?lang=`, cookie `explorer-lang` | yes | Angular keeps it in localStorage, so a choice made there does not carry over |
| footer | Skycoin footer and social links | | `layout.templ` | yes | |
| GenericHeader, GenericFooter, `app.config.ts` | coin neutral header and footer for fiber coins | | none | no | ui2 always shows the Skycoin header and footer. Coin and hours names already come from the node. Nice to have for fiber coins |
| ExplorerService | coin, ticker and hours names from the node's fiber config | `health` | `node.go` nodeInfo | yes | |
| `namedAddresses` | named addresses such as the Binance hot wallet | | `format.go` AddrName | yes | |
| CopyButtonComponent | copy hashes and addresses | | `layout.templ` Copy | yes | |
| DateFormatterComponent | readable dates | | `format.go` When | yes | UTC from the server, the reader's zone in the browser |
| TransactionInfoComponent | first 10 inputs and outputs, load all | | `pages.templ` TxBox | yes | the rest behind a `<details>` |
| LoadingComponent | loading and error messages | | `layout.templ` Message | yes | |
| `search.xml` | OpenSearch, add the explorer as a search engine | | `search.xml`, `handler.go`, `/search.xml` | yes | |
| `favicon.ico` | icon at `/favicon.ico` | | `static/favicon.ico`, `handler.go`, `/favicon.ico` | yes | |
| `app.reuse-strategy.ts`, `dataValidityTime` | keep pages on back and forward, refresh after 60 s | | | n/a | server rendered pages and htmx refresh |
| Angular "New explorer" button, ui2 footer "Classic view" | switch between the UIs | | `cmd/explorer/commands/angular.go`, `layout.templ` | n/a | goes in stage 4 |
| `explorer/test/specs` | browser e2e over every page | | `src/explorerui/integration`, `ci-scripts/explorer-e2e.sh` | yes | Go tests over the HTML make every check the specs make. Not covered: htmx refresh, copy button, QR drawing, local time zone, which need a browser |

## Blocking gaps

These are the things explorer.skycoin.com users would lose, or that the
removal itself needs.

1. Done in stage 2. The explorer e2e checks run against ui2 as Go tests, so
   deleting Angular no longer deletes the explorer's e2e coverage.
2. Done in stage 3. The web wallet e2e scripts have their own WebdriverIO
   install in `ci-scripts/wallet-e2e`.
3. explorer.skycoin.com only changes after a skywire skycoin bump and a binary
   update on the `skycoin` host.

## Nice to have

1. `node/:url`, pointing the browser at another node. ui2 shows the node the
   explorer proxies to.
2. The generic header and footer for fiber coins.
3. Carrying the language picked in Angular (localStorage) over to the ui2
   cookie. Only matters while both exist.

## What reads explorer/ and src/skycoin-web

`explorer/`

- `explorer/explorer.go` embeds `dist/*` as package
  `github.com/skycoin/skycoin/explorer`. `cmd/explorer/commands/angular.go`
  imports it.
- `cmd/explorer/commands` is linked into `cmd/explorer`,
  `cmd/skycoin-wallet/commands`, `cmd/release/commands`, and skywire's
  `cmd/skycoin/commands/root.go` (`skywire skycoin explorer`, the binary that
  runs explorer.skycoin.com). Every one of them carries `explorer/dist`.
- `src/explorerui` `Options.Classic` and the footer link.
- Makefile `EXPLORER_DIR`, `ANGULAR_UI_DIRS`, `UI_DIST_DIRS`,
  `test-explorer-e2e-angular`.
- `ci-scripts/explorer-e2e.sh angular`.
- `.github/workflows/ci.yml` (node cache, the UI steps, Explorer e2e, Angular),
  `.github/workflows/docs.yml`, `.github/dependabot.yml`,
  `eslint.base.config.js`.
- `scripts/docs-prepare.py` and `mkdocs.yml` (`docs/clients/explorer.md`),
  `docs/code-descriptors.md`.
- Outside: skycoin/AUR `skycoin-explorer` builds the old standalone repo, not
  this directory.

`src/skycoin-web`

- `src/skycoin-web/src/gui` embeds `all:dist` as `gui.DistFS` and serves it
  with `gui.Handler`. Callers: `src/skycoin` createGUI (the node's
  `-enable-gui` and `-web-wallet`), `cmd/skycoin-web/commands` (`root.go`
  initGUIFS, `ui2.go`, `wasm.go`) and `cmd/skycoin-web/wasmassets`.
- Makefile `SKYCOIN_WEB_DIR`, `ANGULAR_UI_DIRS`, `UI_DIST_DIRS`,
  `check-lang-es` and `check-lang-zh` (read `src/skycoin-web/src/assets/i18n`).
- `ci-scripts/web-wallet-joint-e2e.sh` and `web-wallet-send-e2e.sh` drive the
  Angular wallet at `$WEB/angular/`, with the specs in `ci-scripts/wallet-e2e`.
- `.github/workflows/ci.yml`, `docs.yml`, `dependabot.yml`,
  `eslint.base.config.js`, `docs/gui-unification.md`.
- skywire vendors `cmd/skycoin-web/commands` for the skycoin-web app
  (`cmd/apps/skycoin-web`, `skywire_skycoinweb.go`, `cmd/skycoin/commands`),
  so `gui.DistFS` ships in the skywire binary. The hypervisor forwards
  `/wallet/web/...` to that app (`pkg/visor/hypervisor_handlers_wallet.go`),
  which serves ui2 at its root. `wallet/web/angular` is redirected to
  skywire's own `wallet/pages/`, so the Angular wallet is carried but not
  reachable there. A skycoin bump is skywire's wallet update.

## The wallet side

[ui2-wallet-parity.md](ui2-wallet-parity.md) still marks these:

- USD value on send and history: missing in both modes, price source on hold.
- Add a bip44 account, addresses per account: missing for browser wallets.
- Wallet directory, save addresses: missing for browser wallets.
- Node URL per coin: missing for browser wallets, which read the nodes of the
  host that serves them.
- Load temporarily: partial for browser wallets, kept encrypted in
  sessionStorage instead of unencrypted in memory.
- Encrypt and decrypt: partial for browser wallets by design, ui2 never stores
  one decrypted.

Removing `src/skycoin-web` waits on those, on moving the two web wallet e2e
specs to ui2, and on `docs/gui-unification.md` step 5.

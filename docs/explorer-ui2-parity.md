# Removing the Angular explorer

Done. `skycoin explorer` serves only the server rendered explorer
(`src/explorerui`, templ and htmx) at `/` and `/app/...`, and the Angular
explorer in `explorer/` is deleted. See [clients/explorer.md](clients/explorer.md).

## Stages

All merged on 2026-12-09.

- [x] Stage 1, #3368. ui2 owns its assets: translations, fonts, icons,
  `qrcode.min.js`, `search.xml` and `/favicon.ico`.
- [x] Stage 2, #3369. The browser e2e specs became Go tests over the ui2 HTML
  in `src/explorerui/integration` (`make test-explorer-e2e`).
- [x] Stage 3, #3370. The web wallet e2e scripts got their own WebdriverIO
  install in `ci-scripts/wallet-e2e`.
- [x] Stage 4, #3374. `skycoin explorer` stopped serving Angular. The
  `--files-folder` flag did nothing until it came back as the branding
  folder of [clients/explorer.md](clients/explorer.md#branding-for-a-fiber-coin).
- [x] Stage 5. `explorer/` with its source, `dist`, e2e specs and npm
  tooling, and every Makefile, CI, Dependabot and docs reference to it.

## Redirects

Both UIs used the same `/app/...` paths, so links into the explorer keep
working.

| Old path | Goes to |
|---|---|
| `/ui2/...` | 301 to the same path at the root |
| `/angular/app/<route>/...`, `/classic/app/<route>/...` | 301 to `/app/<route>/...` |
| `/angular/...` or `/classic/...` with an unknown route | 301 to `/` |

The routes are `blocks`, `block`, `address`, `transaction`,
`unconfirmedtransactions`, `richlist`, `unspent` and `search`
(`cmd/explorer/commands/angular_redirect.go`, `TestAngularRedirects`). A path
segment outside `[A-Za-z0-9_-]` ends the route, and extra segments are dropped.

The explorer JSON API (`/api/...`), `api.html`, `/api/docs` and the `/block/`,
`/transaction/` and `/address/` redirects are unchanged.

## Left outside this repository

- explorer.skycoin.com runs `skywire skycoin explorer`, which vendors
  `cmd/explorer/commands`. It changes after skywire bumps skycoin and the
  host updates its skywire binary.
- The skycoin/AUR `skycoin-explorer` package still builds the old
  skycoin/skycoin-explorer repo. Retire it or point it at `skycoin explorer`,
  and archive that repo.

The one feature ui2 never took from Angular is pointing the browser at
another node (`node/:url`), which explorer.skycoin.com does not need. Fiber
coins rebrand the header and footer with `--files-folder`.

The Angular wallet in `src/skycoin-web` was removed separately. Its checklist is
[ui2-wallet-parity.md](ui2-wallet-parity.md).

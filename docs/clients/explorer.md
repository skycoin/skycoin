# Explorer

The Skycoin block explorer shows blocks, transactions, addresses, unspent
outputs, the rich list and the unconfirmed transactions of a Skycoin node. It
runs at [explorer.skycoin.com](https://explorer.skycoin.com).

## Running it

`skycoin explorer` serves the explorer and proxies to a running node.

```sh
skycoin explorer --node-addr http://127.0.0.1:6420
```

| Flag | Environment | Meaning |
|---|---|---|
| `--server-host`, `-s` | `EXPLORER_HOST` | the `addr:port` the explorer listens on |
| `--node-addr`, `-n` | `SKYCOIN_ADDR` | the node's API address, with scheme |
| `--api-only`, `-a` | | serve only the explorer API, no pages |
| `--files-folder`, `-f` | | a folder of files that rebrand the pages, see below |
| `--verify`, `-v` | | run the startup checks and quit |

`skycoin explorer --help` lists every flag and its default.

## Pages

The pages are rendered on the server from `src/explorerui` (templ and htmx)
and work without JavaScript. They are served at `/` and under `/app/...`, for
example `/app/blocks/1`, `/app/block/<height>`,
`/app/transaction/<txid>`, `/app/address/<address>`, `/app/unspent/<address>`,
`/app/richlist` and `/app/unconfirmedtransactions`. The search box and
`/app/search/<term>` take an address, a block hash, a transaction id or a block
height. English, Spanish and Chinese are available with `?lang=`.

Links into the old Angular explorer keep working. `/angular/...` and
`/classic/...` redirect to the page of the same route.

## Branding for a fiber coin

`--files-folder <dir>` rebrands the pages without a rebuild. A file in the
folder takes the place of the embedded file at the same path, and every file
the folder lacks comes from the binary.

| Path in the folder | Replaces |
|---|---|
| `static/<name>` | a file in `src/explorerui/static`, such as `img/logo.svg` (header logo), `img/logoBlueWhite.svg` (footer logo), `favicon.ico`, `explorer.css`, `explorer.js`, fonts and icons |
| `search.xml` | the OpenSearch description |
| `i18n/<lang>.json` | translations for `en`, `es` or `zh`. The keys given replace the embedded ones and the rest are kept |
| `brand.json` | the name, links, menu and footer below |

`brand.json` holds any of these fields. A field left out keeps the Skycoin
value, and an empty string hides that link or line.

| Field | Used for |
|---|---|
| `name` | the logo's alt text |
| `home` | where the header logo links to |
| `menu` | the header and footer menu, a list of `{"name", "href", "items"}` |
| `github`, `telegram` | the social links |
| `copyright` | the text after © in the footer |
| `contact` | the email address in the footer |
| `card` | a `static/` path of the link preview image |

The page markup is compiled templ code, so it cannot be replaced from the
folder. The coin name, ticker and hours name in the pages come from the node.

The folder must exist. A `brand.json` or translation that does not parse, or
a `brand.json` field that is not in the table, stops the explorer at startup.
Files are read through `os.Root`, so a link pointing out of the folder is not
served.

Rebranding the logo and name:

```sh
mkdir -p brand/static/img
cp fibercoin-logo.svg brand/static/img/logo.svg
cp fibercoin-logo-white.svg brand/static/img/logoBlueWhite.svg
cat > brand/brand.json <<'JSON'
{
  "name": "Fibercoin",
  "home": "https://fibercoin.example/",
  "menu": [{"name": "Wallet", "href": "https://fibercoin.example/wallet"}],
  "github": "https://github.com/fibercoin/fibercoin",
  "telegram": "",
  "copyright": "fibercoin.example",
  "contact": "contact@fibercoin.example"
}
JSON
skycoin explorer --node-addr http://127.0.0.1:6420 --files-folder brand
```

## API

The explorer API is served under `/api/...`. `/api.html` and `/api/docs`
describe its endpoints.

## Development

The e2e tests read every page against a pinned blockchain database.

```sh
make test-explorer-e2e
```

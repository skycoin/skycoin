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

## API

The explorer API is served under `/api/...`. `/api.html` and `/api/docs`
describe its endpoints.

## Development

The e2e tests read every page against a pinned blockchain database.

```sh
make test-explorer-e2e
```

# Fiber Coin Creation Documentation

Create new fiber coins from a [fiber.toml](../../config/fiber.toml) config file.

**Two workflows:**
1. **Quick Start (Recommended)**: Run with `skycoin` binary using environment variables (no compilation)
2. **Standalone Binary**: Generate coin-specific source code and compile a dedicated binary

---

## Running Skycoin Commands

Throughout this documentation, `skycoin` refers to any of the following interchangeable methods:

```bash
# From within cloned source directory
go run .

# From outside source
go run github.com/skycoin/skycoin@develop

# With release binary (>v0.28.0)
skycoin

# From skywire release binary (>v1.3.31)
skywire skycoin

# Using skywire from outside source
go run github.com/skycoin/skywire@develop skycoin
```

All commands produce the same help menu:

```
$ skycoin

    ┌─┐┬┌─┬ ┬┌─┐┌─┐┬┌┐┌
    └─┐├┴┐└┬┘│  │ │││││
    └─┘┴ ┴ ┴ └─┘└─┘┴┘└┘

 Available Commands:
  cli        skycoin command line interface
  daemon     skycoin wallet
  explorer   blockchain explorer
  newcoin    create a new fibercoin
  web        skycoin thin client web wallet

Flags:
  -b, --bv        print runtime/debug.BuildInfo.Main.Version
  -d, --info      print runtime/debug.BuildInfo
  -v, --version   version for skycoin
```

**For brevity, this documentation uses `skycoin` - substitute any method above.**

---

## Prerequisites

Depends on your chosen method:

| Method | Requires |
|--------|----------|
| Release binary | Nothing (pre-compiled) |
| `go run github.com/skycoin/skycoin@develop` | `go` 1.27.4+ only |
| `go run .` (from source) | `git` and `go` 1.27.4+ |

**Optional - Clone the source:**
```bash
mkdir -p $HOME/go/src/github.com/skycoin
cd $HOME/go/src/github.com/skycoin
git clone https://github.com/skycoin/skycoin
cd skycoin
```

---

## Quick Start - Runtime Configuration (Recommended)

**Time: ~30 seconds** | No compilation | Auto-configuration

### 1. Generate Genesis Wallet
```bash
skycoin cli addressGen > genesis.json
```

Creates deterministic wallet with genesis address, blockchain public/secret keys.

### 2. Create Configuration
```bash
skycoin newcoin config > mycoin.toml
```

The printed config holds Skycoin's own values: its genesis keys and
signature, its peers, its peer list URL and its 100 distribution addresses.

**Edit these fields:**
- `coin_name`: "mycoin" *. It also names the data directory, `$HOME/.mycoin`
- `display_name`: "MyCoin" *
- `ticker`: "MYC" *
- `genesis_coin_volume`: 100000000000000
- `port`: 6000 *
- `web_interface_port`: 6420 *
- `default_connections`: ["your.server.ip:6000"] *. The default list is Skycoin's nodes
- `peer_list_url`: "" or your own peers.txt URL *. The default is Skycoin's
- `genesis_timestamp`: the default is Skycoin's, from 2015
- `initial_unlocked_count`: Number of distribution addresses to unlock initially

`*` Required changes

**No need to clear** the other fields. Step 4 replaces `genesis_address_str`
and `blockchain_pubkey_str` with the keys of genesis.json and writes a new
`genesis_signature_str`. Step 3 replaces `distribution_addresses`.

The data goes to `$HOME/.<coin_name>` unless the toml sets
`data_directory = "/some/path"` (`$HOME` is expanded). An explicit
`--data-dir` flag beats both.

### 3. Generate Distribution Addresses
```bash
FIBER_TOML=mycoin.toml skycoin cli fiberAddressGen -n 10
```

Generates addresses and **automatically updates mycoin.toml**. Creates `addresses.txt` and `seeds.csv` (keep secure!).

### 4. Initialize Blockchain
```bash
GENESIS=genesis.json FIBER_TOML=mycoin.toml skycoin daemon --block-publisher --download-peerlist=false --disable-default-peers
```

Automatically:
- Loads credentials from genesis.json
- Loads config from mycoin.toml
- Creates genesis block and signature
- **Writes genesis credentials back to mycoin.toml**

### 5. Distribute Genesis Coins

In a separate terminal, with the `web_interface_port` of mycoin.toml:
```bash
RPC_ADDR="http://127.0.0.1:6420" skycoin cli distributeGenesis $(jq -r '.entries[0].secret_key' genesis.json)
```

Creates block #1, distributing coins equally to all distribution addresses.

Steps 1 to 5 are five commands and one edit. Nothing is copied from the
logs by hand.

---

## Subsequent Runs

**After first run**, mycoin.toml is fully populated:

```bash
# Block publisher, the same command as step 4
GENESIS=genesis.json FIBER_TOML=mycoin.toml skycoin daemon --block-publisher --download-peerlist=false --disable-default-peers

# Or with the key on the command line, where ps and the shell history can see it
FIBER_TOML=mycoin.toml skycoin daemon --block-publisher --blockchain-secret-key=$(jq -r '.entries[0].secret_key' genesis.json)

# Peer node (different port/directory)
FIBER_TOML=mycoin.toml skycoin daemon --port=7998 --data-dir=$HOME/.mycoin-peer --web-interface-port=7418
```

A peer finds the publisher through `default_connections`. Do not give a peer
`--disable-default-peers`, which drops that list too.

**Import distribution wallets** using seeds from `seeds.csv`:
```bash
skycoin cli walletCreate -s "seed phrase from seeds.csv" -l "Distribution 1"
```

---

## Traditional Workflow - Standalone Binary

For a standalone binary with compiled-in defaults:

### Steps 1-3: Same as Quick Start

Follow Quick Start steps 1-3 to create genesis.json, configure mycoin.toml, and generate distribution addresses.

### 4. Generate Source Code
```bash
skycoin newcoin createcoin --coin mycoin --config-file mycoin.toml
```

Creates:
- `cmd/mycoin/mycoin.go` - Standalone executable
- `cmd/mycoin/commands/root.go` - CLI commands
- `src/params/params.go` - Parameters with **compiled-in distribution addresses**

**Note:** Distribution address changes require re-running `createcoin`.

### 5. Build & Run
```bash
go build ./cmd/mycoin

# Initialize
go run cmd/mycoin/mycoin.go --block-publisher --blockchain-secret-key=$(jq -r '.entries[0].secret_key' genesis.json)

# Distribute genesis
RPC_ADDR="http://127.0.0.1:6420" skycoin cli distributeGenesis $(jq -r '.entries[0].secret_key' genesis.json)
```

### Comparison

| Feature | Quick Start | Traditional |
|---------|-------------|-------------|
| Distribution addresses | Loaded at runtime from fiber.toml | Compiled into binary |
| Changes | Edit fiber.toml (no recompile) | Requires recompilation |
| Multiple coins | One binary with different configs | Separate binary per coin |
| Deployment | Requires fiber.toml | Binary only |

---

## Environment Variables

### `GENESIS`
Points to genesis wallet JSON (from `cli addressGen`). Takes precedence over fiber.toml for credentials. Secret key **never** written to fiber.toml.

```bash
GENESIS=/path/to/genesis.json skycoin daemon --block-publisher
```

### `FIBER_TOML`
Points to coin configuration file. Auto-updated with genesis credentials on first run.

```bash
FIBER_TOML=/path/to/mycoin.toml skycoin daemon
```

### Configuration Precedence
1. CLI flags (`--genesis-address`, `--blockchain-secret-key`)
2. `GENESIS` environment variable
3. `FIBER_TOML` environment variable
4. Template defaults

---

## Commands Reference

### `cli fiberAddressGen` - Generate Distribution Addresses

```bash
skycoin cli fiberAddressGen [flags]
```

**Flags:**
- `-n, --num int` - Number of addresses (default 1)
- `-a, --addr-file string` - Output file (default "addresses.txt")
- `-s, --seed-file string` - Seed file (default "seeds.csv")
- `--overwrite` - Overwrite existing files

With `FIBER_TOML` set, automatically updates fiber.toml with `distribution_addresses`.

**Security:** `seeds.csv` contains wallet seeds - store offline, encrypt for production, never commit to version control.

### `cli distributeGenesis` - Distribute Genesis Coins

```bash
skycoin cli distributeGenesis [genesis_secret_key] [flags]
```

**Prerequisites:**
- Daemon running with `--block-publisher`
- Distribution addresses configured
- Blockchain at block 0 (genesis only)

**Environment:**
- `RPC_ADDR` - RPC address (default: http://127.0.0.1:6420)
- `COIN` - Coin name for data directory

Queries daemon for distribution addresses, creates transaction splitting genesis coins equally, signs with genesis secret key, injects into blockchain.

### `newcoin createcoin` - Generate Source Code

```bash
skycoin newcoin createcoin --coin <name> --config-file <path> [flags]
```

Generates coin-specific Go source files from fiber.toml templates. Use `--template-dir` to specify a custom template directory instead of the embedded templates. See `skycoin newcoin createcoin --help` for all flags.

### `newcoin templates` - Export Templates

```bash
# Print all templates to stdout
skycoin newcoin templates

# Export templates to a directory for customization
skycoin newcoin templates ./my-templates
```

Exports the embedded newcoin templates to a directory so they can be customized. After editing, use them with `createcoin`:

```bash
skycoin newcoin createcoin --coin mycoin --template-dir ./my-templates
```

### `newcoin config` - Print Default Config

```bash
skycoin newcoin config > mycoin.toml
```

Prints the embedded default fiber.toml configuration to stdout.

---

## Configuration

### Key fiber.toml Fields

**Auto-populated:**
- `genesis_address_str`, `blockchain_pubkey_str`, `genesis_signature_str` (from GENESIS on first run)
- `distribution_addresses` (from `fiberAddressGen`)

**Customize before first run:**
- `display_name`, `ticker` - Coin branding
- `genesis_coin_volume`, `max_coin_supply` - Supply parameters
- `port`, `web_interface_port` - Network ports
- `default_connections` - Trusted peers
- `initial_unlocked_count`, `unlock_address_rate`, `unlock_time_interval` - Distribution schedule
- `user_burn_factor` - Coinhour burn rate

See [fiber.toml](../../config/fiber.toml) or `skycoin newcoin config` for all options.

---

## Security Best Practices

### Genesis Secret Key

**Extremely sensitive** - allows block publishing. Empty genesis wallet after distribution, but protect the key.

**Development:**
```bash
GENESIS=genesis.json FIBER_TOML=mycoin.toml skycoin daemon --block-publisher
```

**Production:**
```bash
echo "your-secret-key" > /secure/path/publisher-key.txt
chmod 600 /secure/path/publisher-key.txt

FIBER_TOML=mycoin.toml skycoin daemon \
  --block-publisher \
  --blockchain-secret-key=$(cat /secure/path/publisher-key.txt)

history -c
```

### What to Share vs. Keep Private

**Public:**
- `fiber.toml` (after genesis credentials populated)
- Compiled binary
- `peers.txt`, blockchain data
- `addresses.txt`

**Private:**
- `genesis.json` (blockchain secret key)
- `seeds.csv` (wallet seeds)
- Publisher node private keys

---

## Production Deployment

**Mobile Wallet Node:**
```bash
FIBER_TOML=mycoin.toml skycoin daemon \
  --enable-all-api-sets=true \
  --disable-csrf \
  --host-whitelist node.mycoin.com \
  --port=6000 \
  --web-interface-port=6419
```

**Block Publisher (Internal):**
```bash
FIBER_TOML=mycoin.toml skycoin daemon \
  --block-publisher=true \
  --blockchain-secret-key=$(cat /secure/publisher-key.txt) \
  --port=6001 \
  --web-interface-port=6418 \
  --data-dir=$HOME/.mycoin-publisher
```

**Reverse Proxy (Caddy):**
```
node.mycoin.com {
    reverse_proxy 127.0.0.1:6419
}

explorer.mycoin.com {
    reverse_proxy 127.0.0.1:8003
}
```

**Typical Infrastructure:**
- `node.mycoin.com` - Public API for mobile wallets
- `explorer.mycoin.com` - Blockchain explorer
- `downloads.mycoin.com/blockchain/peers.txt` - Peer list
- `version.mycoin.com/mycoin/version.txt` - Version check

---

## Troubleshooting

### Reset Blockchain

Stop the node with Ctrl+C, then:

```bash
# Remove blockchain data (keeps wallets)
rm -f ~/.mycoin/data.db

# Re-run steps 4 and 5
GENESIS=genesis.json FIBER_TOML=mycoin.toml skycoin daemon --block-publisher --download-peerlist=false --disable-default-peers
```

With `GENESIS` set the daemon makes a new genesis block and writes its
signature to mycoin.toml, so the genesis fields need no clearing. Every peer
must then use the new mycoin.toml and remove its own data too.

### Common Issues

**"Failed to load GENESIS wallet"**
- Verify path and JSON validity: `jq . genesis.json`
- Check permissions: `chmod 600 genesis.json`

**"Failed to load FIBER_TOML config"**
- Verify path and TOML syntax
- Ensure required fields are present

**Help menu doesn't show custom values**
- Set environment variables before `--help`:
  ```bash
  GENESIS=genesis.json FIBER_TOML=mycoin.toml skycoin --help
  ```

**"Could not connect to any trusted peer"**
- Normal for new coins with no network
- Set up peer network using `default_connections` in fiber.toml

**Genesis signature not in fiber.toml after first run**
- Check logs for "Updated fiber.toml with genesis credentials"
- Verify fiber.toml is writable
- Ensure FIBER_TOML env is set

---

## Compared with the Old Manual Process

The old process took the genesis signature from the logs and copied it and
the keys into fiber.toml by hand, with restarts in between. Now the daemon
writes the genesis address, public key and signature to fiber.toml itself,
`fiberAddressGen` writes the distribution addresses, and `distributeGenesis`
reads them from the running daemon. The secret key is never written to
fiber.toml.

---

## Getting Help

- [Troubleshooting](#troubleshooting) section above
- [GitHub Issues](https://github.com/skycoin/skycoin/issues)
- Telegram: [@skycoin](https://t.me/skycoin) or [@skywire](https://t.me/skywire)

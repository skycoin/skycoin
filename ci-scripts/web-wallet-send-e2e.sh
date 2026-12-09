#!/bin/bash
# Web wallet test of an ordinary send from a deterministic browser wallet on a
# throwaway fiber coin chain (joint-chain.sh). TestIntegrationWebWalletSend in
# src/ui2/integration drives the ui2 pages of `skycoin web` as bw.js does. It
# loads a funded seed with one address, sends once signed with the cipher and
# once as an unsigned transaction signed on the transactions page, and checks
# each time that the change goes to the wallet's next address and the wallet
# shows all its coins. Needs go, curl and jq.
set -euo pipefail
REPO_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$REPO_ROOT"
JOINT_PEERED=1
source ci-scripts/joint-chain.sh
joint_chain_setup

SENDER_SEED="${SENDER_SEED:-legal winner thank year wave sausage worth useful legal winner thank yellow}"
echo "=== fund the sending wallet"
DIST=$(make_wallet dist3 "$(seed_row 3)")
SENDER=$(make_wallet sender "$SENDER_SEED")
curl -s -X POST "$HOST/api/v1/wallet/newAddress" -d "id=$SENDER" -d "num=1" >/dev/null
S0=$(addr "$SENDER" 0); S1=$(addr "$SENDER" 1); S2=$(addr "$SENDER" 2)
inject "$("$SKY" cli createRawTransactionV2 "$DIST" "$S0" 10)" >/dev/null
wait_block 3
[[ $(uxout "$S0" coins) == "10.000000" ]] || fail "the sending wallet was not funded"
pass "sender $S0 holds 10 coins"

# The wallet refuses a node without peers, and the peer relays its broadcast
joint_chain_add_peer

WEB_PORT=$(free_port $((PORT + 1)))
WEB="http://127.0.0.1:$WEB_PORT"
echo "=== start the web wallet on $WEB"
"$SKY" web --node-url "$PEER_HOST" --port "$WEB_PORT" --btc-electrum-url none > "$DATA_DIR/web.log" 2>&1 &
EXTRA_PIDS+=($!)
for _ in $(seq 1 60); do
    curl -sf -o /dev/null "$WEB/" && break
    sleep 1
done
curl -sf -o /dev/null "$WEB/" || { tail -20 "$DATA_DIR/web.log" >&2; fail "web wallet did not start"; }

export SEND_SEED="$SENDER_SEED" SEND_ADDRS="$S0,$S1,$S2" SEND_TO="$V1" SEND_NODE="$PEER_HOST"

echo "=== run the web wallet test"
SKYCOIN_WALLET_E2E=1 SKYCOIN_WALLET_HOST="$WEB" go test -count=1 -v -timeout=10m -run "^TestIntegrationWebWalletSend$" ./src/ui2/integration/

GOT=$(uxout "$S2" coins)
[[ "$GOT" == "5.000000" ]] || fail "the last change address holds $GOT coins, want 5.000000"
pass "both sends confirmed, the change of the second is $GOT coins on $S2"

echo "ALL WEB WALLET SEND TESTS PASSED"

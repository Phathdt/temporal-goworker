#!/usr/bin/env bash
# Full checkout flow end-to-end demo
# Runs steps 1→3→4 with status checks in between.
# Usage: ./05_full_flow.sh [order_id]
#
# Requirements: curl, jq, openssl

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE_URL="${BASE_URL:-http://localhost:8080}"
export BASE_URL

ORDER_ID="${1:-o-$(date +%s)}"
TX_ID="txn-$(date +%s)"
AMOUNT="149.99"

echo "========================================"
echo "  Checkout Full Flow Demo"
echo "  order_id   : ${ORDER_ID}"
echo "  amount     : ${AMOUNT}"
echo "========================================"
echo ""

# ── Step 1: Start checkout ────────────────────────────────────────────────────
echo "[ 1/5 ] Starting checkout..."
bash "${SCRIPT_DIR}/01_start_checkout.sh" "${ORDER_ID}" "u-1" "p-1" "${AMOUNT}"
echo ""

# ── Step 2: Check status (pending → reserved) ─────────────────────────────────
echo "[ 2/5 ] Checking status (should be RUNNING / reserved)..."
sleep 1
bash "${SCRIPT_DIR}/02_get_checkout_status.sh" "${ORDER_ID}"
echo ""

# ── Step 3: Send payment webhook ──────────────────────────────────────────────
echo "[ 3/5 ] Sending payment webhook (SUCCESS)..."
bash "${SCRIPT_DIR}/03_send_payment_webhook.sh" "${ORDER_ID}" "${TX_ID}" "${AMOUNT}" "SUCCESS"
echo ""

# ── Step 4: Check status (payment charged → confirmed) ───────────────────────
echo "[ 4/5 ] Checking status after payment (workflow running delivery wait)..."
sleep 2
bash "${SCRIPT_DIR}/02_get_checkout_status.sh" "${ORDER_ID}"
echo ""

# ── Step 5: Signal delivery ───────────────────────────────────────────────────
echo "[ 5/5 ] Signaling delivery..."
bash "${SCRIPT_DIR}/04_signal_delivery.sh" "${ORDER_ID}" "TRACK-${ORDER_ID}"
echo ""

# ── Final status ──────────────────────────────────────────────────────────────
echo "[ DONE ] Final checkout status..."
sleep 1
bash "${SCRIPT_DIR}/02_get_checkout_status.sh" "${ORDER_ID}"
echo ""
echo "========================================"
echo "  Full flow complete ✔"
echo "========================================"

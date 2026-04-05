#!/usr/bin/env bash
# Step 1: Start a checkout — POST /api/v1/checkout
# Usage: ./01_start_checkout.sh [order_id] [user_id] [product_id] [amount]

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ORDER_ID="${1:-o-$(date +%s)}"
USER_ID="${2:-u-1}"
PRODUCT_ID="${3:-p-1}"
AMOUNT="${4:-99.99}"

echo "▶ Starting checkout for order_id=${ORDER_ID}"

curl -s -X POST "${BASE_URL}/api/v1/checkout" \
  -H "Content-Type: application/json" \
  -d "{
    \"order_id\": \"${ORDER_ID}\",
    \"user_id\": \"${USER_ID}\",
    \"product_id\": \"${PRODUCT_ID}\",
    \"amount\": ${AMOUNT}
  }" | jq .

echo ""
echo "✔ Checkout started. Workflow is now waiting for payment signal (30-min timer)."
echo "  ORDER_ID=${ORDER_ID}"

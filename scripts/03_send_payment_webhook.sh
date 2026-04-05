#!/usr/bin/env bash
# Step 3: Send payment webhook — POST /api/v1/webhooks/payment
# Computes HMAC-SHA256 signature using openssl (must match webhookSecret in main.go)
# Usage: ./03_send_payment_webhook.sh <order_id> [transaction_id] [amount] [status]

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
WEBHOOK_SECRET="${WEBHOOK_SECRET:-dev-secret}"

ORDER_ID="${1:?Usage: $0 <order_id> [transaction_id] [amount] [status]}"
TX_ID="${2:-txn-$(date +%s)}"
AMOUNT="${3:-99.99}"
STATUS="${4:-SUCCESS}"  # SUCCESS | FAILED

BODY="{\"order_id\":\"${ORDER_ID}\",\"amount\":${AMOUNT},\"transaction_id\":\"${TX_ID}\",\"method\":\"card\",\"status\":\"${STATUS}\"}"

# Compute HMAC-SHA256 signature (hex) — matches verifyHMAC() in api/webhook_handler.go
SIG=$(printf '%s' "${BODY}" | openssl dgst -sha256 -hmac "${WEBHOOK_SECRET}" | awk '{print $2}')

echo "▶ Sending payment webhook"
echo "  order_id=${ORDER_ID}  transaction_id=${TX_ID}  amount=${AMOUNT}  status=${STATUS}"
echo "  X-Signature=${SIG}"

curl -s -X POST "${BASE_URL}/api/v1/webhooks/payment" \
  -H "Content-Type: application/json" \
  -H "X-Signature: ${SIG}" \
  -d "${BODY}" | jq .

echo ""
echo "✔ Webhook sent. Workflow should now charge payment and proceed to happy path."

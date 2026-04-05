#!/usr/bin/env bash
# Step 4: Signal delivery — POST /api/v1/checkout/:order_id/deliver
# Usage: ./04_signal_delivery.sh <order_id> [tracking_number]

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ORDER_ID="${1:?Usage: $0 <order_id> [tracking_number]}"
TRACKING="${2:-TRACK-${ORDER_ID}}"

echo "▶ Signaling delivery for order_id=${ORDER_ID}  tracking=${TRACKING}"

curl -s -X POST "${BASE_URL}/api/v1/checkout/${ORDER_ID}/deliver?tracking=${TRACKING}" | jq .

echo ""
echo "✔ Delivery signaled. Workflow should send review request and complete."

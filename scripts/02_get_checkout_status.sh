#!/usr/bin/env bash
# Step 2: Get checkout status — GET /api/v1/checkout/:order_id
# Usage: ./02_get_checkout_status.sh <order_id>

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ORDER_ID="${1:?Usage: $0 <order_id>}"

echo "▶ Getting checkout status for order_id=${ORDER_ID}"

curl -s "${BASE_URL}/api/v1/checkout/${ORDER_ID}" | jq .

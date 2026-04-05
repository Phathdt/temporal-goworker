# tempora-goworker

A Go service demonstrating **Temporal workflow orchestration** with a DDD modular structure, OpenTelemetry distributed tracing (Grafana Tempo), and a Fiber HTTP API.

## Stack

- **[Temporal](https://temporal.io/)** — durable workflow execution (signals, timers, compensation)
- **[Fiber](https://gofiber.io/)** — HTTP framework
- **[OpenTelemetry](https://opentelemetry.io/)** + **[Grafana Tempo](https://grafana.com/oss/tempo/)** — distributed tracing
- **PostgreSQL** — Temporal persistence backend

## Project structure

```
.
├── api/                        # HTTP handlers (Fiber) + webhook handler
├── middleware/                 # request_id, logger, response wrapper
├── modules/
│   ├── orders/                 # OrderWorkflow (validate → reserve → charge → confirm)
│   ├── refunds/                # RefundWorkflow
│   ├── shipments/              # ShipmentWorkflow
│   └── checkout/               # CheckoutWorkflow (signals + timers + compensation)
│       ├── application/dto/
│       ├── application/services/
│       ├── domain/entities/
│       ├── domain/interfaces/
│       └── infrastructure/
│           ├── fake/           # fake external services (inventory, payment, notifier, warehouse, idempotency)
│           ├── repositories/   # in-memory checkout store
│           └── temporal/       # CheckoutWorkflow + Activities
├── pkg/
│   ├── logger/                 # structured logger + Temporal adapter
│   ├── otel/                   # StartSpan helper
│   ├── temporal/               # shared Client interface (ExecuteWorkflow, SignalWorkflow, ...)
│   ├── tracing/                # OTLP exporter init
│   └── validator/              # request validation
├── scripts/                    # bash scripts for manual flow testing
├── main.go
├── docker-compose.yml
└── Makefile
```

## Quick start

**1. Start infrastructure**

```bash
make infra-up
```

| Service | URL |
|---|---|
| Temporal UI | http://localhost:8088 |
| Grafana | http://localhost:3000 (admin / admin) |

**2. Run the app**

```bash
make run
```

## API

### Orders

```bash
# Create order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"order_id":"o-1","user_id":"u-1","product_id":"p-1","amount":99.99}'

# Get order status
curl http://localhost:8080/api/v1/orders/o-1

# Refund
curl -X POST http://localhost:8080/api/v1/orders/o-1/refund \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u-1","amount":99.99,"reason":"customer request"}'

# Ship
curl -X POST http://localhost:8080/api/v1/orders/o-1/ship \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u-1","address":"123 Main St, Hanoi"}'
```

### Checkout (signal-based workflow)

```bash
# 1. Start checkout — workflow waits up to 30 min for payment signal
curl -X POST http://localhost:8080/api/v1/checkout \
  -H "Content-Type: application/json" \
  -d '{"order_id":"o-1","user_id":"u-1","product_id":"p-1","amount":99.99}'

# 2. Get status
curl http://localhost:8080/api/v1/checkout/o-1

# 3. Payment webhook (HMAC-SHA256 signed)
BODY='{"order_id":"o-1","amount":99.99,"transaction_id":"txn-1","method":"card","status":"SUCCESS"}'
SIG=$(printf '%s' "$BODY" | openssl dgst -sha256 -hmac "dev-secret" | awk '{print $2}')
curl -X POST http://localhost:8080/api/v1/webhooks/payment \
  -H "Content-Type: application/json" \
  -H "X-Signature: $SIG" \
  -d "$BODY"

# 4. Signal delivery (dev/test helper)
curl -X POST "http://localhost:8080/api/v1/checkout/o-1/deliver?tracking=TRACK-123"
```

### Full flow script (one command)

```bash
bash scripts/05_full_flow.sh [order_id]
```

Individual step scripts in `scripts/`:

| Script | Purpose |
|--------|---------|
| `01_start_checkout.sh` | Start checkout workflow |
| `02_get_checkout_status.sh` | Poll status |
| `03_send_payment_webhook.sh` | Fire signed payment webhook |
| `04_signal_delivery.sh` | Send delivery signal |
| `05_full_flow.sh` | Run all steps in sequence |

## CheckoutWorkflow

Signal/timer-based durable workflow:

```
ReserveInventory
  └─ workflow.Select ──────────────────────────────┐
       │ signal: payment-received              timer: 30min
       ▼                                            ▼
  ChargePayment                        ReleaseInventory + SendTimeoutEmail
       ├─ ok → ConfirmInventory + NotifyWarehouse + SendConfirmEmail
       │          └─ await delivery-confirmed signal (30-day timeout)
       │                └─ SendReviewRequest
       └─ fail → ReleaseInventory
```

Key features:
- `workflow.Select` races payment signal vs 30-min timer
- Compensation on charge failure → `ReleaseInventory`
- Durable delivery wait (30-day timeout → `AlertOps`)
- Webhook handler with HMAC-SHA256 verification + in-memory idempotency store

## Trace visualization

Every request produces a multi-layer trace visible in Grafana Tempo:

```
POST /api/v1/checkout
  └─ CheckoutService.StartCheckout
       ├─ CheckoutRepository.Save
       ├─ Temporal: StartWorkflow
       │    └─ CheckoutWorkflow
       │         ├─ CheckoutReserveInventory
       │         ├─ [signal: payment-received]
       │         ├─ CheckoutChargePayment
       │         ├─ CheckoutConfirmInventory
       │         ├─ CheckoutNotifyWarehouse
       │         ├─ CheckoutSendConfirmEmail
       │         ├─ [signal: delivery-confirmed]
       │         └─ CheckoutSendReviewRequest
       └─ CheckoutRepository.Save
```

Open Grafana → Explore → Tempo datasource → search by `service.name = temporal-goworker`.

## Build

```bash
make build   # → dist/tempora-goworker
make test    # run all tests
make mock    # regenerate mocks (mockery)
make clean   # rm -rf dist/
```

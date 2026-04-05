# tempora-goworker

A Go service demonstrating **Temporal workflow orchestration** with a DDD modular structure, OpenTelemetry distributed tracing (Grafana Tempo), and a Fiber HTTP API.

## Stack

- **[Temporal](https://temporal.io/)** — durable workflow execution
- **[Fiber](https://gofiber.io/)** — HTTP framework
- **[OpenTelemetry](https://opentelemetry.io/)** + **[Grafana Tempo](https://grafana.com/oss/tempo/)** — distributed tracing
- **PostgreSQL** — Temporal persistence backend

## Project structure

```
.
├── api/                        # HTTP handlers (Fiber)
├── middleware/                 # request_id, logger, response wrapper
├── modules/
│   ├── orders/
│   │   ├── application/dto/    # CreateOrderRequest/Response
│   │   ├── application/services/
│   │   ├── domain/entities/
│   │   ├── domain/interfaces/
│   │   └── infrastructure/
│   │       ├── repositories/   # in-memory store
│   │       └── temporal/       # OrderWorkflow + activities
│   ├── refunds/                # same pattern
│   └── shipments/              # same pattern
├── pkg/
│   ├── logger/                 # structured logger + Temporal adapter
│   ├── otel/                   # StartSpan helper
│   ├── tracing/                # OTLP exporter init
│   └── validator/              # request validation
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

### Create order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"order_id":"o-1","user_id":"u-1","product_id":"p-1","amount":99.99}'
```

### Get order status
```bash
curl http://localhost:8080/api/v1/orders/o-1
```

### Refund
```bash
curl -X POST http://localhost:8080/api/v1/orders/o-1/refund \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u-1","amount":99.99,"reason":"customer request"}'
```

### Ship
```bash
curl -X POST http://localhost:8080/api/v1/orders/o-1/ship \
  -H "Content-Type: application/json" \
  -d '{"user_id":"u-1","address":"123 Main St, Hanoi"}'
```

## Trace visualization

Every request produces a multi-layer trace visible in Grafana Tempo:

```
POST /api/v1/orders
  └─ OrderService.CreateOrder
       ├─ OrderRepository.Save          (20ms simulated DB write)
       ├─ Temporal: StartWorkflow
       │    └─ OrderWorkflow
       │         ├─ ValidatePayment     (500ms)
       │         ├─ ReserveInventory    (800ms)
       │         ├─ ChargePayment       (1200ms)
       │         └─ SendConfirmation    (400ms)
       └─ OrderRepository.Save          (20ms — status: processing)
```

Open Grafana → Explore → Tempo datasource → search by `service.name = temporal-goworker`.

## Build

```bash
make build   # → dist/tempora-goworker
make clean   # rm -rf dist/
```

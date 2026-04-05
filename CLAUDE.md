# CLAUDE.md

## Project Overview

Go service demonstrating **Temporal workflow orchestration** with a clean DDD module structure, OpenTelemetry tracing, and Fiber HTTP API.

## Module: `temporal-goworker`

## Architecture

```
Handler (Fiber) → Service → Repository
                ↘ Temporal Client → Workflow → Activities
```

### Module structure (per domain)

```
modules/{domain}/
├── application/
│   ├── dto/           ← HTTP request/response structs
│   └── services/      ← business logic; implements domain interface
├── domain/
│   ├── entities/      ← pure domain structs
│   ├── interfaces/    ← repository + service interfaces
│   └── errors.go
└── infrastructure/
    ├── repositories/  ← in-memory impl with OTel spans
    ├── fake/          ← fake external services (checkout module only)
    └── temporal/      ← workflow + activities
```

### Modules: `orders`, `refunds`, `shipments`, `checkout`

## Key conventions

- **Struct visibility**: implementation structs are **unexported** (`orderService`, `orderRepository`)
- **Constructors return interfaces**: `NewOrderService(...) interfaces.OrderService`
- **Usecase layer**: only add when a handler needs to coordinate multiple services
- **OTel spans**: every service method and repo method opens a span via `pkg/otel.StartSpan`
- **Activity naming**: prefix activity methods with the module name to avoid registration collisions (e.g. `CheckoutReserveInventory` not `ReserveInventory`)
- **Task queues**: each module uses its own task queue and a dedicated `worker.New(...)` in `main.go`

## Commands

```bash
make run        # go run main.go
make build      # → dist/temporal-goworker
make clean      # rm dist/
make tidy       # go mod tidy
make fmt        # gofmt -w .
make mock       # regenerate mocks via mockery
make test       # go test ./...
make infra-up   # docker compose up -d
make infra-down # docker compose down
```

## Infrastructure (docker-compose)

| Service                   | Port |
| ------------------------- | ---- |
| Temporal server           | 7233 |
| Temporal UI               | 8088 |
| PostgreSQL                | 5432 |
| Grafana Tempo (OTLP gRPC) | 4317 |
| Grafana                   | 3000 |

## API endpoints

| Method | Path                                    | Description                                      |
| ------ | --------------------------------------- | ------------------------------------------------ |
| POST   | `/api/v1/orders`                        | Create order → triggers `OrderWorkflow`          |
| GET    | `/api/v1/orders/:order_id`              | Get order status                                 |
| POST   | `/api/v1/orders/:order_id/refund`       | Trigger `RefundWorkflow`                         |
| POST   | `/api/v1/orders/:order_id/ship`         | Trigger `ShipmentWorkflow`                       |
| POST   | `/api/v1/checkout`                      | Start `CheckoutWorkflow`                         |
| GET    | `/api/v1/checkout/:order_id`            | Get checkout status                              |
| POST   | `/api/v1/checkout/:order_id/deliver`    | Send delivery signal (dev/test helper)           |
| POST   | `/api/v1/webhooks/payment`              | Payment webhook — HMAC verified + idempotent     |

## Adding a new module

1. Create `modules/{name}/` with the structure above
2. Define entity in `domain/entities/`
3. Define repository + service interfaces in `domain/interfaces/`
4. Implement in-memory repo in `infrastructure/repositories/` (return interface)
5. Add workflow + activities in `infrastructure/temporal/` — **prefix all activity method names with the module name**
6. Implement service in `application/services/` (return interface)
7. Wire in `main.go`:
   - `NewXxxRepository()` → `NewXxxService(repo, temporalClient)`
   - Create a **dedicated worker**: `worker.New(c, xxxTemporal.TaskQueue, ...)`
   - Register workflow + all activities on that worker
8. Add handler methods in `api/handler.go` and register routes in `RegisterRoutes`

## pkg/temporal.Client interface

Shared interface wrapping the Temporal SDK client. Add methods here only when a new service needs them — current methods:

```go
ExecuteWorkflow(ctx, options, workflow, args...) (client.WorkflowRun, error)
DescribeWorkflowExecution(ctx, workflowID, runID) (*DescribeWorkflowExecutionResponse, error)
GetWorkflow(ctx, workflowID, runID) client.WorkflowRun
SignalWorkflow(ctx, workflowID, runID, signalName string, arg interface{}) error
```

After adding a method, run `make mock` to regenerate `pkg/temporal/mocks/mock_client.go`.

# CLAUDE.md

## Project Overview

Go service demonstrating **Temporal workflow orchestration** with a clean DDD module structure, OpenTelemetry tracing, and Fiber HTTP API.

Single binary with 5 CLI subcommands: one all-in-one monolith (`server`) and 4 independent microservices (`orders-svc`, `refunds-svc`, `shipments-svc`, `checkout-svc`).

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
    └── temporal/      ← workflow + activities; each has TaskQueue const
```

### Modules: `orders`, `refunds`, `shipments`, `checkout`

### Task queues (one per module)

| Module    | Task Queue            |
| --------- | --------------------- |
| orders    | `order-task-queue`    |
| refunds   | `refund-task-queue`   |
| shipments | `shipment-task-queue` |
| checkout  | `checkout-task-queue` |

## Key conventions

- **Struct visibility**: implementation structs are **unexported** (`orderService`, `orderRepository`)
- **Constructors return interfaces**: `NewOrderService(...) interfaces.OrderService`
- **Usecase layer**: only add when a handler needs to coordinate multiple services
- **OTel spans**: every service method and repo method opens a span via `pkg/otel.StartSpan`
- **Activity naming**: prefix activity methods with the module name to avoid registration collisions (e.g. `CheckoutReserveInventory` not `ReserveInventory`)
- **Task queues**: each module defines `TaskQueue` const in its `infrastructure/temporal/` package; services use their own queue (not another module's)
- **Config**: `pkg/config` provides `ServiceConfig`, `FromCLI`, `FromEnv`, `CommonCLIFlags` — use these in all `cmd/` entrypoints

## Commands

```bash
make run              # go run main.go server (monolith, :8080)
make run-orders       # orders-svc on :8081
make run-refunds      # refunds-svc on :8082
make run-shipments    # shipments-svc on :8083
make run-checkout     # checkout-svc on :8084
make build            # → dist/temporal-goworker
make build-all        # alias for build (single binary covers all subcommands)
make clean            # rm dist/
make tidy             # go mod tidy
make fmt              # gofmt -w .
make mock             # regenerate mocks via mockery
make test             # go test ./...
make infra-up         # docker compose up -d (infra only)
make infra-down       # docker compose down
make services-up      # docker compose --profile services up -d --build
make services-down    # docker compose --profile services down
```

## Infrastructure (docker-compose)

| Service                   | Port |
| ------------------------- | ---- |
| Temporal server           | 7233 |
| Temporal UI               | 8088 |
| PostgreSQL                | 5432 |
| Grafana Tempo (OTLP gRPC) | 4317 |
| Grafana                   | 3000 |

App containers (profile `services`): `orders-svc` → :8081, `checkout-svc` → :8084

## API endpoints

| Method | Path                                 | Description                                  |
| ------ | ------------------------------------ | -------------------------------------------- |
| POST   | `/api/v1/orders`                     | Create order → triggers `OrderWorkflow`      |
| GET    | `/api/v1/orders/:order_id`           | Get order status                             |
| POST   | `/api/v1/orders/:order_id/refund`    | Trigger `RefundWorkflow`                     |
| POST   | `/api/v1/orders/:order_id/ship`      | Trigger `ShipmentWorkflow`                   |
| POST   | `/api/v1/checkout`                   | Start `CheckoutWorkflow`                     |
| GET    | `/api/v1/checkout/:order_id`         | Get checkout status                          |
| POST   | `/api/v1/checkout/:order_id/deliver` | Send delivery signal (dev/test helper)       |
| POST   | `/api/v1/webhooks/payment`           | Payment webhook — HMAC verified + idempotent |

## Adding a new module

1. Create `modules/{name}/` with the structure above
2. Define entity in `domain/entities/`
3. Define repository + service interfaces in `domain/interfaces/`
4. Implement in-memory repo in `infrastructure/repositories/` (return interface)
5. Add workflow + activities in `infrastructure/temporal/` — **add `TaskQueue` const**, **prefix all activity method names with the module name**
6. Implement service in `application/services/` (return interface) — use **own** `TaskQueue` const
7. Wire in `cmd/server.go` (monolith): create dedicated `worker.New(c, xxxTemporal.TaskQueue, ...)`, register workflow + activities
8. Create `cmd/{name}_svc.go` with `RunXxxSvc` using `pkgconfig.FromCLI` + same wiring pattern as other svc files
9. Add handler in `api/{name}_handler.go` with `RegisterRoutes`
10. Register new subcommand in `main.go` using `pkgconfig.CommonCLIFlags(":808X")`

## pkg/config

```go
// Load from env vars (for Docker/prod)
cfg := config.FromEnv("my-svc")

// Load from urfave/cli context (for CLI subcommands)
cfg := config.FromCLI(c, "my-svc")

// cfg fields: ServiceName, TemporalHost, OTelEndpoint, ListenAddr, WebhookSecret
```

## pkg/temporal.Client interface

Shared interface wrapping the Temporal SDK client. Add methods here only when a new service needs them — current methods:

```go
ExecuteWorkflow(ctx, options, workflow, args...) (client.WorkflowRun, error)
DescribeWorkflowExecution(ctx, workflowID, runID) (*DescribeWorkflowExecutionResponse, error)
GetWorkflow(ctx, workflowID, runID) client.WorkflowRun
SignalWorkflow(ctx, workflowID, runID, signalName string, arg interface{}) error
```

After adding a method, run `make mock` to regenerate `pkg/temporal/mocks/mock_client.go`.

# Codebase Summary

**Generated from:** `repomix-output.xml`  
**Date:** 2026-04-05  
**Language:** Go 1.26+

---

## Project Stats

- **Total Files:** 98
- **Total Characters:** 223,399
- **Estimated Tokens:** 58,747
- **Architecture:** Domain-Driven Design + Microservices
- **Binary:** Single executable with 4 CLI subcommands (monolith + 3 independent services)

---

## Quick Start

### Run Monolith (All-in-One)
```bash
go run main.go server
# Listens on :8080
# Starts all 4 Temporal workers internally
# Hit: POST http://localhost:8080/api/v1/orders
```

### Run Microservices (Distributed)
```bash
# Terminal 1: Orders service
go run main.go orders-svc    # :8081

# Terminal 2: Refunds service
go run main.go refunds-svc   # :8082

# Terminal 3: Shipments service
go run main.go shipments-svc # :8083

# Terminal 4: Checkout service
go run main.go checkout-svc  # :8084
```

### Start Infrastructure
```bash
make infra-up       # Docker Compose: Temporal + PostgreSQL + Grafana
make services-up    # Infrastructure + all 4 microservices
```

---

## Architecture Overview

### Deployment Models

| Mode | Command | Use Case |
|------|---------|----------|
| **Monolith** | `go run main.go server` | Development, testing, small deployments |
| **Microservices** | `go run main.go {orders\|refunds\|shipments\|checkout}-svc` | Production, independent scaling, fault isolation |

### Service Topology

```
┌─ Orders Service (port :8081)
│   └─ Worker: order-task-queue
│
├─ Refunds Service (port :8082)
│   └─ Worker: refund-task-queue
│
├─ Shipments Service (port :8083)
│   └─ Worker: shipment-task-queue
│
└─ Checkout Service (port :8084)
    └─ Worker: checkout-task-queue
         └─ Webhook handler: POST /api/v1/webhooks/payment

All connect to:
  • Temporal Server (localhost:7233)
  • PostgreSQL (localhost:5432)
  • Grafana Tempo (localhost:4317, gRPC)
```

---

## Module Breakdown

### 1. Orders (`modules/orders/`)

**Purpose:** Order creation and lifecycle management.

**Endpoints:**
- `POST /api/v1/orders` → Create order, trigger OrderWorkflow
- `GET /api/v1/orders/:order_id` → Get order status

**Workflow:** `OrderWorkflow`
- Activity: `OrderProcessItem` (process order items)

**Task Queue:** `order-task-queue`

**Key Files:**
- `application/services/order_service.go` — Business logic
- `infrastructure/repositories/order_repository.go` — In-memory store
- `infrastructure/temporal/order_workflow.go` — Temporal workflow definition
- `domain/interfaces/order_service.go`, `order_repository.go` — Contracts

---

### 2. Refunds (`modules/refunds/`)

**Purpose:** Refund processing and management.

**Endpoints:**
- `POST /api/v1/orders/:order_id/refund` → Trigger RefundWorkflow

**Workflow:** `RefundWorkflow`
- Activity: `RefundProcessRefund` (process refund)

**Task Queue:** `refund-task-queue`

**Key Files:**
- `application/services/refund_service.go`
- `infrastructure/repositories/refund_repository.go`
- `infrastructure/temporal/refund_workflow.go`

---

### 3. Shipments (`modules/shipments/`)

**Purpose:** Shipment tracking and management.

**Endpoints:**
- `POST /api/v1/orders/:order_id/ship` → Trigger ShipmentWorkflow

**Workflow:** `ShipmentWorkflow`
- Activity: `ShipmentProcessShipment` (process shipment)

**Task Queue:** `shipment-task-queue`

**Key Files:**
- `application/services/shipment_service.go`
- `infrastructure/repositories/shipment_repository.go`
- `infrastructure/temporal/shipment_workflow.go`

---

### 4. Checkout (`modules/checkout/`)

**Purpose:** Payment-aware checkout flow with inventory management.

**Endpoints:**
- `POST /api/v1/checkout` → Start CheckoutWorkflow
- `GET /api/v1/checkout/:order_id` → Get checkout status
- `POST /api/v1/checkout/:order_id/deliver` → Signal delivery (test helper)
- `POST /api/v1/webhooks/payment` → Payment webhook handler (HMAC-verified)

**Workflow:** `CheckoutWorkflow`
- Phase 1: Reserve inventory
- Phase 2: Race between payment signal (30-min timeout) and webhook
- Phase 3: Charge payment / release inventory
- Phase 4: Await delivery signal

**Activities:**
- `CheckoutReserveInventory`
- `CheckoutChargePayment`
- `CheckoutConfirmInventory`
- `CheckoutReleaseInventory`
- `CheckoutNotifyWarehouse`
- `CheckoutSendConfirmEmail`
- `CheckoutSendReviewRequest`

**Task Queue:** `checkout-task-queue`

**Key Files:**
- `application/services/checkout_service.go`
- `infrastructure/repositories/checkout_repository.go`
- `infrastructure/temporal/checkout_workflow.go`, `checkout_activities.go`
- `infrastructure/fake/` — Fake payment gateway, inventory, warehouse for testing

---

## Shared Infrastructure

### API Handlers (`api/`)

| File | Purpose | Monolith | Microservices |
|------|---------|----------|---------------|
| `handler.go` | Routes all 4 services | ✓ | Only in server mode |
| `orders_handler.go` | Orders endpoints | Used by handler.go | Used by orders-svc |
| `refunds_handler.go` | Refunds endpoints | Used by handler.go | Used by refunds-svc |
| `shipments_handler.go` | Shipments endpoints | Used by handler.go | Used by shipments-svc |
| `checkout_handler.go` | Checkout endpoints | Used by handler.go | Used by checkout-svc |
| `webhook_handler.go` | Webhook routes | (legacy) | Integrated into checkout-svc |

### CLI Commands (`cmd/`)

| Command | Port | Workers | Use |
|---------|------|---------|-----|
| `server` | :8080 | All 4 | Monolith: orders + refunds + shipments + checkout |
| `orders-svc` | :8081 | 1x order-task-queue | Microservice: orders only |
| `refunds-svc` | :8082 | 1x refund-task-queue | Microservice: refunds only |
| `shipments-svc` | :8083 | 1x shipment-task-queue | Microservice: shipments only |
| `checkout-svc` | :8084 | 1x checkout-task-queue | Microservice: checkout only |

### Configuration (`pkg/config/`)

- `config.go` — `ServiceConfig` struct (service name, host, port, Temporal host, OTLP endpoint, webhook secret)
- `cli_flags.go` — `CommonCLIFlags()`, `WebhookSecretFlag()`, `FromCLI()`

**All services accept:**
```bash
--host 0.0.0.0
--port :8080 (varies per service)
--temporal-host localhost:7233
--otel-endpoint localhost:4317
--webhook-secret {secret}  (checkout-svc only)
```

### Logging (`pkg/logger/`)

- `logger.go` — Structured logging interface (Info, Warn, Error)
- `temporal_adapter.go` — Adapts Temporal SDK to logger interface

### Temporal (`pkg/temporal/`)

- `client.go` — Shared Temporal client interface (used by all services)
  - `ExecuteWorkflow(ctx, options, workflow, args...)`
  - `DescribeWorkflowExecution(ctx, workflowID, runID)`
  - `SignalWorkflow(ctx, workflowID, runID, signalName, arg)`
  - `GetWorkflow(ctx, workflowID, runID)`

- `mocks/mock_client.go` — Auto-generated mock for testing (via `mockery`)

### Tracing (`pkg/tracing/`)

- `tracing.go` — OpenTelemetry initialization (exports to Grafana Tempo on :4317)

### Utilities (`pkg/otel/`, `pkg/validator/`)

- `otel/span.go` — `StartSpan(ctx, name)` helper
- `validator/validator.go` — Input validation wrapper (go-playground/validator)

### Middleware (`middleware/`)

- `request_id.go` — Generate unique request ID per request
- `request_logger.go` — Log HTTP requests (method, path, status, latency)
- `json_response_wrapper.go` — Envelope JSON responses

---

## Data Flow Examples

### Example 1: Create Order (Monolith Mode)

```
1. POST http://localhost:8080/api/v1/orders
   {
     "order_id": "order-123",
     "user_id": "user-456",
     "product_id": "prod-789",
     "amount": 5000
   }

2. api/handler.go → OrdersHandler.createOrder()
   (validates input via go-playground/validator)

3. → OrderService.CreateOrder()
   (application/services/order_service.go)
   - Creates Order entity
   - Saves to OrderRepository (in-memory store)
   - Starts OrderWorkflow via Temporal client

4. → OrderWorkflow (infrastructure/temporal/order_workflow.go)
   - Executes OrderProcessItem activity

5. → Temporal worker (order-task-queue) picks up the workflow
   - Executes activity
   - Persists state to PostgreSQL

6. Response: { "workflow_id": "order-order-123", "run_id": "...", "status": "processing" }
```

### Example 2: Payment Webhook (Checkout Service)

```
1. POST http://localhost:8084/api/v1/webhooks/payment
   Headers: X-Signature: {hmac-sha256}
   Body: { "order_id": "order-123", "transaction_id": "txn-999", "status": "SUCCESS", "amount": 5000 }

2. api/checkout_handler.go → CheckoutHandler.handlePaymentWebhook()
   - Verify HMAC signature
   - Check idempotency key (Redis/in-memory)
   - Parse payload

3. → CheckoutService.SignalPayment()
   (application/services/checkout_service.go)
   - Look up running CheckoutWorkflow by order_id
   - Send PaymentReceived signal with transaction details

4. → CheckoutWorkflow receives signal (infrastructure/temporal/checkout_workflow.go)
   - Workflow continues from awaiting payment signal
   - Executes CheckoutChargePayment activity

5. → Temporal worker (checkout-task-queue) executes activity
   - Calls fake payment gateway (or real one in production)
   - Returns success

6. → Workflow continues
   - ConfirmInventory
   - NotifyWarehouse
   - SendConfirmEmail
   - Await delivery signal

7. Response: { "status": "signaled" }
```

### Example 3: Microservices Mode - Cross-Service Workflow

```
1. Orders Service: POST /api/v1/orders
   - Creates Order
   - Starts OrderWorkflow

2. OrderWorkflow (task queue: order-task-queue)
   - Processes order item

3. OrderWorkflow may trigger RefundWorkflow
   (ExecuteWorkflow on refund-task-queue)

4. Refunds Service (separate process) worker picks up workflow
   - Refunds Service has its own Refund worker on refund-task-queue
   - Executes RefundWorkflow activities

5. Shipments Service worker picks up ShipmentWorkflow
   (triggered by Orders)
   - Separate process, separate task queue

All three services connected to same Temporal server + PostgreSQL.
Cross-process communication via Temporal workflows + task queues.
No direct HTTP calls between services (except API clients).
```

---

## Key Technologies

| Technology | Version | Role |
|------------|---------|------|
| Go | 1.26+ | Language |
| Temporal SDK | v1.41.1 | Workflow orchestration |
| Fiber | v2.52.12 | HTTP framework |
| OpenTelemetry | v1.43.0 | Distributed tracing |
| PostgreSQL | 15+ (Docker) | Persistence |
| Grafana Tempo | (Docker) | Trace backend |
| Grafana | (Docker) | Observability dashboard |

---

## Testing

### Unit Tests
- Located in `{module}/application/services/*_test.go`
- Located in `{module}/infrastructure/repositories/*_test.go`
- Mocks auto-generated via `mockery` → `domain/interfaces/mocks/`

```bash
make test            # Run all tests
make test-coverage   # Coverage report (target: >= 90%)
make mock            # Regenerate mocks
```

### Integration Tests
- Scripts in `scripts/` folder:
  - `01_start_checkout.sh` — Create checkout
  - `02_get_checkout_status.sh` — Query status
  - `03_send_payment_webhook.sh` — Send webhook
  - `04_signal_delivery.sh` — Signal delivery
  - `05_full_flow.sh` — End-to-end test

---

## Observability

### Tracing
All services emit OpenTelemetry traces to Grafana Tempo.

**Access:**
1. Open Grafana: http://localhost:3000
2. Navigate to Explore → Tempo datasource
3. Search by `service.name = "temporal-goworker"`
4. Filter by `request_id` (unique per HTTP request)

### Traces Include
- HTTP request/response (method, path, status, latency)
- Service layer (CreateOrder, SignalPayment, etc.)
- Repository layer (Save, FindByID, etc.)
- Temporal workflow execution hierarchy

---

## Infrastructure Stack

### Docker Compose Services

```yaml
services:
  postgres:
    image: postgres:15
    ports: [5432]
    env: POSTGRES_DB=temporal

  temporal:
    image: temporalio/auto-setup:latest
    ports: [7233, 8088]
    depends_on: postgres

  tempo:
    image: grafana/tempo:latest
    ports: [4317, 3200]

  grafana:
    image: grafana/grafana:latest
    ports: [3000]
    provisioning: datasources/tempo.yaml

  # Services (only with --profile services)
  orders-svc:
    build: .
    command: orders-svc
    ports: [8081]

  refunds-svc:
    build: .
    command: refunds-svc
    ports: [8082]

  shipments-svc:
    build: .
    command: shipments-svc
    ports: [8083]

  checkout-svc:
    build: .
    command: checkout-svc
    ports: [8084]
```

**Startup:**
```bash
make infra-up        # Temporal + PostgreSQL + Grafana (no app services)
make services-up     # All of the above + all 4 app services
make services-down   # Stop all
```

---

## Build & Deployment

### Local Development
```bash
make build                # Create dist/temporal-goworker binary
make run                  # Monolith mode (dev)
make run-orders           # Orders service only (dev)
make fmt && make lint     # Format + lint
make test                 # Run tests
```

### Docker
```bash
docker build -t temporal-goworker .
docker run -p 8080:8080 temporal-goworker server
docker run -p 8081:8081 temporal-goworker orders-svc
```

**Dockerfile:** Multi-stage build (compile + runtime)
- Stage 1: `golang:1.26` → build binary
- Stage 2: `alpine:latest` → minimal runtime image

---

## File Manifest (Top-Level)

| File/Dir | Purpose |
|----------|---------|
| `main.go` | CLI app definition (4 subcommands: server, orders-svc, refunds-svc, shipments-svc, checkout-svc) |
| `go.mod` | Module definition |
| `go.sum` | Dependency lock |
| `Makefile` | Build targets |
| `Dockerfile` | Container build |
| `docker-compose.yml` | Infrastructure + service definitions |
| `.mockery.yaml` | Mock generator config |
| `.gitignore` | Excluded patterns (includes .claude_sessions/, plans/, dist/) |
| `README.md` | Project introduction |
| `CLAUDE.md` | AI coding guidelines |

---

## Key Design Decisions

### 1. Single Binary, Multiple Subcommands
- One compiled binary runs all 4 services
- Simplifies deployment (one artifact to version)
- Easy horizontal scaling (replicate containers)

### 2. Dedicated Task Queues per Service
- Prevents work starvation (checkout queue won't block orders queue)
- Enables independent scaling
- Natural service boundaries

### 3. DDD + Clean Architecture
- Domain layer: pure business logic (no external deps)
- Application layer: use cases + orchestration
- Infrastructure layer: databases, Temporal, external services
- Enables testability (mock everything)

### 4. In-Memory Repositories (No Real DB)
- Simpler demo (no DB setup needed)
- Activities use in-memory store
- State persisted by Temporal (workflows are durable)

### 5. Fake Services for Testing (Checkout)
- Checkout has `fake/` implementations of PaymentGateway, Inventory, etc.
- Allows E2E testing without external service calls
- Production would swap with real implementations

### 6. Monolith + Microservices Duality
- Same code, different deployment
- `server` command: monolith (good for dev/small teams)
- Individual service commands: microservices (production scale)
- Smooth migration path

---

## Notable Patterns

### Dependency Injection
All services receive dependencies via constructor:
```go
func NewOrderService(repo interfaces.OrderRepository, tc temporal.Client) interfaces.OrderService
```
Enables mocking and testing.

### Interface-Based Design
```go
type OrderService interface { CreateOrder(...) }  // In domain/interfaces/
// Implementation in application/services/
```
Allows multiple implementations (fake, real, etc.).

### Activity Naming Convention
Activity methods prefixed with module name:
- `OrderProcessItem` (not just `ProcessItem`)
- `RefundProcessRefund` (not just `ProcessRefund`)
- Prevents registration collisions in Temporal

### OTel Span Wrapping
Every service/repo method opens a span:
```go
ctx, span := otel.StartSpan(ctx, "OrderService.CreateOrder")
defer span.End()
```
Enables detailed tracing and performance analysis.

### Context Threading
Context passed through all layers:
- HTTP handler → service → repository → DB
- Enables timeouts, cancellation, and value passing
- No goroutines in activities (Temporal runs them sequentially)

---

## Common Tasks

### Add a New Service Module
1. Create `modules/{name}/` with DDD structure
2. Define entity, interfaces (service + repository)
3. Implement repository + workflow + service
4. Create handler in `api/{name}_handler.go`
5. Wire in `cmd/{name}_svc.go`
6. Add CLI subcommand in `main.go`
7. Add `run-{name}` target in Makefile

### Deploy to Production
1. Build: `make build`
2. Push binary to registry
3. Deploy 4 containers (orders, refunds, shipments, checkout)
4. Each connects to shared Temporal + PostgreSQL
5. Monitor via Grafana (traces + custom dashboards)

### Debug a Workflow
```bash
temporal workflow describe --workflow-id=order-123
temporal activity list --workflow-id=order-123
# Or view traces in Grafana Tempo by request_id
```

---

## Known Limitations

1. **In-Memory Storage:** Data lost on service restart (use real DB for production)
2. **No Authentication:** All endpoints public (add middleware for prod)
3. **Fake Payment Gateway:** Always succeeds (integrate real payment provider)
4. **Single Temporal Server:** No HA setup (add Temporal cluster for prod)
5. **Monolith Data Contention:** All 4 workers in same process compete for CPU

---

## Future Enhancements

- [ ] Real PostgreSQL implementation for repositories
- [ ] Service mesh (Istio/Linkerd)
- [ ] Message queue (RabbitMQ/Kafka) for event-driven workflows
- [ ] GraphQL gateway over 4 services
- [ ] Database per service (microservices data isolation)
- [ ] Service discovery (Consul/Eureka)
- [ ] Rate limiting & API quotas
- [ ] API authentication (OAuth2/JWT)
- [ ] Circuit breaker for external service calls

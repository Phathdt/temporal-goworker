# System Architecture

## Overview

**temporal-goworker** is a microservices-based workflow orchestration system built on Go, Temporal, and Fiber. The system is deployed as a single binary with multiple independently runnable CLI subcommands, each corresponding to a domain-specific microservice.

## Deployment Models

### Model 1: Monolith (All-in-One)
```bash
go run main.go server
# Listens on :8080
# Runs all Temporal workers internally + HTTP API
```

**Use case:** Development, testing, small deployments.

**Architecture:**
```
HTTP Client (8080)
         ↓
    Fiber App
         ↓
   [4 Service Handlers]
    (orders, refunds, shipments, checkout)
         ↓
   [Temporal Workers]
    (all task queues: order-task-queue, refund-task-queue, etc.)
         ↓
   Temporal Server (7233)
```

---

### Model 2: Microservices (Distributed)
Each service runs independently with its own Temporal worker and task queue:

```bash
# Terminal 1: Orders microservice (port :8081)
go run main.go orders-svc

# Terminal 2: Refunds microservice (port :8082)
go run main.go refunds-svc

# Terminal 3: Shipments microservice (port :8083)
go run main.go shipments-svc

# Terminal 4: Checkout microservice (port :8084)
go run main.go checkout-svc
```

**Use case:** Production deployments with scale and fault isolation.

**Architecture:**
```
┌─────────────────────────────────────────────────────────┐
│                  HTTP Clients                            │
└────────────┬────────────┬──────────────┬────────────┬────┘
             │            │              │            │
      :8081 ↓      :8082 ↓       :8083 ↓      :8084 ↓
    ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐
    │ Orders   │  │ Refunds  │  │Shipments │  │ Checkout │
    │ Service  │  │ Service  │  │ Service  │  │ Service  │
    └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘
         │             │             │             │
    [Worker #1]   [Worker #2]   [Worker #3]   [Worker #4]
    order-task-  refund-task- shipment-task- checkout-task-
       queue       queue       queue          queue
         │             │             │             │
         └─────────────┴─────────────┴─────────────┘
                       ↓
                  Temporal Server (7233)
                  PostgreSQL Backend
```

**Benefits:**
- Independent scaling per service
- Fault isolation: one service crash doesn't affect others
- Dedicated task queues prevent work starvation
- Easier deployment updates (rolling deployments per service)

---

## Core Architecture Pattern: Domain-Driven Design (DDD)

Each module follows a layered DDD structure:

```
modules/{domain}/
├── application/                  # Use cases + DTOs
│   ├── dto/                     # Request/response schemas
│   │   └── {domain}_dto.go
│   └── services/                # Business logic (implements domain interfaces)
│       └── {domain}_service.go
│
├── domain/                       # Core domain logic
│   ├── entities/                # Pure domain objects (no dependencies)
│   │   └── {domain}.go
│   ├── interfaces/              # Contracts for services + repositories
│   │   ├── {domain}_service.go  # Outbound: what service provides
│   │   ├── {domain}_repository.go # Outbound: what DB provides
│   │   └── {domain}_errors.go   # Error types
│   └── errors.go                # Domain-specific errors
│
└── infrastructure/              # External integrations
    ├── repositories/            # Database adapters (implement domain interfaces)
    │   └── {domain}_repository.go
    ├── temporal/                # Workflow + activities
    │   ├── {domain}_workflow.go
    │   └── {domain}_activities.go
    └── fake/                    # Fake implementations for testing (checkout only)
        └── fake_*.go
```

### Module Example: `orders`

**Dependency Flow:**
```
HTTP Handler
    ↓
OrderService (application/services/)
    ↓
OrderRepository (infrastructure/repositories/)
    ↓
In-memory DB + OTel spans
    ↓
OrderWorkflow + Activities (infrastructure/temporal/)
    ↓
Temporal Server
```

---

## Cross-Module Communication

### 1. HTTP Routing
Each service listens on its own port and exposes REST endpoints via Fiber:

| Service | Port | Endpoints |
|---------|------|-----------|
| Orders | :8081 | `POST /api/v1/orders`, `GET /api/v1/orders/:order_id` |
| Refunds | :8082 | `POST /api/v1/orders/:order_id/refund` |
| Shipments | :8083 | `POST /api/v1/orders/:order_id/ship` |
| Checkout | :8084 | `POST /api/v1/checkout`, `POST /api/v1/webhooks/payment`, etc. |

In **monolith mode**, all endpoints are registered on a single Fiber app (port :8080).

### 2. Temporal Workflows
Workflows coordinate work across services via **dedicated task queues**.

**Refund Workflow triggers from Orders service:**
```go
// In refunds_service.go
we, err := r.temporalClient.ExecuteWorkflow(ctx, workflowOptions, 
    refundtemporal.RefundWorkflow, 
    refund,  // data
)
// Task queue: "refund-task-queue" (processed by Refunds worker)
```

### 3. Webhook Integration (Checkout Only)
Checkout service handles external payment webhooks:
- Endpoint: `POST /api/v1/webhooks/payment`
- HMAC-SHA256 signature verification
- Idempotency via Redis/in-memory store
- Signals running CheckoutWorkflows

---

## Data Flow: Order Lifecycle

### Scenario: User places an order

```
1. Client: POST /api/v1/orders
   ↓
2. Orders Service (port :8081)
   - Validates input
   - Creates Order entity
   - Starts OrderWorkflow
   ↓
3. OrderWorkflow (task queue: order-task-queue)
   - Executes OrderProcessItem activity
   - Triggers RefundWorkflow (if needed)
   - Triggers ShipmentWorkflow (if needed)
   ↓
4. Refunds Service (port :8082) [if triggered]
   - RefundWorkflow processes
   - Refund activities execute
   ↓
5. Shipments Service (port :8083) [if triggered]
   - ShipmentWorkflow processes
   - Shipment activities execute
   ↓
6. All workflows complete
```

### Scenario: Payment webhook arrives

```
1. Payment Gateway → POST /api/v1/webhooks/payment
   (Checkout service, port :8084)
   ↓
2. Verify HMAC signature
   ↓
3. Check idempotency key (Redis/in-memory)
   ↓
4. Signal running CheckoutWorkflow
   ↓
5. CheckoutWorkflow receives PaymentReceived signal
   ↓
6. Workflow proceeds to ChargePayment activity
   ↓
7. Success → ConfirmInventory, NotifyWarehouse, SendConfirmEmail
   Failure → ReleaseInventory, error response
```

---

## Temporal Integration

### Task Queues (Dedicated per Service)

| Service | Task Queue | Workers |
|---------|------------|---------|
| Orders | `order-task-queue` | 1 or more in Orders svc |
| Refunds | `refund-task-queue` | 1 or more in Refunds svc |
| Shipments | `shipment-task-queue` | 1 or more in Shipments svc |
| Checkout | `checkout-task-queue` | 1 or more in Checkout svc |

**Monolith mode:** All workers run in a single process.
**Microservices mode:** Each service runs its own worker(s).

### Activity Naming Convention

Activity methods are prefixed with the module name to avoid registration collisions:

```go
// orders/infrastructure/temporal/order_activities.go
func (a *Activities) OrderProcessItem(ctx context.Context, order Order) error { ... }

// refunds/infrastructure/temporal/refund_activities.go
func (a *Activities) RefundProcessRefund(ctx context.Context, refund Refund) error { ... }

// checkout/infrastructure/temporal/checkout_activities.go
func (a *Activities) CheckoutReserveInventory(ctx context.Context, order Order) error { ... }
```

---

## Observability: OpenTelemetry Integration

All services emit traces to Grafana Tempo (port 4317, gRPC).

### Trace Attributes

Each HTTP request is tagged with:
- `request_id`: Unique per request (middleware)
- `service.name`: "temporal-goworker"
- Fiber HTTP attributes (method, path, status, latency)
- Temporal workflow span hierarchy

### Accessing Traces

```bash
# Open Grafana
http://localhost:3000

# Navigate to Explore → Tempo datasource
# Search by: service.name = "temporal-goworker"
# Filter by: request_id, span duration, error status
```

---

## Infrastructure Stack

| Component | Port | Purpose |
|-----------|------|---------|
| Temporal Server | 7233 | Workflow engine |
| Temporal UI | 8088 | Workflow introspection |
| PostgreSQL | 5432 | State persistence |
| Grafana Tempo | 4317 | Trace collection (gRPC) |
| Grafana | 3000 | Dashboards + trace viewer |

**Startup:**
```bash
make infra-up      # Start all infrastructure containers
make infra-down    # Stop and remove
```

**Or with services:**
```bash
make services-up   # Start infra + all 4 microservices
make services-down # Stop all
```

---

## Configuration

### Common CLI Flags (All Services)

```bash
--host string          HTTP server host (default "0.0.0.0")
--port string          HTTP server port (default ":8080" varies per service)
--temporal-host string Temporal server (default "localhost:7233")
--otel-endpoint string OTLP gRPC endpoint (default "localhost:4317")
```

### Checkout-Specific Flags

```bash
--webhook-secret string HMAC secret for payment webhook verification
```

### Example: Start Orders service with custom Temporal host

```bash
go run main.go orders-svc --port :9000 --temporal-host temporal.prod:7233
```

---

## Module Dependencies

```
orders/
  ├─ depends on: temporal client (core)
  └─ triggers: refunds + shipments workflows

refunds/
  ├─ depends on: temporal client
  └─ triggered by: orders workflow

shipments/
  ├─ depends on: temporal client
  └─ triggered by: orders workflow

checkout/
  ├─ depends on: temporal client + external payment gateway
  ├─ integrates: webhook handler (payment gateway → signal)
  └─ standalone workflow
```

---

## Error Handling & Resilience

### Activity Retry Policy

```go
workflow.ActivityOptions{
    StartToCloseTimeout:    30 * time.Second,
    ScheduleToCloseTimeout: 2 * time.Hour,
    RetryPolicy: &temporal.RetryPolicy{
        MaximumAttempts:    10,
        InitialInterval:    5 * time.Second,
        BackoffCoefficient: 2.0,
        MaximumInterval:    5 * time.Minute,
    },
}
```

### Webhook Idempotency

Checkout service uses idempotency keys to prevent duplicate processing:
- Key format: `webhook:payment:{transaction_id}`
- TTL: 24 hours
- Prevents double-charge if payment gateway retries webhook

### Application Errors

Domain-specific errors allow workflows to handle expected failures:
```go
temporal.NewApplicationError("message", "ERROR_TYPE")
// Workflow can catch and compensate
```

---

## Deployment Considerations

### Scaling

**Monolith:**
- Horizontal: Deploy multiple instances, load-balance to port :8080
- All task queues handled by each instance

**Microservices:**
- Each service scaled independently based on workload
- Orders service: high request volume → more instances/workers
- Refunds service: lower volume → fewer instances

### Rolling Deployments

**Microservices mode enables true rolling updates:**
1. Drain Orders service (stop accepting new workflows)
2. Deploy new Orders service version
3. Repeat for Refunds, Shipments, Checkout

In-flight workflows continue on existing workers.

### Failover

- If Orders service crashes: Temporal preserves workflow state
- New Orders instance picks up work from "order-task-queue"
- No data loss; workflows resume from last checkpoint

---

## Future Enhancements

1. **Service mesh (Istio/Linkerd):** Automatic retries, circuit breaking
2. **Message queue (RabbitMQ/Kafka):** For event-driven cross-service communication
3. **GraphQL gateway:** Unified API over 4 services
4. **Database per service:** Break monolithic PostgreSQL into service-specific DBs
5. **Service discovery (Consul/Eureka):** Dynamic service registration
6. **Rate limiting & quotas:** Per-service QoS enforcement

---

## References

- **Temporal SDK:** https://github.com/temporalio/sdk-go
- **DDD Patterns:** https://martinfowler.com/bliki/DomainDrivenDesign.html
- **Fiber Framework:** https://gofiber.io
- **OpenTelemetry:** https://opentelemetry.io

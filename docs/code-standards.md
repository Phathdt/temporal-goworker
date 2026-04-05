# Code Standards & Codebase Structure

## Project Overview

**temporal-goworker** is a Go service demonstrating Temporal workflow orchestration with clean Domain-Driven Design (DDD) architecture. The system can run as either a monolith or distributed microservices.

**Key Stack:**
- Language: Go 1.26+
- Frameworks: Temporal SDK, Fiber (HTTP), OpenTelemetry (tracing)
- Database: PostgreSQL (persistence)
- Architecture: DDD + Clean Architecture layers

---

## Directory Structure

```
tempora-goworker/
├── api/                          # HTTP handlers (split per service in microservices mode)
│   ├── handler.go               # Monolith: all routes
│   ├── orders_handler.go        # Orders service endpoints
│   ├── refunds_handler.go       # Refunds service endpoints
│   ├── shipments_handler.go     # Shipments service endpoints
│   ├── checkout_handler.go      # Checkout service endpoints
│   └── webhook_handler.go       # Webhook handlers (checkout)
│
├── cmd/                          # CLI commands (one per service + monolith)
│   ├── server.go                # Monolith: runs all workers
│   ├── orders_svc.go            # Orders microservice entrypoint
│   ├── refunds_svc.go           # Refunds microservice entrypoint
│   ├── shipments_svc.go         # Shipments microservice entrypoint
│   └── checkout_svc.go          # Checkout microservice entrypoint
│
├── modules/                      # Domain modules (DDD)
│   ├── orders/
│   │   ├── application/
│   │   │   ├── dto/
│   │   │   │   └── order_dto.go
│   │   │   └── services/
│   │   │       └── order_service.go
│   │   ├── domain/
│   │   │   ├── entities/
│   │   │   │   └── order.go
│   │   │   ├── interfaces/
│   │   │   │   ├── order_service.go
│   │   │   │   ├── order_repository.go
│   │   │   │   └── mocks/
│   │   │   │       ├── mock_order_service.go
│   │   │   │       └── mock_order_repository.go
│   │   │   └── errors.go
│   │   └── infrastructure/
│   │       ├── repositories/
│   │       │   └── order_repository.go
│   │       └── temporal/
│   │           ├── order_workflow.go
│   │           └── order_activities.go
│   │
│   ├── refunds/   (same structure as orders)
│   ├── shipments/ (same structure as orders)
│   │
│   └── checkout/
│       ├── application/
│       │   ├── dto/
│       │   │   └── checkout_dto.go
│       │   └── services/
│       │       └── checkout_service.go
│       ├── domain/
│       │   ├── entities/
│       │   │   └── checkout.go
│       │   ├── interfaces/
│       │   │   ├── checkout_service.go
│       │   │   ├── idempotency_store.go
│       │   │   ├── inventory_service.go
│       │   │   ├── payment_gateway.go
│       │   │   ├── warehouse_service.go
│       │   │   ├── notifier.go
│       │   │   └── mocks/
│       │   └── errors.go
│       └── infrastructure/
│           ├── repositories/
│           │   └── checkout_repository.go
│           ├── temporal/
│           │   ├── checkout_workflow.go
│           │   └── checkout_activities.go
│           └── fake/
│               ├── fake_inventory_service.go
│               ├── fake_payment_gateway.go
│               ├── fake_warehouse_service.go
│               ├── fake_notifier.go
│               └── fake_idempotency_store.go
│
├── pkg/                          # Shared utilities (no domain logic)
│   ├── config/
│   │   ├── config.go            # ServiceConfig struct
│   │   └── cli_flags.go         # CLI flag definitions
│   ├── logger/
│   │   ├── logger.go            # Structured logging interface
│   │   └── temporal_adapter.go  # Temporal logger bridge
│   ├── otel/
│   │   └── span.go              # OTel span helpers
│   ├── temporal/
│   │   ├── client.go            # Shared Temporal client interface
│   │   └── mocks/
│   │       └── mock_client.go   # Mock for testing
│   ├── tracing/
│   │   └── tracing.go           # OpenTelemetry setup
│   └── validator/
│       └── validator.go         # Input validation (wrapper around go-playground)
│
├── middleware/                   # HTTP middleware
│   ├── request_id.go            # Unique request ID generation
│   ├── request_logger.go        # HTTP request logging
│   └── json_response_wrapper.go # Response envelope
│
├── config/                       # Infrastructure config files
│   ├── docker-compose.yml       # All services definition
│   ├── Dockerfile              # Multi-stage build
│   ├── grafana/
│   │   └── provisioning/
│   │       └── datasources/
│   │           └── tempo.yaml   # Grafana Tempo datasource
│   └── tempo.yaml              # Tempo OTLP config
│
├── scripts/                      # Testing & demo scripts
│   ├── 01_start_checkout.sh
│   ├── 02_get_checkout_status.sh
│   ├── 03_send_payment_webhook.sh
│   ├── 04_signal_delivery.sh
│   └── 05_full_flow.sh
│
├── main.go                      # CLI app definition
├── Makefile                     # Build targets
├── go.mod                       # Go module definition
├── go.sum                       # Dependency lock
├── Dockerfile                   # Container build
├── docker-compose.yml           # Infrastructure stack
├── .gitignore                   # Git exclusions
├── .mockery.yaml               # Mockery config
├── CLAUDE.md                   # AI coding guidelines
└── README.md                   # Project introduction
```

---

## DDD Layer Pattern (Per Module)

### 1. Domain Layer (`domain/`)

**Purpose:** Core business logic, pure and dependency-free.

**Visibility:** Only package-internal structs are exported to application/infrastructure layers via interfaces.

#### `entities/`
Contains immutable business objects:

```go
// modules/orders/domain/entities/order.go
package entities

type Order struct {
    ID        string
    UserID    string
    ProductID string
    Amount    int64
    Status    string
    CreatedAt time.Time
}

// All fields should be immutable or validated
```

**Rules:**
- No external dependencies (no temporal, no DB)
- Struct validation in constructors
- Business logic only (no persistence)

#### `interfaces/`
Contracts that domain logic depends on:

```go
// modules/orders/domain/interfaces/order_service.go
package interfaces

type OrderService interface {
    CreateOrder(ctx context.Context, orderID, userID, productID string, amount int64) (client.WorkflowRun, error)
    GetOrder(ctx context.Context, orderID string) (*OrderResult, error)
}

// modules/orders/domain/interfaces/order_repository.go
package interfaces

type OrderRepository interface {
    Save(ctx context.Context, order *entities.Order) error
    FindByID(ctx context.Context, orderID string) (*entities.Order, error)
}
```

**Rules:**
- Interfaces only (no concrete structs)
- Represent capabilities the domain needs
- Implementation lives in `infrastructure/`

#### `errors.go`
Domain-specific error types:

```go
// modules/orders/domain/errors.go
package domain

type ValidationError struct {
    Message string
}

type NotFoundError struct {
    ResourceID string
}

// Helper to wrap as Temporal application error
func NewApplicationError(msg, errType string) error {
    return temporal.NewApplicationError(msg, errType)
}
```

---

### 2. Application Layer (`application/`)

**Purpose:** Use cases and DTOs. Orchestrates domain + infrastructure.

#### `dto/`
HTTP request/response schemas:

```go
// modules/orders/application/dto/order_dto.go
package dto

import "github.com/go-playground/validator/v10"

type CreateOrderRequest struct {
    OrderID   string `json:"order_id" validate:"required,min=1"`
    UserID    string `json:"user_id" validate:"required"`
    ProductID string `json:"product_id" validate:"required"`
    Amount    int64  `json:"amount" validate:"required,gt=0"`
}

type OrderResult struct {
    OrderID    string    `json:"order_id"`
    Status     string    `json:"status"`
    CreatedAt  time.Time `json:"created_at"`
}
```

**Rules:**
- Separate from domain entities (never expose entities directly)
- Include validation tags
- Use CamelCase for JSON fields
- No business logic (mapping only)

#### `services/`
Business logic implementations:

```go
// modules/orders/application/services/order_service.go
package services

import (
    "context"
    "temporal-goworker/modules/orders/domain/entities"
    "temporal-goworker/modules/orders/domain/interfaces"
    "temporal-goworker/pkg/otel"
)

type orderService struct {
    repo           interfaces.OrderRepository
    temporalClient temporal.Client
    log            logger.Logger
}

// Constructor returns interface (not struct)
func NewOrderService(
    repo interfaces.OrderRepository,
    tc temporal.Client,
    log logger.Logger,
) interfaces.OrderService {
    return &orderService{
        repo:           repo,
        temporalClient: tc,
        log:            log,
    }
}

func (s *orderService) CreateOrder(
    ctx context.Context,
    orderID, userID, productID string,
    amount int64,
) (client.WorkflowRun, error) {
    ctx, span := otel.StartSpan(ctx, "OrderService.CreateOrder")
    defer span.End()

    // Validate
    order := &entities.Order{
        ID:        orderID,
        UserID:    userID,
        ProductID: productID,
        Amount:    amount,
        Status:    "pending",
        CreatedAt: time.Now(),
    }

    // Save to DB
    if err := s.repo.Save(ctx, order); err != nil {
        s.log.Error("failed to save order", "order_id", orderID, "error", err)
        return nil, err
    }

    // Start workflow
    we, err := s.temporalClient.ExecuteWorkflow(
        ctx,
        client.StartWorkflowOptions{
            ID:        "order-" + orderID,
            TaskQueue: "order-task-queue",
        },
        OrderWorkflow,
        order,
    )
    if err != nil {
        return nil, err
    }

    return we, nil
}
```

**Rules:**
- Struct name is unexported (`orderService` not `OrderService`)
- Constructor returns interface (allows mocking)
- All methods must open OTel spans
- Logging at key decision points
- No HTTP framework knowledge (context.Context only)

---

### 3. Infrastructure Layer (`infrastructure/`)

**Purpose:** External integrations (database, Temporal, fake services for testing).

#### `repositories/`
Database adapters:

```go
// modules/orders/infrastructure/repositories/order_repository.go
package repositories

import (
    "context"
    "sync"
    "temporal-goworker/modules/orders/domain/entities"
    "temporal-goworker/modules/orders/domain/interfaces"
    "temporal-goworker/pkg/otel"
)

type orderRepository struct {
    mu    sync.RWMutex
    store map[string]*entities.Order
}

func NewOrderRepository() interfaces.OrderRepository {
    return &orderRepository{
        store: make(map[string]*entities.Order),
    }
}

func (r *orderRepository) Save(ctx context.Context, order *entities.Order) error {
    ctx, span := otel.StartSpan(ctx, "OrderRepository.Save")
    defer span.End()

    r.mu.Lock()
    defer r.mu.Unlock()

    r.store[order.ID] = order
    return nil
}

func (r *orderRepository) FindByID(ctx context.Context, orderID string) (*entities.Order, error) {
    ctx, span := otel.StartSpan(ctx, "OrderRepository.FindByID")
    defer span.End()

    r.mu.RLock()
    defer r.mu.RUnlock()

    order, ok := r.store[orderID]
    if !ok {
        return nil, domain.NewNotFoundError(orderID)
    }
    return order, nil
}
```

**Rules:**
- Implements domain interfaces
- Unexported struct name (`orderRepository`)
- Public constructor returns interface
- Every method opens an OTel span
- No business logic (CRUD only)

#### `temporal/`
Workflows and activities:

```go
// modules/orders/infrastructure/temporal/order_workflow.go
package temporal

import (
    "time"
    "go.temporal.io/sdk/workflow"
    "temporal-goworker/modules/orders/domain/entities"
)

const TaskQueue = "order-task-queue"

func OrderWorkflow(ctx workflow.Context, order *entities.Order) error {
    // Execute activity with retry policy
    opts := workflow.ActivityOptions{
        StartToCloseTimeout:    30 * time.Second,
        ScheduleToCloseTimeout: 2 * time.Hour,
        RetryPolicy: &temporal.RetryPolicy{
            MaximumAttempts:    10,
            InitialInterval:    5 * time.Second,
            BackoffCoefficient: 2.0,
            MaximumInterval:    5 * time.Minute,
        },
    }
    processCtx := workflow.WithActivityOptions(ctx, opts)

    var result string
    if err := workflow.ExecuteActivity(processCtx, "OrderProcessItem", order).Get(ctx, &result); err != nil {
        return err
    }

    return nil
}

// modules/orders/infrastructure/temporal/order_activities.go
package temporal

import (
    "context"
    "temporal-goworker/modules/orders/domain/entities"
    "temporal-goworker/pkg/logger"
)

type Activities struct {
    Log logger.Logger
}

// Activity method names MUST be prefixed with module name to avoid collisions
func (a *Activities) OrderProcessItem(ctx context.Context, order *entities.Order) (string, error) {
    a.Log.Info("processing order", "order_id", order.ID)
    // Business logic here
    return "processed", nil
}
```

**Rules:**
- Workflow functions are exported (required by Temporal SDK)
- Activity method names prefixed with module name: `OrderProcessItem`, `RefundProcessRefund`, `CheckoutReserveInventory`
- TaskQueue constant per module
- Activities receive only primitives + entities (no HTTP context)

#### `fake/` (Checkout only)
Fake implementations for testing without external services:

```go
// modules/checkout/infrastructure/fake/fake_payment_gateway.go
package fake

import (
    "context"
    "temporal-goworker/modules/checkout/domain/interfaces"
)

type fakePaymentGateway struct {
    // implements interfaces.PaymentGateway
}

func NewFakePaymentGateway(log logger.Logger) interfaces.PaymentGateway {
    return &fakePaymentGateway{}
}

func (f *fakePaymentGateway) Charge(ctx context.Context, req ChargeRequest) error {
    // Always succeeds in tests
    return nil
}
```

---

## HTTP Handler Pattern

### Handler Registration

```go
// api/handler.go (monolith)
type Handler struct {
    orders    ordersinterfaces.OrderService
    refunds   refundsinterfaces.RefundService
    // ... other services
}

func NewHandler(...) *Handler { ... }

func (h *Handler) RegisterRoutes(app *fiber.App) {
    v1 := app.Group("/api/v1")
    v1.Post("/orders", h.createOrder)
    v1.Get("/orders/:order_id", h.getOrder)
    // ... other routes
}
```

### Per-Service Handlers (Microservices)

```go
// api/orders_handler.go
type OrdersHandler struct {
    orders ordersinterfaces.OrderService
}

func NewOrdersHandler(log logger.Logger, orders ordersinterfaces.OrderService) *OrdersHandler {
    return &OrdersHandler{orders: orders}
}

func (h *OrdersHandler) RegisterRoutes(app *fiber.App) {
    v1 := app.Group("/api/v1")
    v1.Post("/orders", h.createOrder)
    v1.Get("/orders/:order_id", h.getOrder)
}
```

**Rules:**
- All handlers defer to service layer
- No business logic (orchestration only)
- HTTP status codes mapped clearly
- OTel span tagging via middleware

---

## Shared Packages (`pkg/`)

### `pkg/config/`
Centralized configuration:

```go
// pkg/config/config.go
type ServiceConfig struct {
    ServiceName   string
    Host          string
    Port          string
    TemporalHost  string
    OTelEndpoint  string
    WebhookSecret string
}

func FromCLI(c *urfavecli.Context, serviceName string) *ServiceConfig {
    return &ServiceConfig{
        ServiceName:  serviceName,
        Host:         c.String("host"),
        Port:         c.String("port"),
        TemporalHost: c.String("temporal-host"),
        OTelEndpoint: c.String("otel-endpoint"),
    }
}
```

### `pkg/logger/`
Structured logging interface:

```go
type Logger interface {
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
}
```

### `pkg/temporal/`
Shared Temporal client interface:

```go
type Client interface {
    ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
    DescribeWorkflowExecution(ctx context.Context, workflowID, runID string) (*DescribeWorkflowExecutionResponse, error)
    SignalWorkflow(ctx context.Context, workflowID, runID, signalName string, arg interface{}) error
}
```

### `pkg/otel/`
OpenTelemetry helper:

```go
func StartSpan(ctx context.Context, name string) (context.Context, trace.Span) {
    return tracer.Start(ctx, name)
}
```

---

## Naming Conventions

### Files
- Go files: `snake_case.go` (e.g., `order_service.go`, `order_repository.go`)
- Config files: descriptive names (e.g., `docker-compose.yml`, `temporal.yaml`)

### Structs & Interfaces
- **Exported (public):** `PascalCase` (e.g., `Order`, `OrderService`)
- **Unexported (private):** `camelCase` (e.g., `orderService`, `orderRepository`)

### Functions/Methods
- **Exported:** `PascalCase` (e.g., `CreateOrder`, `FindByID`)
- **Unexported:** `camelCase` (e.g., `validateOrder`, `insertDB`)

### Interfaces
- Add suffix `-er` or `-Service` for clarity (e.g., `OrderRepository`, `OrderService`)

### Constants
- Task queues: `{module}-task-queue` (e.g., `order-task-queue`, `refund-task-queue`)
- API prefix: `/api/v1/`

---

## Testing Standards

### Unit Tests
- File naming: `{subject}_test.go`
- Location: Same package as code under test
- Mocks: Generated via `mockery` and stored in `domain/interfaces/mocks/`
- Coverage target: 90% for services + repositories (workflows/activities excluded)

```bash
make test           # Run all tests
make test-coverage  # Generate coverage report (must be >= 90%)
make mock           # Regenerate mocks via mockery
```

### Test Pattern

```go
// modules/orders/application/services/order_service_test.go
package services_test

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "temporal-goworker/modules/orders/domain/interfaces/mocks"
    "temporal-goworker/modules/orders/application/services"
)

func TestOrderService_CreateOrder(t *testing.T) {
    mockRepo := mocks.NewMockOrderRepository(t)
    mockTemporal := mocks.NewMockTemporalClient(t)
    
    // Expectations
    mockRepo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil)
    mockTemporal.EXPECT().ExecuteWorkflow(...).Return(mockRun, nil)

    service := services.NewOrderService(mockRepo, mockTemporal, logger)
    
    // Test
    we, err := service.CreateOrder(context.Background(), "order1", "user1", "prod1", 1000)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, we)
}
```

---

## Error Handling

### Error Types

```go
// Domain-specific (in domain/errors.go)
type ValidationError struct { Message string }
type NotFoundError struct { ResourceID string }

// Application (application/errors.go)
type ServiceError struct { Code string; Message string }

// Temporal-specific
temporal.NewApplicationError("message", "ERROR_TYPE")
```

### Error Propagation

```go
// Do NOT swallow errors
if err := s.repo.Save(ctx, order); err != nil {
    s.log.Error("failed to save", "error", err)
    return nil, err  // Propagate
}

// Wrap with context
if err != nil {
    return nil, fmt.Errorf("create order: %w", err)
}
```

---

## Logging Standards

### Structured Logging
Always use key-value pairs:

```go
s.log.Info("order created", "order_id", order.ID, "user_id", order.UserID)
s.log.Error("failed to charge payment", "transaction_id", txID, "error", err)
s.log.Warn("inventory low", "product_id", prodID, "remaining", qty)
```

### Log Levels
- `Info`: Normal operations (request received, task started)
- `Warn`: Unexpected but handled (retry, fallback)
- `Error`: Failed operation (must be investigated)

---

## Makefile Targets

```bash
make run                # Monolith mode (port :8080)
make run-orders         # Orders service (port :8081)
make run-refunds        # Refunds service (port :8082)
make run-shipments      # Shipments service (port :8083)
make run-checkout       # Checkout service (port :8084)

make build              # Build binary → dist/temporal-goworker
make build-all          # Build single binary with all subcommands
make clean              # Remove dist/

make test               # Run all tests
make test-coverage      # Generate coverage report (>= 90%)
make mock               # Regenerate mocks via mockery

make fmt                # Format code with gofmt
make lint               # Lint with golangci-lint

make infra-up           # Start Docker infrastructure
make infra-down         # Stop Docker infrastructure
make services-up        # Start infrastructure + all 4 microservices
make services-down      # Stop all services
```

---

## Best Practices

### 1. Dependency Injection
- All dependencies passed via constructor
- Services depend on interfaces, not concrete types
- Enables mocking and testing

### 2. Single Responsibility
- Repository: CRUD operations only
- Service: Business logic + orchestration
- Handler: HTTP routing + response mapping
- Workflow: Long-running state management

### 3. Context Usage
- Pass context through all layers
- Use context timeouts for external calls
- Attach values sparingly (use domain objects instead)

### 4. Concurrency
- Use `sync.RWMutex` for in-memory repositories
- Temporal handles workflow concurrency
- No goroutines in activities (Temporal runs them sequentially)

### 5. Configuration
- All runtime config via CLI flags or environment variables
- No hardcoded values (except defaults)
- Service name injection for tracing

---

## Adding a New Module

1. Create `modules/{name}/` with DDD structure
2. Define entity in `domain/entities/`
3. Define interfaces in `domain/interfaces/`
4. Implement repository in `infrastructure/repositories/`
5. Implement workflow + activities in `infrastructure/temporal/`
6. Implement service in `application/services/`
7. Create handler in `api/{name}_handler.go`
8. Wire in `main.go`:
   - Create service instance
   - Register Temporal worker
   - Register HTTP routes
9. Add CLI subcommand in `main.go`
10. Update `Makefile` with `run-{name}` target

---

## Useful Commands

```bash
# Development
go run main.go server              # Monolith
go run main.go orders-svc          # Single service

# Testing
go test ./modules/orders/...       # Test one module
go test ./...                       # All tests

# Building
go build -o dist/temporal-goworker .

# Docker
docker build -t temporal-goworker .
docker run -p 8080:8080 temporal-goworker server

# Temporal
temporal operator namespace list
temporal workflow list
temporal workflow describe --workflow-id=order-123
```

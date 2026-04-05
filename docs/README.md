# Documentation Quick Reference

**Project:** temporal-goworker
**Updated:** 2026-04-05
**Status:** Complete

---

## Documentation Files

### Core Documentation (New)

1. **docs/system-architecture.md** (428 lines)
   - **Audience:** Architects, DevOps engineers
   - **Purpose:** Understanding deployment models, service topology, data flows
   - **Key Sections:** Monolith vs Microservices, DDD pattern, Temporal integration, scaling
   - **Use When:** Planning deployments, understanding cross-service communication, debugging architecture issues

2. **docs/code-standards.md** (828 lines)
   - **Audience:** Developers
   - **Purpose:** Implementation guidance, code patterns, best practices
   - **Key Sections:** DDD layers, module structure, HTTP handlers, naming conventions, testing standards
   - **Use When:** Writing new modules, understanding layer patterns, implementing features, code review

3. **docs/codebase-summary.md** (618 lines)
   - **Audience:** All team members
   - **Purpose:** Overview of entire codebase, inventory of files, modules, and capabilities
   - **Key Sections:** Project stats, module breakdown, service specifications, technologies, commands
   - **Use When:** Onboarding new developers, understanding what exists, finding where to make changes

4. **docs/project-overview-pdr.md** (780 lines)
   - **Audience:** Product managers, stakeholders, architects
   - **Purpose:** Project goals, requirements, roadmap, success metrics
   - **Key Sections:** Service specs, non-functional requirements, acceptance criteria, future roadmap, risks
   - **Use When:** Planning features, understanding project goals, assessing progress, risk management

### Supporting Documentation (Existing)

5. **docs/flow.md** (331 lines)
   - Vietnamese checkout workflow specification
   - Detailed payment flow with edge cases
   - Temporal patterns for long-running workflows

---

## Quick Navigation

### I need to understand...

**The deployment models**
→ docs/system-architecture.md → "Deployment Models" section

**How services communicate**
→ docs/system-architecture.md → "Cross-Module Communication" section

**The DDD architecture pattern**
→ docs/code-standards.md → "DDD Layer Pattern" section

**Where files are located**
→ docs/code-standards.md → "Directory Structure" section

**API endpoints**
→ docs/project-overview-pdr.md → "Service Specifications" section

**How to add a new service module**
→ docs/code-standards.md → "Adding a New Module" section

**Makefile targets and commands**
→ docs/code-standards.md → "Makefile Targets" section
→ docs/project-overview-pdr.md → "Appendix: Command Reference"

**Testing standards**
→ docs/code-standards.md → "Testing Standards" section

**The checkout workflow**
→ docs/project-overview-pdr.md → "Service 4: Checkout" section
→ docs/flow.md → (Vietnamese specification with edge cases)

**Task queues and Temporal setup**
→ docs/system-architecture.md → "Temporal Integration" section

**Infrastructure stack**
→ docs/system-architecture.md → "Infrastructure Stack" section

**Future enhancements**
→ docs/project-overview-pdr.md → "Future Enhancements (Roadmap)" section

**Success metrics and risks**
→ docs/project-overview-pdr.md → "Success Metrics" and "Risk Assessment" sections

---

## Service Quick Reference

| Service   | Port  | Task Queue          | Handler                  | Module             |
| --------- | ----- | ------------------- | ------------------------ | ------------------ |
| Orders    | :8081 | order-task-queue    | api/orders_handler.go    | modules/orders/    |
| Refunds   | :8082 | refund-task-queue   | api/refunds_handler.go   | modules/refunds/   |
| Shipments | :8083 | shipment-task-queue | api/shipments_handler.go | modules/shipments/ |
| Checkout  | :8084 | checkout-task-queue | api/checkout_handler.go  | modules/checkout/  |
| Monolith  | :8080 | All 4 queues        | api/handler.go           | N/A                |

---

## Deployment Modes Quick Reference

### Development Mode (Monolith)

```bash
go run main.go server      # or: make run
# Listens on :8080
# All 4 workers in single process
# Good for: local development, testing
```

### Production Mode (Microservices)

```bash
go run main.go orders-svc      # or: make run-orders
go run main.go refunds-svc     # or: make run-refunds
go run main.go shipments-svc   # or: make run-shipments
go run main.go checkout-svc    # or: make run-checkout
# Ports: 8081-8084
# Each with dedicated Temporal worker
# Good for: production, independent scaling
```

### With Infrastructure

```bash
make infra-up              # Start Temporal, PostgreSQL, Grafana
make services-up           # Infrastructure + all 4 microservices
make services-down         # Stop all
```

---

## Common Documentation Lookups

### Endpoints

```
Orders:    POST /api/v1/orders, GET /api/v1/orders/:order_id
Refunds:   POST /api/v1/orders/:order_id/refund
Shipments: POST /api/v1/orders/:order_id/ship
Checkout:  POST /api/v1/checkout, GET /api/v1/checkout/:order_id
           POST /api/v1/checkout/:order_id/deliver
           POST /api/v1/webhooks/payment
```

→ See project-overview-pdr.md for full endpoint specifications

### Workflows

```
orders:    OrderWorkflow (activity: OrderProcessItem)
refunds:   RefundWorkflow (activity: RefundProcessRefund)
shipments: ShipmentWorkflow (activity: ShipmentProcessShipment)
checkout:  CheckoutWorkflow (activities: Reserve, Charge, Confirm, Notify, Email, Review)
```

→ See codebase-summary.md for workflow details

### Configuration

```
--host string          (default: 0.0.0.0)
--port string          (default: varies per service)
--temporal-host string (default: localhost:7233)
--otel-endpoint string (default: localhost:4317)
--webhook-secret string (checkout-svc only)
```

→ See code-standards.md for configuration details

### Task Queues

```
order-task-queue      (handled by orders-svc or server)
refund-task-queue     (handled by refunds-svc or server)
shipment-task-queue   (handled by shipments-svc or server)
checkout-task-queue   (handled by checkout-svc or server)
```

→ See system-architecture.md for task queue details

---

## Document Dependencies

```
project-overview-pdr.md ← codebase-summary.md ← system-architecture.md ← code-standards.md
       (Executive)             (Inventory)           (Architecture)         (Implementation)
```

**Suggested Reading Order:**

1. Start here: codebase-summary.md (5 min read) - Get oriented
2. Then: system-architecture.md (10 min read) - Understand design
3. Deep dive: code-standards.md (30 min read) - Learn patterns
4. Reference: project-overview-pdr.md (as needed) - Look up specs

---

## Key Concepts

**Monolith vs Microservices:**

- Monolith: All services in one process (`:8080`)
- Microservices: Each service independent (`:8081-8084`)
- Both modes use same code, different deployment

**Domain-Driven Design (DDD):**

- Domain layer: Pure business logic (entities, interfaces, errors)
- Application layer: Use cases and DTOs
- Infrastructure layer: Databases, Temporal, external services

**Task Queues:**

- Each service has dedicated task queue
- Prevents work starvation (checkout queue won't block orders queue)
- Enables independent scaling

**Activity Naming:**

- Prefixed with module name: `OrderProcessItem`, `RefundProcessRefund`, `CheckoutReserveInventory`
- Prevents registration collisions in Temporal

**Dependency Injection:**

- All services receive dependencies via constructor
- Constructors return interfaces (not structs)
- Enables mocking and testing

---

## Important Files

**Configuration:**

- pkg/config/config.go - ServiceConfig struct
- pkg/config/cli_flags.go - CLI flag definitions

**Shared Interfaces:**

- pkg/temporal/client.go - Temporal client interface
- pkg/logger/logger.go - Logging interface
- pkg/validator/validator.go - Input validation

**Main Entry:**

- main.go - CLI app with 5 subcommands

**Infrastructure:**

- docker-compose.yml - All services + Temporal + PostgreSQL + Grafana

---

## Report Location

Complete documentation update report:

- `/Users/phathdt/Documents/Dev/tempora-goworker/plans/reports/docs-manager-260405-2228-microservices-split.md`

This report contains:

- Summary of all documentation created
- Quality assurance checklist
- Documentation statistics
- Coverage metrics
- Recommendations for next steps

---

## Status: READY FOR TEAM REVIEW

All documentation has been verified against the codebase implementation.
Examples are accurate. Cross-references are validated.

Next steps:

1. Team review of architecture and code standards
2. Feedback collection
3. Address any gaps or corrections needed

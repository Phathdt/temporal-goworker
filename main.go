package main

import (
	"context"

	"temporal-goworker/api"
	"temporal-goworker/middleware"
	checkoutsvc "temporal-goworker/modules/checkout/application/services"
	checkoutfake "temporal-goworker/modules/checkout/infrastructure/fake"
	checkoutrepo "temporal-goworker/modules/checkout/infrastructure/repositories"
	checkouttemporal "temporal-goworker/modules/checkout/infrastructure/temporal"
	orderssvc "temporal-goworker/modules/orders/application/services"
	ordersrepo "temporal-goworker/modules/orders/infrastructure/repositories"
	orderstemporal "temporal-goworker/modules/orders/infrastructure/temporal"
	refundssvc "temporal-goworker/modules/refunds/application/services"
	refundsrepo "temporal-goworker/modules/refunds/infrastructure/repositories"
	refundstemporal "temporal-goworker/modules/refunds/infrastructure/temporal"
	shipmentssvc "temporal-goworker/modules/shipments/application/services"
	shipmentsrepo "temporal-goworker/modules/shipments/infrastructure/repositories"
	shipmentstemporal "temporal-goworker/modules/shipments/infrastructure/temporal"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/tracing"

	otelfiber "github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	"go.temporal.io/sdk/client"
	temporalotel "go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

func main() {
	ctx := context.Background()

	log := logger.New("text", "info")

	// Initialize OpenTelemetry tracing
	shutdownTracing, err := tracing.Init(ctx, "temporal-goworker", "localhost:4317")
	if err != nil {
		log.Fatal("failed to initialize tracing", "error", err)
	}
	defer shutdownTracing(ctx) //nolint:errcheck

	// Create Temporal tracing interceptor
	tracingInterceptor, err := temporalotel.NewTracingInterceptor(temporalotel.TracerOptions{})
	if err != nil {
		log.Fatal("failed to create tracing interceptor", "error", err)
	}

	// Connect to Temporal server
	c, err := client.Dial(client.Options{
		HostPort:     "localhost:7233",
		Logger:       logger.NewTemporalAdapter(log),
		Interceptors: []interceptor.ClientInterceptor{tracingInterceptor},
	})
	if err != nil {
		log.Fatal("failed to connect to Temporal", "error", err)
	}
	defer c.Close()

	// Start worker in background goroutine
	w := worker.New(c, orderstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(orderstemporal.OrderWorkflow)
	w.RegisterWorkflow(refundstemporal.RefundWorkflow)
	w.RegisterWorkflow(shipmentstemporal.ShipmentWorkflow)
	w.RegisterActivity(orderstemporal.ValidatePayment)
	w.RegisterActivity(orderstemporal.ReserveInventory)
	w.RegisterActivity(orderstemporal.ChargePayment)
	w.RegisterActivity(orderstemporal.ReleaseInventory)
	w.RegisterActivity(orderstemporal.SendConfirmation)
	w.RegisterActivity(refundstemporal.ValidateRefund)
	w.RegisterActivity(refundstemporal.ProcessRefund)
	w.RegisterActivity(refundstemporal.NotifyRefund)
	w.RegisterActivity(shipmentstemporal.PreparePackage)
	w.RegisterActivity(shipmentstemporal.DispatchCourier)
	w.RegisterActivity(shipmentstemporal.SendTrackingInfo)

	// Register checkout workflow and activities
	checkoutActs := &checkouttemporal.Activities{
		Inventory: checkoutfake.NewFakeInventoryService(log),
		Payment:   checkoutfake.NewFakePaymentGateway(log),
		Warehouse: checkoutfake.NewFakeWarehouseService(log),
		Notifier:  checkoutfake.NewFakeNotifier(log),
		Log:       log,
	}
	// Checkout runs on its own task queue to keep concerns separated
	checkoutWorker := worker.New(c, checkouttemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	checkoutWorker.RegisterWorkflow(checkouttemporal.CheckoutWorkflow)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutReserveInventory)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutReleaseInventory)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutChargePayment)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutConfirmInventory)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutNotifyWarehouse)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutSendConfirmEmail)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutSendTimeoutEmail)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutSendReviewRequest)
	checkoutWorker.RegisterActivity(checkoutActs.CheckoutAlertOps)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start worker", "error", err)
		}
	}()
	defer w.Stop()

	go func() {
		if err := checkoutWorker.Start(); err != nil {
			log.Fatal("failed to start checkout worker", "error", err)
		}
	}()
	defer checkoutWorker.Stop()

	// Wire repositories and services
	orderSvc := orderssvc.NewOrderService(ordersrepo.NewOrderRepository(), c)
	refundSvc := refundssvc.NewRefundService(refundsrepo.NewRefundRepository(), c)
	shipmentSvc := shipmentssvc.NewShipmentService(shipmentsrepo.NewShipmentRepository(), c)
	checkoutSvc := checkoutsvc.NewCheckoutService(checkoutrepo.NewCheckoutRepository(), c)
	idempotencyStore := checkoutfake.NewFakeIdempotencyStore()

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))
	h := api.NewHandler(log, orderSvc, refundSvc, shipmentSvc, checkoutSvc, idempotencyStore, "dev-secret")
	h.RegisterRoutes(app)

	log.Info("API server listening", "addr", ":8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatal("failed to start server", "error", err)
	}
}

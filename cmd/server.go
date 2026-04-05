package cmd

import (
	"context"
	"fmt"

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
	urfavecli "github.com/urfave/cli/v2"
	"go.temporal.io/sdk/client"
	temporalotel "go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// RunServer starts the HTTP API server and all Temporal workers.
func RunServer(c *urfavecli.Context) error {
	temporalHost := c.String("temporal-host")
	otelEndpoint := c.String("otel-endpoint")
	listenAddr := c.String("addr")
	webhookSecret := c.String("webhook-secret")

	ctx := context.Background()

	log := logger.New("text", "info")

	shutdownTracing, err := tracing.Init(ctx, "temporal-goworker", otelEndpoint)
	if err != nil {
		return fmt.Errorf("failed to initialize tracing: %w", err)
	}
	defer shutdownTracing(ctx) //nolint:errcheck

	tracingInterceptor, err := temporalotel.NewTracingInterceptor(temporalotel.TracerOptions{})
	if err != nil {
		return fmt.Errorf("failed to create tracing interceptor: %w", err)
	}

	temporalClient, err := client.Dial(client.Options{
		HostPort:     temporalHost,
		Logger:       logger.NewTemporalAdapter(log),
		Interceptors: []interceptor.ClientInterceptor{tracingInterceptor},
	})
	if err != nil {
		return fmt.Errorf("failed to connect to Temporal: %w", err)
	}
	defer temporalClient.Close()

	// Orders worker
	w := worker.New(temporalClient, orderstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(orderstemporal.OrderWorkflow)
	w.RegisterActivity(orderstemporal.ValidatePayment)
	w.RegisterActivity(orderstemporal.ReserveInventory)
	w.RegisterActivity(orderstemporal.ChargePayment)
	w.RegisterActivity(orderstemporal.ReleaseInventory)
	w.RegisterActivity(orderstemporal.SendConfirmation)

	// Refunds worker
	refundsW := worker.New(temporalClient, refundstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	refundsW.RegisterWorkflow(refundstemporal.RefundWorkflow)
	refundsW.RegisterActivity(refundstemporal.ValidateRefund)
	refundsW.RegisterActivity(refundstemporal.ProcessRefund)
	refundsW.RegisterActivity(refundstemporal.NotifyRefund)

	// Shipments worker
	shipmentsW := worker.New(temporalClient, shipmentstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	shipmentsW.RegisterWorkflow(shipmentstemporal.ShipmentWorkflow)
	shipmentsW.RegisterActivity(shipmentstemporal.PreparePackage)
	shipmentsW.RegisterActivity(shipmentstemporal.DispatchCourier)
	shipmentsW.RegisterActivity(shipmentstemporal.SendTrackingInfo)

	// Checkout worker
	checkoutActs := &checkouttemporal.Activities{
		Inventory: checkoutfake.NewFakeInventoryService(log),
		Payment:   checkoutfake.NewFakePaymentGateway(log),
		Warehouse: checkoutfake.NewFakeWarehouseService(log),
		Notifier:  checkoutfake.NewFakeNotifier(log),
		Log:       log,
	}
	checkoutWorker := worker.New(temporalClient, checkouttemporal.TaskQueue, worker.Options{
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
			log.Fatal("failed to start orders worker", "error", err)
		}
	}()
	defer w.Stop()

	go func() {
		if err := refundsW.Start(); err != nil {
			log.Fatal("failed to start refunds worker", "error", err)
		}
	}()
	defer refundsW.Stop()

	go func() {
		if err := shipmentsW.Start(); err != nil {
			log.Fatal("failed to start shipments worker", "error", err)
		}
	}()
	defer shipmentsW.Stop()

	go func() {
		if err := checkoutWorker.Start(); err != nil {
			log.Fatal("failed to start checkout worker", "error", err)
		}
	}()
	defer checkoutWorker.Stop()

	orderSvc := orderssvc.NewOrderService(ordersrepo.NewOrderRepository(), temporalClient)
	refundSvc := refundssvc.NewRefundService(refundsrepo.NewRefundRepository(), temporalClient)
	shipmentSvc := shipmentssvc.NewShipmentService(shipmentsrepo.NewShipmentRepository(), temporalClient)
	checkoutSvc := checkoutsvc.NewCheckoutService(checkoutrepo.NewCheckoutRepository(), temporalClient)
	idempotencyStore := checkoutfake.NewFakeIdempotencyStore()

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))
	h := api.NewHandler(log, orderSvc, refundSvc, shipmentSvc, checkoutSvc, idempotencyStore, webhookSecret)
	h.RegisterRoutes(app)

	log.Info("API server listening", "addr", listenAddr)
	if err := app.Listen(listenAddr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

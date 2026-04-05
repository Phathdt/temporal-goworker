package cmd

import (
	"context"
	"fmt"

	"temporal-goworker/api"
	"temporal-goworker/middleware"
	pkgconfig "temporal-goworker/pkg/config"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/tracing"

	checkoutsvc "temporal-goworker/modules/checkout/application/services"
	checkoutfake "temporal-goworker/modules/checkout/infrastructure/fake"
	checkoutrepo "temporal-goworker/modules/checkout/infrastructure/repositories"
	checkouttemporal "temporal-goworker/modules/checkout/infrastructure/temporal"

	otelfiber "github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	urfavecli "github.com/urfave/cli/v2"
	"go.temporal.io/sdk/client"
	temporalotel "go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// RunCheckoutSvc starts the checkout microservice: its own Temporal worker + HTTP server on :8084.
func RunCheckoutSvc(c *urfavecli.Context) error {
	cfg := pkgconfig.FromCLI(c, "checkout-svc")
	ctx := context.Background()

	log := logger.New("text", "info")

	shutdownTracing, err := tracing.Init(ctx, cfg.ServiceName, cfg.OTelEndpoint)
	if err != nil {
		return fmt.Errorf("failed to initialize tracing: %w", err)
	}
	defer shutdownTracing(ctx) //nolint:errcheck

	tracingInterceptor, err := temporalotel.NewTracingInterceptor(temporalotel.TracerOptions{})
	if err != nil {
		return fmt.Errorf("failed to create tracing interceptor: %w", err)
	}

	temporalClient, err := client.Dial(client.Options{
		HostPort:     cfg.TemporalHost,
		Logger:       logger.NewTemporalAdapter(log),
		Interceptors: []interceptor.ClientInterceptor{tracingInterceptor},
	})
	if err != nil {
		return fmt.Errorf("failed to connect to Temporal: %w", err)
	}
	defer temporalClient.Close()

	checkoutActs := &checkouttemporal.Activities{
		Inventory: checkoutfake.NewFakeInventoryService(log),
		Payment:   checkoutfake.NewFakePaymentGateway(log),
		Warehouse: checkoutfake.NewFakeWarehouseService(log),
		Notifier:  checkoutfake.NewFakeNotifier(log),
		Log:       log,
	}

	w := worker.New(temporalClient, checkouttemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(checkouttemporal.CheckoutWorkflow)
	w.RegisterActivity(checkoutActs.CheckoutReserveInventory)
	w.RegisterActivity(checkoutActs.CheckoutReleaseInventory)
	w.RegisterActivity(checkoutActs.CheckoutChargePayment)
	w.RegisterActivity(checkoutActs.CheckoutConfirmInventory)
	w.RegisterActivity(checkoutActs.CheckoutNotifyWarehouse)
	w.RegisterActivity(checkoutActs.CheckoutSendConfirmEmail)
	w.RegisterActivity(checkoutActs.CheckoutSendTimeoutEmail)
	w.RegisterActivity(checkoutActs.CheckoutSendReviewRequest)
	w.RegisterActivity(checkoutActs.CheckoutAlertOps)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start checkout worker", "error", err)
		}
	}()
	defer w.Stop()

	checkoutSvc := checkoutsvc.NewCheckoutService(checkoutrepo.NewCheckoutRepository(), temporalClient)
	idempotencyStore := checkoutfake.NewFakeIdempotencyStore()

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))

	h := api.NewCheckoutHandler(log, checkoutSvc, idempotencyStore, cfg.WebhookSecret)
	h.RegisterRoutes(app)

	log.Info("checkout-svc listening", "addr", cfg.ListenAddr)
	if err := app.Listen(cfg.ListenAddr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

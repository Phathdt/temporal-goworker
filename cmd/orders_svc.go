package cmd

import (
	"context"
	"fmt"

	"temporal-goworker/api"
	"temporal-goworker/middleware"
	pkgconfig "temporal-goworker/pkg/config"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/tracing"

	orderssvc "temporal-goworker/modules/orders/application/services"
	ordersrepo "temporal-goworker/modules/orders/infrastructure/repositories"
	orderstemporal "temporal-goworker/modules/orders/infrastructure/temporal"

	otelfiber "github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	urfavecli "github.com/urfave/cli/v2"
	"go.temporal.io/sdk/client"
	temporalotel "go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// RunOrdersSvc starts the orders microservice: its own Temporal worker + HTTP server on :8081.
func RunOrdersSvc(c *urfavecli.Context) error {
	cfg := pkgconfig.FromCLI(c, "orders-svc")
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

	w := worker.New(temporalClient, orderstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(orderstemporal.OrderWorkflow)
	w.RegisterActivity(orderstemporal.ValidatePayment)
	w.RegisterActivity(orderstemporal.ReserveInventory)
	w.RegisterActivity(orderstemporal.ChargePayment)
	w.RegisterActivity(orderstemporal.ReleaseInventory)
	w.RegisterActivity(orderstemporal.SendConfirmation)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start orders worker", "error", err)
		}
	}()
	defer w.Stop()

	orderSvc := orderssvc.NewOrderService(ordersrepo.NewOrderRepository(), temporalClient)

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))

	h := api.NewOrdersHandler(log, orderSvc)
	h.RegisterRoutes(app)

	log.Info("orders-svc listening", "addr", cfg.ListenAddr)
	if err := app.Listen(cfg.ListenAddr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

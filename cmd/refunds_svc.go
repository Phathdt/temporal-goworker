package cmd

import (
	"context"
	"fmt"

	"temporal-goworker/api"
	"temporal-goworker/middleware"
	pkgconfig "temporal-goworker/pkg/config"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/tracing"

	refundssvc "temporal-goworker/modules/refunds/application/services"
	refundsrepo "temporal-goworker/modules/refunds/infrastructure/repositories"
	refundstemporal "temporal-goworker/modules/refunds/infrastructure/temporal"

	otelfiber "github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	urfavecli "github.com/urfave/cli/v2"
	"go.temporal.io/sdk/client"
	temporalotel "go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// RunRefundsSvc starts the refunds microservice: its own Temporal worker + HTTP server on :8082.
func RunRefundsSvc(c *urfavecli.Context) error {
	cfg := pkgconfig.FromCLI(c, "refunds-svc")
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

	w := worker.New(temporalClient, refundstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(refundstemporal.RefundWorkflow)
	w.RegisterActivity(refundstemporal.ValidateRefund)
	w.RegisterActivity(refundstemporal.ProcessRefund)
	w.RegisterActivity(refundstemporal.NotifyRefund)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start refunds worker", "error", err)
		}
	}()
	defer w.Stop()

	refundSvc := refundssvc.NewRefundService(refundsrepo.NewRefundRepository(), temporalClient)

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))

	h := api.NewRefundsHandler(log, refundSvc)
	h.RegisterRoutes(app)

	log.Info("refunds-svc listening", "addr", cfg.ListenAddr)
	if err := app.Listen(cfg.ListenAddr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

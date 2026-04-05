package cmd

import (
	"context"
	"fmt"

	"temporal-goworker/api"
	"temporal-goworker/middleware"
	pkgconfig "temporal-goworker/pkg/config"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/tracing"

	shipmentssvc "temporal-goworker/modules/shipments/application/services"
	shipmentsrepo "temporal-goworker/modules/shipments/infrastructure/repositories"
	shipmentstemporal "temporal-goworker/modules/shipments/infrastructure/temporal"

	otelfiber "github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	urfavecli "github.com/urfave/cli/v2"
	"go.temporal.io/sdk/client"
	temporalotel "go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// RunShipmentsSvc starts the shipments microservice: its own Temporal worker + HTTP server on :8083.
func RunShipmentsSvc(c *urfavecli.Context) error {
	cfg := pkgconfig.FromCLI(c, "shipments-svc")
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

	w := worker.New(temporalClient, shipmentstemporal.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(shipmentstemporal.ShipmentWorkflow)
	w.RegisterActivity(shipmentstemporal.PreparePackage)
	w.RegisterActivity(shipmentstemporal.DispatchCourier)
	w.RegisterActivity(shipmentstemporal.SendTrackingInfo)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start shipments worker", "error", err)
		}
	}()
	defer w.Stop()

	shipmentSvc := shipmentssvc.NewShipmentService(shipmentsrepo.NewShipmentRepository(), temporalClient)

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))

	h := api.NewShipmentsHandler(log, shipmentSvc)
	h.RegisterRoutes(app)

	log.Info("shipments-svc listening", "addr", cfg.ListenAddr)
	if err := app.Listen(cfg.ListenAddr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

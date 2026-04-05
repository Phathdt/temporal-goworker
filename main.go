package main

import (
	"context"

	otelfiber "github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/phathdt/temporal-goworker/api"
	"github.com/phathdt/temporal-goworker/middleware"
	"github.com/phathdt/temporal-goworker/order"
	"github.com/phathdt/temporal-goworker/pkg/logger"
	"github.com/phathdt/temporal-goworker/pkg/tracing"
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
	w := worker.New(c, order.TaskQueue, worker.Options{
		Interceptors: []interceptor.WorkerInterceptor{tracingInterceptor},
	})
	w.RegisterWorkflow(order.OrderWorkflow)
	w.RegisterWorkflow(order.RefundWorkflow)
	w.RegisterWorkflow(order.ShipmentWorkflow)
	w.RegisterActivity(order.ValidatePayment)
	w.RegisterActivity(order.ReserveInventory)
	w.RegisterActivity(order.ChargePayment)
	w.RegisterActivity(order.ReleaseInventory)
	w.RegisterActivity(order.SendConfirmation)
	w.RegisterActivity(order.ValidateRefund)
	w.RegisterActivity(order.ProcessRefund)
	w.RegisterActivity(order.NotifyRefund)
	w.RegisterActivity(order.PreparePackage)
	w.RegisterActivity(order.DispatchCourier)
	w.RegisterActivity(order.SendTrackingInfo)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start worker", "error", err)
		}
	}()
	defer w.Stop()

	// Start HTTP API server
	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(otelfiber.Middleware())
	app.Use(middleware.JSONResponseWrapper())
	app.Use(middleware.RequestLogger(log))
	h := api.NewHandler(c, log)
	h.RegisterRoutes(app)

	log.Info("API server listening", "addr", ":8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatal("failed to start server", "error", err)
	}
}

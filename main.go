package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/phathdt/tempora-goworker/api"
	"github.com/phathdt/tempora-goworker/middleware"
	"github.com/phathdt/tempora-goworker/order"
	"github.com/phathdt/tempora-goworker/pkg/logger"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	log := logger.New("text", "info")

	// Connect to Temporal server
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatal("failed to connect to Temporal", "error", err)
	}
	defer c.Close()

	// Start worker in background goroutine
	w := worker.New(c, order.TaskQueue, worker.Options{})
	w.RegisterWorkflow(order.OrderWorkflow)
	w.RegisterActivity(order.ValidatePayment)
	w.RegisterActivity(order.ReserveInventory)
	w.RegisterActivity(order.ChargePayment)
	w.RegisterActivity(order.ReleaseInventory)
	w.RegisterActivity(order.SendConfirmation)

	go func() {
		if err := w.Start(); err != nil {
			log.Fatal("failed to start worker", "error", err)
		}
	}()
	defer w.Stop()

	// Start HTTP API server
	app := fiber.New()
	app.Use(middleware.RequestLogger(log))
	h := api.NewHandler(c, log)
	h.RegisterRoutes(app)

	log.Info("API server listening", "addr", ":8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatal("failed to start server", "error", err)
	}
}

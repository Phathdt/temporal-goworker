package main

import (
	"log"
	"os"

	mycmd "temporal-goworker/cmd"
	pkgconfig "temporal-goworker/pkg/config"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "temporal-goworker",
		Usage: "Temporal workflow orchestration service",
		Commands: []*cli.Command{
			{
				Name:    "server",
				Aliases: []string{"s"},
				Usage:   "Start the HTTP API server and all Temporal workers (all-in-one monolith)",
				Flags: append(pkgconfig.CommonCLIFlags(":8080"), pkgconfig.WebhookSecretFlag()),
				Action: mycmd.RunServer,
			},
			{
				Name:    "orders-svc",
				Aliases: []string{"os"},
				Usage:   "Start the orders microservice (port :8081)",
				Flags:   pkgconfig.CommonCLIFlags(":8081"),
				Action:  mycmd.RunOrdersSvc,
			},
			{
				Name:    "refunds-svc",
				Aliases: []string{"rs"},
				Usage:   "Start the refunds microservice (port :8082)",
				Flags:   pkgconfig.CommonCLIFlags(":8082"),
				Action:  mycmd.RunRefundsSvc,
			},
			{
				Name:    "shipments-svc",
				Aliases: []string{"ss"},
				Usage:   "Start the shipments microservice (port :8083)",
				Flags:   pkgconfig.CommonCLIFlags(":8083"),
				Action:  mycmd.RunShipmentsSvc,
			},
			{
				Name:    "checkout-svc",
				Aliases: []string{"cs"},
				Usage:   "Start the checkout microservice (port :8084)",
				Flags:   append(pkgconfig.CommonCLIFlags(":8084"), pkgconfig.WebhookSecretFlag()),
				Action:  mycmd.RunCheckoutSvc,
			},
		},
		Action: func(c *cli.Context) error {
			return cli.ShowAppHelp(c)
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

package config

import "github.com/urfave/cli/v2"

// CommonCLIFlags returns shared urfave/cli flags used by all service subcommands.
func CommonCLIFlags(defaultAddr string) []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "temporal-host",
			Aliases: []string{"t"},
			Value:   "localhost:7233",
			Usage:   "Temporal server address",
			EnvVars: []string{"TEMPORAL_HOST"},
		},
		&cli.StringFlag{
			Name:    "otel-endpoint",
			Value:   "localhost:4317",
			Usage:   "OpenTelemetry OTLP gRPC endpoint",
			EnvVars: []string{"OTEL_ENDPOINT"},
		},
		&cli.StringFlag{
			Name:    "addr",
			Aliases: []string{"a"},
			Value:   defaultAddr,
			Usage:   "HTTP listen address",
			EnvVars: []string{"LISTEN_ADDR"},
		},
	}
}

// WebhookSecretFlag returns the webhook-secret CLI flag (checkout-svc only).
func WebhookSecretFlag() cli.Flag {
	return &cli.StringFlag{
		Name:    "webhook-secret",
		Value:   "dev-secret",
		Usage:   "HMAC secret for payment webhook verification",
		EnvVars: []string{"WEBHOOK_SECRET"},
	}
}

// FromCLI builds a ServiceConfig from a urfave/cli context.
func FromCLI(c *cli.Context, serviceName string) ServiceConfig {
	return ServiceConfig{
		ServiceName:   serviceName,
		TemporalHost:  c.String("temporal-host"),
		OTelEndpoint:  c.String("otel-endpoint"),
		ListenAddr:    c.String("addr"),
		WebhookSecret: c.String("webhook-secret"),
	}
}

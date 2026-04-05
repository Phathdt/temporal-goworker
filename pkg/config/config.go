package config

import "os"

type ServiceConfig struct {
	ServiceName   string
	TemporalHost  string
	OTelEndpoint  string
	ListenAddr    string
	WebhookSecret string
}

func FromEnv(serviceName string) ServiceConfig {
	return ServiceConfig{
		ServiceName:   serviceName,
		TemporalHost:  getEnv("TEMPORAL_HOST", "localhost:7233"),
		OTelEndpoint:  getEnv("OTEL_ENDPOINT", "localhost:4317"),
		ListenAddr:    getEnv("LISTEN_ADDR", ":8080"),
		WebhookSecret: getEnv("WEBHOOK_SECRET", "dev-secret"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

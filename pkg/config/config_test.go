package config

import (
	"flag"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
)

// TestFromEnvWithDefaults tests FromEnv with no environment variables set.
// Should return all default values.
func TestFromEnvWithDefaults(t *testing.T) {
	// Clear env vars to test defaults
	t.Setenv("TEMPORAL_HOST", "")
	t.Setenv("OTEL_ENDPOINT", "")
	t.Setenv("LISTEN_ADDR", "")
	t.Setenv("WEBHOOK_SECRET", "")

	cfg := FromEnv("test-service")

	assert.Equal(t, "test-service", cfg.ServiceName)
	assert.Equal(t, "localhost:7233", cfg.TemporalHost)
	assert.Equal(t, "localhost:4317", cfg.OTelEndpoint)
	assert.Equal(t, ":8080", cfg.ListenAddr)
	assert.Equal(t, "dev-secret", cfg.WebhookSecret)
}

// TestFromEnvWithCustomValues tests FromEnv with custom environment variables.
// Should return custom values, not defaults.
func TestFromEnvWithCustomValues(t *testing.T) {
	t.Setenv("TEMPORAL_HOST", "temporal.prod:7233")
	t.Setenv("OTEL_ENDPOINT", "otel.prod:4317")
	t.Setenv("LISTEN_ADDR", ":9090")
	t.Setenv("WEBHOOK_SECRET", "prod-secret-key")

	cfg := FromEnv("payment-service")

	assert.Equal(t, "payment-service", cfg.ServiceName)
	assert.Equal(t, "temporal.prod:7233", cfg.TemporalHost)
	assert.Equal(t, "otel.prod:4317", cfg.OTelEndpoint)
	assert.Equal(t, ":9090", cfg.ListenAddr)
	assert.Equal(t, "prod-secret-key", cfg.WebhookSecret)
}

// TestFromEnvPartialOverride tests FromEnv with some environment variables set.
// Should return custom values for set vars and defaults for unset vars.
func TestFromEnvPartialOverride(t *testing.T) {
	t.Setenv("TEMPORAL_HOST", "custom-temporal:7233")
	t.Setenv("OTEL_ENDPOINT", "")
	t.Setenv("LISTEN_ADDR", ":3000")
	t.Setenv("WEBHOOK_SECRET", "")

	cfg := FromEnv("checkout-service")

	assert.Equal(t, "checkout-service", cfg.ServiceName)
	assert.Equal(t, "custom-temporal:7233", cfg.TemporalHost)
	assert.Equal(t, "localhost:4317", cfg.OTelEndpoint) // default
	assert.Equal(t, ":3000", cfg.ListenAddr)
	assert.Equal(t, "dev-secret", cfg.WebhookSecret) // default
}

// TestFromEnvServiceNamePreserved tests that service name is always set correctly
// regardless of other environment variable states.
func TestFromEnvServiceNamePreserved(t *testing.T) {
	tests := []string{
		"order-service",
		"refund-service",
		"shipment-service",
		"checkout-service",
	}

	for _, serviceName := range tests {
		t.Run(serviceName, func(t *testing.T) {
			cfg := FromEnv(serviceName)
			assert.Equal(t, serviceName, cfg.ServiceName)
		})
	}
}

// TestFromCLIWithDefaults tests FromCLI with default CLI flag values.
func TestFromCLIWithDefaults(t *testing.T) {
	app := &cli.App{}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	set.String("temporal-host", "localhost:7233", "")
	set.String("otel-endpoint", "localhost:4317", "")
	set.String("addr", ":8080", "")
	set.String("webhook-secret", "dev-secret", "")

	ctx := cli.NewContext(app, set, nil)

	cfg := FromCLI(ctx, "test-service")

	assert.Equal(t, "test-service", cfg.ServiceName)
	assert.Equal(t, "localhost:7233", cfg.TemporalHost)
	assert.Equal(t, "localhost:4317", cfg.OTelEndpoint)
	assert.Equal(t, ":8080", cfg.ListenAddr)
	assert.Equal(t, "dev-secret", cfg.WebhookSecret)
}

// TestFromCLIWithCustomValues tests FromCLI with custom CLI flag values.
func TestFromCLIWithCustomValues(t *testing.T) {
	app := &cli.App{}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	set.String("temporal-host", "temporal.staging:7233", "")
	set.String("otel-endpoint", "otel.staging:4317", "")
	set.String("addr", ":5000", "")
	set.String("webhook-secret", "staging-secret", "")

	ctx := cli.NewContext(app, set, nil)

	cfg := FromCLI(ctx, "payment-service")

	assert.Equal(t, "payment-service", cfg.ServiceName)
	assert.Equal(t, "temporal.staging:7233", cfg.TemporalHost)
	assert.Equal(t, "otel.staging:4317", cfg.OTelEndpoint)
	assert.Equal(t, ":5000", cfg.ListenAddr)
	assert.Equal(t, "staging-secret", cfg.WebhookSecret)
}

// TestFromCLIMultipleServices tests FromCLI with different service names.
func TestFromCLIMultipleServices(t *testing.T) {
	app := &cli.App{}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	set.String("temporal-host", "localhost:7233", "")
	set.String("otel-endpoint", "localhost:4317", "")
	set.String("addr", ":8080", "")
	set.String("webhook-secret", "dev-secret", "")

	services := []string{"order-svc", "refund-svc", "shipment-svc", "checkout-svc"}

	for _, svc := range services {
		t.Run(svc, func(t *testing.T) {
			ctx := cli.NewContext(app, set, nil)
			cfg := FromCLI(ctx, svc)
			assert.Equal(t, svc, cfg.ServiceName)
		})
	}
}

// TestCommonCLIFlagsStructure tests that CommonCLIFlags returns correct flags.
func TestCommonCLIFlagsStructure(t *testing.T) {
	defaultAddr := ":9000"
	flags := CommonCLIFlags(defaultAddr)

	assert.Equal(t, 3, len(flags))

	// Verify temporal-host flag
	temporalFlag := flags[0].(*cli.StringFlag)
	assert.Equal(t, "temporal-host", temporalFlag.Name)
	assert.Equal(t, "localhost:7233", temporalFlag.Value)
	assert.Contains(t, temporalFlag.Aliases, "t")

	// Verify otel-endpoint flag
	otelFlag := flags[1].(*cli.StringFlag)
	assert.Equal(t, "otel-endpoint", otelFlag.Name)
	assert.Equal(t, "localhost:4317", otelFlag.Value)

	// Verify addr flag
	addrFlag := flags[2].(*cli.StringFlag)
	assert.Equal(t, "addr", addrFlag.Name)
	assert.Equal(t, defaultAddr, addrFlag.Value)
	assert.Contains(t, addrFlag.Aliases, "a")
}

// TestCommonCLIFlagsWithDifferentDefaults tests that CommonCLIFlags respects different default addresses.
func TestCommonCLIFlagsWithDifferentDefaults(t *testing.T) {
	tests := []string{":8080", ":9000", ":3000", ":5000"}

	for _, defaultAddr := range tests {
		t.Run(defaultAddr, func(t *testing.T) {
			flags := CommonCLIFlags(defaultAddr)
			addrFlag := flags[2].(*cli.StringFlag)
			assert.Equal(t, defaultAddr, addrFlag.Value)
		})
	}
}

// TestCommonCLIFlagsHaveEnvVars tests that flags are linked to environment variables.
func TestCommonCLIFlagsHaveEnvVars(t *testing.T) {
	flags := CommonCLIFlags(":8080")

	temporalFlag := flags[0].(*cli.StringFlag)
	assert.Contains(t, temporalFlag.EnvVars, "TEMPORAL_HOST")

	otelFlag := flags[1].(*cli.StringFlag)
	assert.Contains(t, otelFlag.EnvVars, "OTEL_ENDPOINT")

	addrFlag := flags[2].(*cli.StringFlag)
	assert.Contains(t, addrFlag.EnvVars, "LISTEN_ADDR")
}

// TestWebhookSecretFlagStructure tests that WebhookSecretFlag returns correct flag.
func TestWebhookSecretFlagStructure(t *testing.T) {
	flag := WebhookSecretFlag()

	stringFlag := flag.(*cli.StringFlag)
	assert.Equal(t, "webhook-secret", stringFlag.Name)
	assert.Equal(t, "dev-secret", stringFlag.Value)
	assert.Contains(t, stringFlag.EnvVars, "WEBHOOK_SECRET")
}

// TestFromCLIWithMissingWebhookSecret tests that FromCLI handles missing webhook-secret gracefully.
// Empty string should be returned if not set.
func TestFromCLIWithMissingWebhookSecret(t *testing.T) {
	app := &cli.App{}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	set.String("temporal-host", "localhost:7233", "")
	set.String("otel-endpoint", "localhost:4317", "")
	set.String("addr", ":8080", "")
	// webhook-secret not set; should return empty or flag default

	ctx := cli.NewContext(app, set, nil)
	cfg := FromCLI(ctx, "test-service")

	// When flag is not set, c.String() returns empty string
	assert.Equal(t, "", cfg.WebhookSecret)
}

// TestGetEnvHelper tests the getEnv helper function.
func TestGetEnvHelper(t *testing.T) {
	t.Setenv("TEST_VAR", "custom-value")
	t.Setenv("EMPTY_VAR", "")

	result := getEnv("TEST_VAR", "fallback")
	assert.Equal(t, "custom-value", result)

	result = getEnv("EMPTY_VAR", "fallback")
	assert.Equal(t, "fallback", result)

	result = getEnv("NONEXISTENT_VAR", "fallback")
	assert.Equal(t, "fallback", result)
}

// TestServiceConfigStructure tests the ServiceConfig struct has all required fields.
func TestServiceConfigStructure(t *testing.T) {
	cfg := ServiceConfig{
		ServiceName:   "test",
		TemporalHost:  "localhost:7233",
		OTelEndpoint:  "localhost:4317",
		ListenAddr:    ":8080",
		WebhookSecret: "secret",
	}

	assert.Equal(t, "test", cfg.ServiceName)
	assert.Equal(t, "localhost:7233", cfg.TemporalHost)
	assert.Equal(t, "localhost:4317", cfg.OTelEndpoint)
	assert.Equal(t, ":8080", cfg.ListenAddr)
	assert.Equal(t, "secret", cfg.WebhookSecret)
}

// TestFromEnvEmptyStringVsUnset tests distinction between empty string and unset env var.
// Empty string should trigger fallback to default.
func TestFromEnvEmptyStringVsUnset(t *testing.T) {
	// Explicitly set to empty string
	t.Setenv("TEMPORAL_HOST", "")
	// Unset OTEL_ENDPOINT entirely by not using t.Setenv

	cfg1 := FromEnv("svc1")
	assert.Equal(t, "localhost:7233", cfg1.TemporalHost)

	cfg2 := FromEnv("svc2")
	assert.Equal(t, "localhost:4317", cfg2.OTelEndpoint)
}

// TestFromEnvWithWhitespace tests that env vars with only whitespace are treated as empty.
// Go's os.Getenv will return the whitespace string, but getEnv treats non-empty strings as set.
func TestFromEnvWithWhitespace(t *testing.T) {
	t.Setenv("TEMPORAL_HOST", "  ")

	cfg := FromEnv("test-service")
	// getEnv checks if v != "", so whitespace-only string is treated as set
	assert.Equal(t, "  ", cfg.TemporalHost)
}

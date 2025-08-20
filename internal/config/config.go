package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	// Server configuration
	Port string

	// Turnstile configuration
	TurnstileSecretKey string

	// Signing configuration
	WalletPrivateKey string
	PayloadDeadline  time.Duration

	// CORS configuration
	AllowedOrigins []string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	config := &Config{
		Port:            getEnvOrDefault("PORT", "8080"),
		PayloadDeadline: getEnvDurationOrDefault("PAYLOAD_DEADLINE", 5*time.Minute),
		AllowedOrigins:  []string{"*"}, // Default to allow all, can be made configurable
	}

	// Required environment variables
	var missing []string

	if config.TurnstileSecretKey = os.Getenv("TURNSTILE_SECRET_KEY"); config.TurnstileSecretKey == "" {
		missing = append(missing, "TURNSTILE_SECRET_KEY")
	}

	if config.WalletPrivateKey = os.Getenv("SIGNER_PRIVATE_KEY"); config.WalletPrivateKey == "" {
		missing = append(missing, "SIGNER_PRIVATE_KEY")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %v", missing)
	}

	return config, nil
}

// getEnvOrDefault returns the environment variable value or a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvDurationOrDefault returns a duration from environment variable or default
func getEnvDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if seconds, err := strconv.Atoi(value); err == nil {
			return time.Duration(seconds) * time.Second
		}
	}
	return defaultValue
}

// SetupLogging configures slog with the specified settings
func SetupLogging() {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

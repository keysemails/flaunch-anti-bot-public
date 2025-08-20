package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Success(t *testing.T) {
	// Setup environment variables
	os.Setenv("TURNSTILE_SECRET_KEY", "test-site-key")
	os.Setenv("SIGNER_PRIVATE_KEY", "test-private-key")
	os.Setenv("PORT", "9090")
	os.Setenv("PAYLOAD_DEADLINE", "600")
	defer cleanupEnv()

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, "9090", config.Port)
	assert.Equal(t, "test-site-key", config.TurnstileSecretKey)
	assert.Equal(t, "test-private-key", config.WalletPrivateKey)
	assert.Equal(t, 10*time.Minute, config.PayloadDeadline)
	assert.Equal(t, []string{"*"}, config.AllowedOrigins)
}

func TestLoad_DefaultValues(t *testing.T) {
	// Setup only required environment variables
	os.Setenv("TURNSTILE_SECRET_KEY", "test-site-key")
	os.Setenv("SIGNER_PRIVATE_KEY", "test-private-key")
	defer cleanupEnv()

	config, err := Load()

	require.NoError(t, err)
	assert.Equal(t, "8080", config.Port)                   // Default port
	assert.Equal(t, 5*time.Minute, config.PayloadDeadline) // Default deadline
	assert.Equal(t, []string{"*"}, config.AllowedOrigins)
}

func TestLoad_MissingTurnstileSecretKey(t *testing.T) {
	os.Setenv("SIGNER_PRIVATE_KEY", "test-private-key")
	defer cleanupEnv()

	config, err := Load()

	assert.Error(t, err)
	assert.Nil(t, config)
	assert.Contains(t, err.Error(), "TURNSTILE_SECRET_KEY")
}

func TestLoad_MissingSignerPrivateKey(t *testing.T) {
	os.Setenv("TURNSTILE_SECRET_KEY", "test-site-key")
	defer cleanupEnv()

	config, err := Load()

	assert.Error(t, err)
	assert.Nil(t, config)
	assert.Contains(t, err.Error(), "SIGNER_PRIVATE_KEY")
}

func TestLoad_MissingBothRequiredKeys(t *testing.T) {
	defer cleanupEnv()

	config, err := Load()

	assert.Error(t, err)
	assert.Nil(t, config)
	assert.Contains(t, err.Error(), "TURNSTILE_SECRET_KEY")
	assert.Contains(t, err.Error(), "SIGNER_PRIVATE_KEY")
}

func TestLoad_InvalidPayloadDeadline(t *testing.T) {
	os.Setenv("TURNSTILE_SECRET_KEY", "test-site-key")
	os.Setenv("SIGNER_PRIVATE_KEY", "test-private-key")
	os.Setenv("PAYLOAD_DEADLINE", "invalid")
	defer cleanupEnv()

	config, err := Load()

	// Should not error, but should use default value
	require.NoError(t, err)
	assert.Equal(t, 5*time.Minute, config.PayloadDeadline) // Default value
}

func TestGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue string
		expected     string
	}{
		{
			name:         "environment variable set",
			envKey:       "TEST_KEY",
			envValue:     "test-value",
			defaultValue: "default-value",
			expected:     "test-value",
		},
		{
			name:         "environment variable not set",
			envKey:       "UNSET_KEY",
			envValue:     "",
			defaultValue: "default-value",
			expected:     "default-value",
		},
		{
			name:         "environment variable empty",
			envKey:       "EMPTY_KEY",
			envValue:     "",
			defaultValue: "default-value",
			expected:     "default-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvOrDefault(tt.envKey, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvDurationOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue time.Duration
		expected     time.Duration
	}{
		{
			name:         "valid duration",
			envKey:       "TEST_DURATION",
			envValue:     "900",
			defaultValue: 5 * time.Minute,
			expected:     15 * time.Minute,
		},
		{
			name:         "invalid duration",
			envKey:       "INVALID_DURATION",
			envValue:     "abc",
			defaultValue: 5 * time.Minute,
			expected:     5 * time.Minute,
		},
		{
			name:         "environment variable not set",
			envKey:       "UNSET_DURATION",
			envValue:     "",
			defaultValue: 10 * time.Minute,
			expected:     10 * time.Minute,
		},
		{
			name:         "zero duration",
			envKey:       "ZERO_DURATION",
			envValue:     "0",
			defaultValue: 5 * time.Minute,
			expected:     0 * time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvDurationOrDefault(tt.envKey, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// cleanupEnv removes test environment variables
func cleanupEnv() {
	os.Unsetenv("TURNSTILE_SECRET_KEY")
	os.Unsetenv("SIGNER_PRIVATE_KEY")
	os.Unsetenv("PORT")
	os.Unsetenv("PAYLOAD_DEADLINE")
}

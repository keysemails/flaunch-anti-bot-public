//go:build !short
// +build !short

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/meyskens/go-turnstile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flayerlabs/flaunch-anti-bot/internal/config"
	"github.com/flayerlabs/flaunch-anti-bot/internal/handler"
	"github.com/flayerlabs/flaunch-anti-bot/internal/models"
	"github.com/flayerlabs/flaunch-anti-bot/internal/service"
)

// MockTurnstileClient for integration tests (copied from service package tests)
type MockTurnstileClient struct {
	shouldSucceed bool
	shouldError   bool
	errorMsg      string
}

func NewMockTurnstileClient(shouldSucceed, shouldError bool, errorMsg string) service.TurnstileClient {
	return &MockTurnstileClient{
		shouldSucceed: shouldSucceed,
		shouldError:   shouldError,
		errorMsg:      errorMsg,
	}
}

func (m *MockTurnstileClient) Verify(token, ip string) (*turnstile.Response, error) {
	if m.shouldError {
		return nil, errors.New(m.errorMsg)
	}

	return &turnstile.Response{
		Success: m.shouldSucceed,
	}, nil
}

func TestIntegration_FullApplicationFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test environment
	originalEnv := setupTestEnvironment()
	defer restoreEnvironment(originalEnv)

	// Setup logging (required for tests)
	config.SetupLogging()

	// Load configuration
	cfg, err := config.Load()
	require.NoError(t, err)

	// Initialize services with mocks
	mockTurnstileClient := NewMockTurnstileClient(false, false, "") // Will fail verification
	var turnstileService handler.TurnstileService = service.NewTurnstileServiceWithClient(mockTurnstileClient, cfg.TurnstileSecretKey)

	var signerService handler.SignerService
	signerService, err = service.NewSignerService(cfg.WalletPrivateKey, cfg.PayloadDeadline)
	require.NoError(t, err)

	// Initialize handler
	h := handler.New(turnstileService, signerService, cfg)

	// Test health check endpoint
	t.Run("health_check", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		h.HealthCheck(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "healthy", response["status"])
	})

	// Test payload generation with invalid turnstile (expected to fail)
	t.Run("payload_generation_invalid_turnstile", func(t *testing.T) {
		requestBody := models.PayloadRequest{
			Token:         "invalid-test-token",
			WalletAddress: "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
		}
		jsonBody, _ := json.Marshal(requestBody)

		req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBuffer(jsonBody))
		req.RemoteAddr = "127.0.0.1:54321"
		w := httptest.NewRecorder()

		h.GeneratePayload(w, req)

		// Should return 200 but with success=false due to mock turnstile failure
		assert.Equal(t, http.StatusOK, w.Code)

		var response models.PayloadResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.False(t, response.Success)
		assert.Equal(t, "Captcha verification failed", response.Message)
		assert.Nil(t, response.Payload)
	})

	// Test successful payload generation
	t.Run("payload_generation_success", func(t *testing.T) {
		// Create a new handler with successful mock
		successMockClient := NewMockTurnstileClient(true, false, "")
		successTurnstileService := service.NewTurnstileServiceWithClient(successMockClient, cfg.TurnstileSecretKey)
		successHandler := handler.New(successTurnstileService, signerService, cfg)

		requestBody := models.PayloadRequest{
			Token:         "valid-test-token",
			WalletAddress: "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
		}
		jsonBody, _ := json.Marshal(requestBody)

		req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBuffer(jsonBody))
		req.RemoteAddr = "127.0.0.1:54321"
		w := httptest.NewRecorder()

		successHandler.GeneratePayload(w, req)

		// Should return 200 with success=true
		assert.Equal(t, http.StatusOK, w.Code)

		var response models.PayloadResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response.Success)
		assert.Equal(t, "Payload generated successfully", response.Message)
		assert.NotNil(t, response.Payload)
		assert.Equal(t, "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0", response.Payload.Wallet)
	})

	// Test CORS headers
	t.Run("cors_headers", func(t *testing.T) {
		req := httptest.NewRequest("OPTIONS", "/generate-payload", nil)
		w := httptest.NewRecorder()

		h.GeneratePayload(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "POST, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
		assert.Equal(t, "Content-Type", w.Header().Get("Access-Control-Allow-Headers"))
	})
}

func TestIntegration_ServerStartup(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// This test verifies that the server can start and handle basic requests
	originalEnv := setupTestEnvironment()
	defer restoreEnvironment(originalEnv)

	// Override port for test
	os.Setenv("PORT", "0") // Use dynamic port

	// Test that configuration loads properly
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "test-site-key", cfg.TurnstileSecretKey)
	assert.Equal(t, "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19", cfg.WalletPrivateKey)

	// Test that services can be initialized (using mocks)
	mockClient := NewMockTurnstileClient(true, false, "")
	var turnstileService handler.TurnstileService = service.NewTurnstileServiceWithClient(mockClient, cfg.TurnstileSecretKey)
	assert.NotNil(t, turnstileService)

	var signerService handler.SignerService
	signerService, err = service.NewSignerService(cfg.WalletPrivateKey, cfg.PayloadDeadline)
	require.NoError(t, err)
	assert.NotNil(t, signerService)

	// Test that handler can be created
	h := handler.New(turnstileService, signerService, cfg)
	assert.NotNil(t, h)
}

func TestIntegration_ConfigurationValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tests := []struct {
		name        string
		envVars     map[string]string
		shouldError bool
		errorMsg    string
	}{
		{
			name: "valid configuration",
			envVars: map[string]string{
				"TURNSTILE_SECRET_KEY": "test-site-key",
				"SIGNER_PRIVATE_KEY":   "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19",
				"PORT":                 "8080",
				"PAYLOAD_DEADLINE":     "10",
			},
			shouldError: false,
		},
		{
			name: "missing turnstile key",
			envVars: map[string]string{
				"SIGNER_PRIVATE_KEY": "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19",
			},
			shouldError: true,
			errorMsg:    "TURNSTILE_SECRET_KEY",
		},
		{
			name: "missing signer key",
			envVars: map[string]string{
				"TURNSTILE_SECRET_KEY": "test-site-key",
			},
			shouldError: true,
			errorMsg:    "SIGNER_PRIVATE_KEY",
		},
		{
			name: "invalid private key",
			envVars: map[string]string{
				"TURNSTILE_SECRET_KEY": "test-site-key",
				"SIGNER_PRIVATE_KEY":   "invalid-key",
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			clearTestEnvironment()

			// Set test environment
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}
			defer clearTestEnvironment()

			// Test configuration loading
			cfg, err := config.Load()
			if tt.shouldError && tt.errorMsg != "" {
				// Configuration errors (missing required fields)
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				return
			}

			require.NoError(t, err)

			// Test service initialization
			if cfg != nil {
				_, err = service.NewSignerService(cfg.WalletPrivateKey, cfg.PayloadDeadline)
				if tt.shouldError && tt.errorMsg == "" {
					// Service initialization errors (invalid keys, etc.)
					assert.Error(t, err)
				} else {
					assert.NoError(t, err)
				}
			}
		})
	}
}

// Test helper functions
func setupTestEnvironment() map[string]string {
	// Save original environment
	original := make(map[string]string)
	original["TURNSTILE_SECRET_KEY"] = os.Getenv("TURNSTILE_SECRET_KEY")
	original["SIGNER_PRIVATE_KEY"] = os.Getenv("SIGNER_PRIVATE_KEY")
	original["PORT"] = os.Getenv("PORT")
	original["PAYLOAD_DEADLINE"] = os.Getenv("PAYLOAD_DEADLINE")

	// Set test environment
	os.Setenv("TURNSTILE_SECRET_KEY", "test-site-key")
	os.Setenv("SIGNER_PRIVATE_KEY", "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19")
	os.Setenv("PORT", "8080")
	os.Setenv("PAYLOAD_DEADLINE", "5")

	return original
}

func restoreEnvironment(original map[string]string) {
	for key, value := range original {
		if value == "" {
			os.Unsetenv(key)
		} else {
			os.Setenv(key, value)
		}
	}
}

func clearTestEnvironment() {
	os.Unsetenv("TURNSTILE_SECRET_KEY")
	os.Unsetenv("SIGNER_PRIVATE_KEY")
	os.Unsetenv("PORT")
	os.Unsetenv("PAYLOAD_DEADLINE")
}

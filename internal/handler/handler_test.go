package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/flayerlabs/flaunch-anti-bot/internal/config"
	"github.com/flayerlabs/flaunch-anti-bot/internal/models"
)

// MockTurnstileService is a mock implementation of the turnstile service
type MockTurnstileService struct {
	mock.Mock
}

func (m *MockTurnstileService) VerifyFromRequest(ctx context.Context, r *http.Request, token string) error {
	args := m.Called(ctx, r, token)
	return args.Error(0)
}

func (m *MockTurnstileService) VerifyToken(ctx context.Context, token, remoteAddr string) error {
	args := m.Called(ctx, token, remoteAddr)
	return args.Error(0)
}

// MockSignerService is a mock implementation of the signer service
type MockSignerService struct {
	mock.Mock
}

func (m *MockSignerService) SignPayload(walletAddress string) (*models.Payload, error) {
	args := m.Called(walletAddress)
	return args.Get(0).(*models.Payload), args.Error(1)
}

func TestHandler_GeneratePayload_Success(t *testing.T) {
	// Setup mocks
	mockTurnstile := new(MockTurnstileService)
	mockSigner := new(MockSignerService)

	cfg := &config.Config{
		AllowedOrigins: []string{"*"},
	}

	handler := New(mockTurnstile, mockSigner, cfg)

	// Setup expectations
	expectedPayload := &models.Payload{
		Wallet:    "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
		Deadline:  time.Now().Add(5 * time.Minute).Unix(),
		Signature: "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef12",
		Signer:    "0x9876543210987654321098765432109876543210",
	}

	mockTurnstile.On("VerifyFromRequest", mock.Anything, mock.Anything, "valid-token").Return(nil)
	mockSigner.On("SignPayload", "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0").Return(expectedPayload, nil)

	// Create request
	requestBody := models.PayloadRequest{
		Token:         "valid-token",
		WalletAddress: "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBuffer(jsonBody))
	req.RemoteAddr = "192.168.1.100:54321"
	w := httptest.NewRecorder()

	// Execute
	handler.GeneratePayload(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))

	var response models.PayloadResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response.Success)
	assert.Equal(t, "Payload generated successfully", response.Message)
	assert.Equal(t, expectedPayload, response.Payload)

	mockTurnstile.AssertExpectations(t)
	mockSigner.AssertExpectations(t)
}

func TestHandler_GeneratePayload_TurnstileFailure(t *testing.T) {
	// Setup mocks
	mockTurnstile := new(MockTurnstileService)
	mockSigner := new(MockSignerService)

	cfg := &config.Config{
		AllowedOrigins: []string{"*"},
	}

	handler := New(mockTurnstile, mockSigner, cfg)

	// Setup expectations
	mockTurnstile.On("VerifyFromRequest", mock.Anything, mock.Anything, "invalid-token").Return(assert.AnError)

	// Create request
	requestBody := models.PayloadRequest{
		Token:         "invalid-token",
		WalletAddress: "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBuffer(jsonBody))
	req.RemoteAddr = "192.168.1.100:54321"
	w := httptest.NewRecorder()

	// Execute
	handler.GeneratePayload(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code) // Still 200, but success=false

	var response models.PayloadResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.False(t, response.Success)
	assert.Equal(t, "Captcha verification failed", response.Message)
	assert.Nil(t, response.Payload)

	mockTurnstile.AssertExpectations(t)
}

func TestHandler_GeneratePayload_SignerFailure(t *testing.T) {
	// Setup mocks
	mockTurnstile := new(MockTurnstileService)
	mockSigner := new(MockSignerService)

	cfg := &config.Config{
		AllowedOrigins: []string{"*"},
	}

	handler := New(mockTurnstile, mockSigner, cfg)

	// Setup expectations
	mockTurnstile.On("VerifyFromRequest", mock.Anything, mock.Anything, "valid-token").Return(nil)
	mockSigner.On("SignPayload", "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0").Return((*models.Payload)(nil), assert.AnError)

	// Create request
	requestBody := models.PayloadRequest{
		Token:         "valid-token",
		WalletAddress: "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
	}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBuffer(jsonBody))
	req.RemoteAddr = "192.168.1.100:54321"
	w := httptest.NewRecorder()

	// Execute
	handler.GeneratePayload(w, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response models.PayloadResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.False(t, response.Success)
	assert.Equal(t, "Failed to generate payload", response.Message)
	assert.Nil(t, response.Payload)

	mockTurnstile.AssertExpectations(t)
	mockSigner.AssertExpectations(t)
}

func TestHandler_GeneratePayload_ValidationErrors(t *testing.T) {
	cfg := &config.Config{
		AllowedOrigins: []string{"*"},
	}

	handler := New(nil, nil, cfg) // No mocks needed for validation errors

	tests := []struct {
		name         string
		requestBody  interface{}
		expectedCode int
		expectedMsg  string
	}{
		{
			name:         "missing token",
			requestBody:  models.PayloadRequest{WalletAddress: "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0"},
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Missing required fields: token and walletAddress",
		},
		{
			name:         "missing wallet address",
			requestBody:  models.PayloadRequest{Token: "test-token"},
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Missing required fields: token and walletAddress",
		},
		{
			name:         "missing both fields",
			requestBody:  models.PayloadRequest{},
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Missing required fields: token and walletAddress",
		},
		{
			name:         "invalid wallet address format",
			requestBody:  models.PayloadRequest{Token: "test-token", WalletAddress: "invalid-address"},
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Invalid wallet address format",
		},
		{
			name:         "wallet address too short",
			requestBody:  models.PayloadRequest{Token: "test-token", WalletAddress: "0x123"},
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Invalid wallet address format",
		},
		{
			name:         "wallet address without 0x prefix",
			requestBody:  models.PayloadRequest{Token: "test-token", WalletAddress: "742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0"},
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Invalid wallet address format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBuffer(jsonBody))
			req.RemoteAddr = "192.168.1.100:54321"
			w := httptest.NewRecorder()

			handler.GeneratePayload(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)

			var response models.PayloadResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.False(t, response.Success)
			assert.Equal(t, tt.expectedMsg, response.Message)
			assert.Nil(t, response.Payload)
		})
	}
}

func TestHandler_GeneratePayload_HTTPMethods(t *testing.T) {
	cfg := &config.Config{
		AllowedOrigins: []string{"*"},
	}

	handler := New(nil, nil, cfg)

	tests := []struct {
		method       string
		expectedCode int
	}{
		{"GET", http.StatusMethodNotAllowed},
		{"PUT", http.StatusMethodNotAllowed},
		{"DELETE", http.StatusMethodNotAllowed},
		{"PATCH", http.StatusMethodNotAllowed},
		{"OPTIONS", http.StatusOK}, // CORS preflight
	}

	for _, tt := range tests {
		t.Run("method_"+tt.method, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/generate-payload", nil)
			w := httptest.NewRecorder()

			handler.GeneratePayload(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)

			if tt.method == "OPTIONS" {
				// Check CORS headers
				assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
				assert.Equal(t, "POST, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
				assert.Equal(t, "Content-Type", w.Header().Get("Access-Control-Allow-Headers"))
			}
		})
	}
}

func TestHandler_GeneratePayload_InvalidJSON(t *testing.T) {
	cfg := &config.Config{
		AllowedOrigins: []string{"*"},
	}

	handler := New(nil, nil, cfg)

	tests := []struct {
		name        string
		body        string
		expectedMsg string
	}{
		{
			name:        "invalid JSON syntax",
			body:        `{"token": "test", "walletAddress":}`,
			expectedMsg: "Invalid JSON format",
		},
		{
			name:        "empty body",
			body:        "",
			expectedMsg: "Invalid JSON format",
		},
		{
			name:        "non-JSON content",
			body:        "this is not json",
			expectedMsg: "Invalid JSON format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/generate-payload", bytes.NewBufferString(tt.body))
			req.RemoteAddr = "192.168.1.100:54321"
			w := httptest.NewRecorder()

			handler.GeneratePayload(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)

			var response models.PayloadResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.False(t, response.Success)
			assert.Equal(t, tt.expectedMsg, response.Message)
		})
	}
}

func TestHandler_HealthCheck(t *testing.T) {
	cfg := &config.Config{}
	handler := New(nil, nil, cfg)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler.HealthCheck(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "healthy", response["status"])
}

func TestHandler_CORS_Configuration(t *testing.T) {
	tests := []struct {
		name           string
		allowedOrigins []string
		expectedHeader string
	}{
		{
			name:           "single origin",
			allowedOrigins: []string{"https://example.com"},
			expectedHeader: "https://example.com",
		},
		{
			name:           "multiple origins",
			allowedOrigins: []string{"https://example.com", "https://app.example.com"},
			expectedHeader: "https://example.com,https://app.example.com",
		},
		{
			name:           "wildcard origin",
			allowedOrigins: []string{"*"},
			expectedHeader: "*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				AllowedOrigins: tt.allowedOrigins,
			}

			handler := New(nil, nil, cfg)

			req := httptest.NewRequest("OPTIONS", "/generate-payload", nil)
			w := httptest.NewRecorder()

			handler.GeneratePayload(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, tt.expectedHeader, w.Header().Get("Access-Control-Allow-Origin"))
		})
	}
}

func TestIsValidEthereumAddress(t *testing.T) {
	tests := []struct {
		address string
		valid   bool
	}{
		{"0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0", true},
		{"0x742fa1d5d1f9ee2eea63a90f0a683b95a06e6ec0", true},
		{"0x742FA1D5D1F9EE2EEA63A90F0A683B95A06E6EC0", true},
		{"0x0000000000000000000000000000000000000000", true},
		{"0xffffffffffffffffffffffffffffffffffffffff", true},
		{"742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0", false},    // Missing 0x
		{"0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC", false},   // Too short
		{"0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC00", false}, // Too long
		{"0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6ECG", false},  // Invalid hex
		{"", false},        // Empty
		{"0x", false},      // Just prefix
		{"invalid", false}, // Invalid format
	}

	for _, tt := range tests {
		t.Run("address_"+tt.address, func(t *testing.T) {
			result := isValidEthereumAddress(tt.address)
			assert.Equal(t, tt.valid, result)
		})
	}
}

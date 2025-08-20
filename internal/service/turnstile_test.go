package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/meyskens/go-turnstile"
	"github.com/stretchr/testify/assert"
)

// MockTurnstileClient is a mock implementation of TurnstileClient for testing
type MockTurnstileClient struct {
	shouldSucceed bool
	shouldError   bool
	errorMsg      string
}

// NewMockTurnstileClient creates a new mock client
func NewMockTurnstileClient(shouldSucceed, shouldError bool, errorMsg string) TurnstileClient {
	return &MockTurnstileClient{
		shouldSucceed: shouldSucceed,
		shouldError:   shouldError,
		errorMsg:      errorMsg,
	}
}

// Verify implements the TurnstileClient interface for testing
func (m *MockTurnstileClient) Verify(token, ip string) (*turnstile.Response, error) {
	if m.shouldError {
		return nil, errors.New(m.errorMsg)
	}

	return &turnstile.Response{
		Success: m.shouldSucceed,
	}, nil
}

func TestNewTurnstileService(t *testing.T) {
	siteKey := "test-site-key"

	service := NewTurnstileService(siteKey)

	assert.NotNil(t, service)
	assert.Equal(t, siteKey, service.siteKey)
	assert.NotNil(t, service.client)
}

func TestNewTurnstileServiceWithClient(t *testing.T) {
	siteKey := "test-site-key"
	mockClient := NewMockTurnstileClient(true, false, "")

	service := NewTurnstileServiceWithClient(mockClient, siteKey)

	assert.NotNil(t, service)
	assert.Equal(t, siteKey, service.siteKey)
	assert.Equal(t, mockClient, service.client)
}

func TestTurnstileService_VerifyToken_Success(t *testing.T) {
	mockClient := NewMockTurnstileClient(true, false, "")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	ctx := context.Background()
	err := service.VerifyToken(ctx, "valid-token", "192.168.1.100:54321")

	assert.NoError(t, err)
}

func TestTurnstileService_VerifyToken_VerificationFailed(t *testing.T) {
	mockClient := NewMockTurnstileClient(false, false, "")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	ctx := context.Background()
	err := service.VerifyToken(ctx, "invalid-token", "192.168.1.100:54321")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "turnstile verification unsuccessful")
}

func TestTurnstileService_VerifyToken_ClientError(t *testing.T) {
	mockClient := NewMockTurnstileClient(false, true, "network error")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	ctx := context.Background()
	err := service.VerifyToken(ctx, "test-token", "192.168.1.100:54321")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "turnstile verification failed")
}

func TestTurnstileService_VerifyToken_IPExtraction(t *testing.T) {
	mockClient := NewMockTurnstileClient(true, false, "")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	tests := []struct {
		name       string
		remoteAddr string
		expectErr  bool
		expectedIP string
	}{
		{
			name:       "valid IPv4 with port",
			remoteAddr: "192.168.1.100:54321",
			expectErr:  false,
			expectedIP: "192.168.1.100",
		},
		{
			name:       "valid IPv6 with port",
			remoteAddr: "[2001:db8::1]:8080",
			expectErr:  false,
			expectedIP: "2001:db8::1",
		},
		{
			name:       "localhost with port",
			remoteAddr: "127.0.0.1:45678",
			expectErr:  false,
			expectedIP: "127.0.0.1",
		},
		{
			name:       "invalid format - no port",
			remoteAddr: "192.168.1.100",
			expectErr:  true,
		},
		{
			name:       "invalid format - empty",
			remoteAddr: "",
			expectErr:  true,
		},
		{
			name:       "empty host with port",
			remoteAddr: ":8080",
			expectErr:  false, // IP extraction succeeds, verification will succeed with mock
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			err := service.VerifyToken(ctx, "test-token", tt.remoteAddr)

			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "failed to extract IP address")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTurnstileService_VerifyFromRequest(t *testing.T) {
	mockClient := NewMockTurnstileClient(true, false, "")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	tests := []struct {
		name       string
		remoteAddr string
		expectErr  bool
	}{
		{
			name:       "valid request with IPv4",
			remoteAddr: "192.168.1.100:54321",
			expectErr:  false,
		},
		{
			name:       "invalid request format",
			remoteAddr: "invalid",
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test HTTP request
			req := httptest.NewRequest("POST", "/test", nil)
			req.RemoteAddr = tt.remoteAddr

			ctx := context.Background()
			err := service.VerifyFromRequest(ctx, req, "test-token")

			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "failed to extract IP address")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTurnstileService_VerifyToken_EdgeCases(t *testing.T) {
	tests := []struct {
		name          string
		token         string
		shouldSucceed bool
		shouldError   bool
		errorMsg      string
		expectErr     bool
	}{
		{
			name:          "empty token with successful verification",
			token:         "",
			shouldSucceed: true,
			shouldError:   false,
			expectErr:     false,
		},
		{
			name:          "valid token with failed verification",
			token:         "valid-token",
			shouldSucceed: false,
			shouldError:   false,
			expectErr:     true,
		},
		{
			name:          "token with client error",
			token:         "any-token",
			shouldSucceed: false,
			shouldError:   true,
			errorMsg:      "timeout error",
			expectErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := NewMockTurnstileClient(tt.shouldSucceed, tt.shouldError, tt.errorMsg)
			service := NewTurnstileServiceWithClient(mockClient, "test-key")

			ctx := context.Background()
			err := service.VerifyToken(ctx, tt.token, "192.168.1.100:54321")

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTurnstileService_ContextPropagation(t *testing.T) {
	mockClient := NewMockTurnstileClient(true, false, "")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	// Test with cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Note: Our mock doesn't actually use the context, but in real implementation it would
	err := service.VerifyToken(ctx, "test-token", "192.168.1.100:54321")

	// Should succeed with mock (real implementation might fail with cancelled context)
	assert.NoError(t, err)
}

func TestTurnstileService_RequestIntegration(t *testing.T) {
	mockClient := NewMockTurnstileClient(true, false, "")
	service := NewTurnstileServiceWithClient(mockClient, "test-key")

	// Create various test requests
	requests := []*http.Request{
		httptest.NewRequest("POST", "/test", nil),
		httptest.NewRequest("GET", "/test", nil),
		httptest.NewRequest("PUT", "/test", nil),
	}

	// Set different RemoteAddr values
	remoteAddrs := []string{
		"192.168.1.100:54321",
		"10.0.0.1:8080",
		"127.0.0.1:45678",
	}

	for i, req := range requests {
		req.RemoteAddr = remoteAddrs[i%len(remoteAddrs)]

		t.Run("request_"+req.Method+"_"+req.RemoteAddr, func(t *testing.T) {
			ctx := context.Background()
			err := service.VerifyFromRequest(ctx, req, "test-token")

			// Should succeed with mock client
			assert.NoError(t, err)
		})
	}
}

// Test real client creation (without actually using it)
func TestNewRealTurnstileClient(t *testing.T) {
	siteKey := "test-site-key"

	client := NewRealTurnstileClient(siteKey)

	assert.NotNil(t, client)
	// We can't test the actual functionality without internet, but we can verify it's created
	realClient, ok := client.(*RealTurnstileClient)
	assert.True(t, ok)
	assert.NotNil(t, realClient.client)
}

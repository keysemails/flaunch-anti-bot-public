package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPayloadRequest_JSONSerialization(t *testing.T) {
	tests := []struct {
		name     string
		request  PayloadRequest
		expected string
	}{
		{
			name: "complete request",
			request: PayloadRequest{
				Token:         "test-token",
				WalletAddress: "0x1234567890123456789012345678901234567890",
			},
			expected: `{"token":"test-token","walletAddress":"0x1234567890123456789012345678901234567890"}`,
		},
		{
			name: "empty values",
			request: PayloadRequest{
				Token:         "",
				WalletAddress: "",
			},
			expected: `{"token":"","walletAddress":""}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonData, err := json.Marshal(tt.request)
			require.NoError(t, err)
			assert.JSONEq(t, tt.expected, string(jsonData))
		})
	}
}

func TestPayloadRequest_JSONDeserialization(t *testing.T) {
	tests := []struct {
		name     string
		jsonData string
		expected PayloadRequest
	}{
		{
			name:     "complete request",
			jsonData: `{"token":"test-token","walletAddress":"0x1234567890123456789012345678901234567890"}`,
			expected: PayloadRequest{
				Token:         "test-token",
				WalletAddress: "0x1234567890123456789012345678901234567890",
			},
		},
		{
			name:     "empty values",
			jsonData: `{"token":"","walletAddress":""}`,
			expected: PayloadRequest{
				Token:         "",
				WalletAddress: "",
			},
		},
		{
			name:     "missing fields",
			jsonData: `{}`,
			expected: PayloadRequest{
				Token:         "",
				WalletAddress: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var request PayloadRequest
			err := json.Unmarshal([]byte(tt.jsonData), &request)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, request)
		})
	}
}

func TestPayloadResponse_JSONSerialization(t *testing.T) {
	payload := &Payload{
		Wallet:    "0x1234567890123456789012345678901234567890",
		Deadline:  1640995200,
		Signature: "0xabcdef",
		Signer:    "0x9876543210987654321098765432109876543210",
	}

	tests := []struct {
		name     string
		response PayloadResponse
		expected string
	}{
		{
			name: "success response with payload",
			response: PayloadResponse{
				Success: true,
				Message: "Success",
				Payload: payload,
			},
			expected: `{
				"success": true,
				"message": "Success",
				"payload": {
					"wallet": "0x1234567890123456789012345678901234567890",
					"deadline": 1640995200,
					"signature": "0xabcdef",
					"signer": "0x9876543210987654321098765432109876543210"
				}
			}`,
		},
		{
			name: "error response without payload",
			response: PayloadResponse{
				Success: false,
				Message: "Error occurred",
				Payload: nil,
			},
			expected: `{
				"success": false,
				"message": "Error occurred"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonData, err := json.Marshal(tt.response)
			require.NoError(t, err)
			assert.JSONEq(t, tt.expected, string(jsonData))
		})
	}
}

func TestPayloadResponse_JSONDeserialization(t *testing.T) {
	tests := []struct {
		name     string
		jsonData string
		expected PayloadResponse
	}{
		{
			name: "success response with payload",
			jsonData: `{
				"success": true,
				"message": "Success",
				"payload": {
					"wallet": "0x1234567890123456789012345678901234567890",
					"deadline": 1640995200,
					"signature": "0xabcdef",
					"signer": "0x9876543210987654321098765432109876543210"
				}
			}`,
			expected: PayloadResponse{
				Success: true,
				Message: "Success",
				Payload: &Payload{
					Wallet:    "0x1234567890123456789012345678901234567890",
					Deadline:  1640995200,
					Signature: "0xabcdef",
					Signer:    "0x9876543210987654321098765432109876543210",
				},
			},
		},
		{
			name: "error response without payload",
			jsonData: `{
				"success": false,
				"message": "Error occurred"
			}`,
			expected: PayloadResponse{
				Success: false,
				Message: "Error occurred",
				Payload: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var response PayloadResponse
			err := json.Unmarshal([]byte(tt.jsonData), &response)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, response)
		})
	}
}

func TestPayload_JSONSerialization(t *testing.T) {
	payload := Payload{
		Wallet:    "0x1234567890123456789012345678901234567890",
		Deadline:  1640995200,
		Signature: "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef12",
		Signer:    "0x9876543210987654321098765432109876543210",
	}

	expected := `{
		"wallet": "0x1234567890123456789012345678901234567890",
		"deadline": 1640995200,
		"signature": "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef12",
		"signer": "0x9876543210987654321098765432109876543210"
	}`

	jsonData, err := json.Marshal(payload)
	require.NoError(t, err)
	assert.JSONEq(t, expected, string(jsonData))
}

func TestPayload_JSONDeserialization(t *testing.T) {
	jsonData := `{
		"wallet": "0x1234567890123456789012345678901234567890",
		"deadline": 1640995200,
		"signature": "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef12",
		"signer": "0x9876543210987654321098765432109876543210"
	}`

	expected := Payload{
		Wallet:    "0x1234567890123456789012345678901234567890",
		Deadline:  1640995200,
		Signature: "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef12",
		Signer:    "0x9876543210987654321098765432109876543210",
	}

	var payload Payload
	err := json.Unmarshal([]byte(jsonData), &payload)
	require.NoError(t, err)
	assert.Equal(t, expected, payload)
}

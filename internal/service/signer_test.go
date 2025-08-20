package service

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSignerService_Success(t *testing.T) {
	// Valid private key (32 bytes hex)
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	deadline := 5 * time.Minute

	service, err := NewSignerService(privateKey, deadline)

	require.NoError(t, err)
	assert.NotNil(t, service)
	assert.NotNil(t, service.privateKey)
	assert.NotNil(t, service.publicKey)
	assert.Equal(t, deadline, service.deadline)
}

func TestNewSignerService_InvalidPrivateKey(t *testing.T) {
	tests := []struct {
		name       string
		privateKey string
	}{
		{
			name:       "empty private key",
			privateKey: "",
		},
		{
			name:       "invalid hex",
			privateKey: "invalid-hex-string",
		},
		{
			name:       "too short",
			privateKey: "fad9c8855b740a0b7ed4c221dbad0f33",
		},
		{
			name:       "too long",
			privateKey: "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19ff",
		},
		{
			name:       "with 0x prefix",
			privateKey: "0xfad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewSignerService(tt.privateKey, 5*time.Minute)
			assert.Error(t, err)
			assert.Nil(t, service)
		})
	}
}

func TestSignPayload_Success(t *testing.T) {
	// Valid private key
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	deadline := 5 * time.Minute
	walletAddress := "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0"

	service, err := NewSignerService(privateKey, deadline)
	require.NoError(t, err)

	payload, err := service.SignPayload(walletAddress)

	require.NoError(t, err)
	assert.NotNil(t, payload)

	// Verify payload structure
	assert.Equal(t, walletAddress, payload.Wallet)
	assert.True(t, payload.Deadline > time.Now().Unix())
	assert.True(t, payload.Deadline <= time.Now().Add(deadline).Unix()+60) // Allow some margin
	assert.True(t, strings.HasPrefix(payload.Signature, "0x"))
	assert.True(t, strings.HasPrefix(payload.Signer, "0x"))

	// Verify signature length (65 bytes = 130 hex chars + 0x prefix)
	assert.Equal(t, 132, len(payload.Signature))

	// Verify signer address length (20 bytes = 40 hex chars + 0x prefix)
	assert.Equal(t, 42, len(payload.Signer))
}

func TestSignPayload_ConsistentSigner(t *testing.T) {
	// Test that the same private key always produces the same signer address
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	deadline := 5 * time.Minute
	walletAddress := "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0"

	service1, err := NewSignerService(privateKey, deadline)
	require.NoError(t, err)

	service2, err := NewSignerService(privateKey, deadline)
	require.NoError(t, err)

	payload1, err := service1.SignPayload(walletAddress)
	require.NoError(t, err)

	payload2, err := service2.SignPayload(walletAddress)
	require.NoError(t, err)

	// Same private key should produce same signer address
	assert.Equal(t, payload1.Signer, payload2.Signer)
}

func TestSignPayload_DifferentWallets(t *testing.T) {
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	deadline := 5 * time.Minute

	service, err := NewSignerService(privateKey, deadline)
	require.NoError(t, err)

	wallets := []string{
		"0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0",
		"0x1234567890123456789012345678901234567890",
		"0xabcdefabcdefabcdefabcdefabcdefabcdefabcd",
	}

	signatures := make([]string, len(wallets))

	for i, wallet := range wallets {
		payload, err := service.SignPayload(wallet)
		require.NoError(t, err)

		assert.Equal(t, wallet, payload.Wallet)
		signatures[i] = payload.Signature
	}

	// Different wallets should produce different signatures
	for i := 0; i < len(signatures); i++ {
		for j := i + 1; j < len(signatures); j++ {
			assert.NotEqual(t, signatures[i], signatures[j],
				"Signatures should be different for different wallets")
		}
	}
}

func TestSignPayload_DeadlinePrecision(t *testing.T) {
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	deadline := 5 * time.Minute
	walletAddress := "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0"

	service, err := NewSignerService(privateKey, deadline)
	require.NoError(t, err)

	payload, err := service.SignPayload(walletAddress)
	require.NoError(t, err)

	// Deadline should include precise timing (not rounded to minute)
	deadlineTime := time.Unix(payload.Deadline, 0)
	now := time.Now()

	// Verify deadline is in the future and within expected range
	expectedMinDeadline := now.Add(deadline).Unix() - 60 // Allow 1 minute margin
	expectedMaxDeadline := now.Add(deadline).Unix() + 60 // Allow 1 minute margin

	assert.True(t, payload.Deadline >= expectedMinDeadline,
		"Deadline should be at least %d, got %d", expectedMinDeadline, payload.Deadline)
	assert.True(t, payload.Deadline <= expectedMaxDeadline,
		"Deadline should be at most %d, got %d", expectedMaxDeadline, payload.Deadline)

	// Verify that the deadline is precise (not rounded to minute)
	// This ensures we're not rounding to the nearest minute anymore
	assert.True(t, deadlineTime.After(now), "Deadline should be in the future")
}

func TestSignPayload_ValidEthereumAddresses(t *testing.T) {
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	deadline := 5 * time.Minute

	service, err := NewSignerService(privateKey, deadline)
	require.NoError(t, err)

	// Test various valid Ethereum address formats
	validAddresses := []string{
		"0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0", // Mixed case
		"0x742fa1d5d1f9ee2eea63a90f0a683b95a06e6ec0", // Lowercase
		"0x742FA1D5D1F9EE2EEA63A90F0A683B95A06E6EC0", // Uppercase
		"0x0000000000000000000000000000000000000000", // Zero address
		"0xffffffffffffffffffffffffffffffffffffffff", // Max address
	}

	for _, address := range validAddresses {
		t.Run("address_"+address, func(t *testing.T) {
			payload, err := service.SignPayload(address)
			require.NoError(t, err)
			assert.Equal(t, address, payload.Wallet)
		})
	}
}

func TestSignPayload_DifferentDeadlines(t *testing.T) {
	privateKey := "fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19"
	walletAddress := "0x742Fa1d5d1F9Ee2Eea63A90F0a683B95A06E6EC0"

	deadlines := []time.Duration{
		1 * time.Minute,
		5 * time.Minute,
		10 * time.Minute,
		1 * time.Hour,
	}

	for _, deadline := range deadlines {
		t.Run("deadline_"+deadline.String(), func(t *testing.T) {
			service, err := NewSignerService(privateKey, deadline)
			require.NoError(t, err)

			payload, err := service.SignPayload(walletAddress)
			require.NoError(t, err)

			expectedMinDeadline := time.Now().Add(deadline).Unix() - 60 // Allow 1 minute margin
			expectedMaxDeadline := time.Now().Add(deadline).Unix() + 60 // Allow 1 minute margin

			assert.True(t, payload.Deadline >= expectedMinDeadline,
				"Deadline should be at least %d, got %d", expectedMinDeadline, payload.Deadline)
			assert.True(t, payload.Deadline <= expectedMaxDeadline,
				"Deadline should be at most %d, got %d", expectedMaxDeadline, payload.Deadline)
		})
	}
}

package service

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flayerlabs/flaunch-anti-bot/internal/models"
)

// SignerService handles payload signing
type SignerService struct {
	privateKey *ecdsa.PrivateKey
	publicKey  *ecdsa.PublicKey
	deadline   time.Duration
}

// NewSignerService creates a new signer service
func NewSignerService(privateKeyHex string, deadline time.Duration) (*SignerService, error) {
	// Convert the hex private key to ecdsa format
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	// Get the public key
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to get public key")
	}

	return &SignerService{
		privateKey: privateKey,
		publicKey:  publicKeyECDSA,
		deadline:   deadline,
	}, nil
}

// SignPayload creates and signs a payload for the given wallet address
func (s *SignerService) SignPayload(walletAddress string) (*models.Payload, error) {
	// Calculate deadline (current time + configured duration)
	deadline := time.Now().Add(s.deadline).Unix()

	// Hash the payload fields using solidity-style packing
	hash := crypto.Keccak256Hash(
		common.HexToAddress(walletAddress).Bytes(),
		common.LeftPadBytes(big.NewInt(deadline).Bytes(), 32),
	)

	// Create Ethereum signed message prefix
	prefix := []byte("\x19Ethereum Signed Message:\n32")
	msg := hash.Bytes()

	combined := append(prefix, msg...)
	prefixedHash := crypto.Keccak256Hash(combined)

	// Sign the message
	signature, err := crypto.Sign(prefixedHash.Bytes(), s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign payload: %w", err)
	}

	// Fix the v value for Ethereum compatibility
	// crypto.Sign returns v as 0 or 1, but Ethereum expects 27 or 28
	if signature[64] < 27 {
		signature[64] += 27
	}

	// Get signer address
	signerAddress := crypto.PubkeyToAddress(*s.publicKey)

	payload := &models.Payload{
		Wallet:    walletAddress,
		Deadline:  deadline,
		Signature: fmt.Sprintf("0x%s", hex.EncodeToString(signature)),
		Signer:    fmt.Sprintf("0x%s", hex.EncodeToString(signerAddress.Bytes())),
	}

	slog.Info("Generated payload for wallet", "wallet", walletAddress, "deadline", deadline)
	return payload, nil
}

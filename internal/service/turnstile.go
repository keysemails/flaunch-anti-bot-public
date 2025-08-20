package service

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/meyskens/go-turnstile"
)

// TurnstileClient interface for Turnstile verification operations
type TurnstileClient interface {
	Verify(token, ip string) (*turnstile.Response, error)
}

// RealTurnstileClient wraps the actual go-turnstile library
type RealTurnstileClient struct {
	client *turnstile.Turnstile
}

// NewRealTurnstileClient creates a new real Turnstile client
func NewRealTurnstileClient(siteKey string) TurnstileClient {
	return &RealTurnstileClient{
		client: turnstile.New(siteKey),
	}
}

// Verify implements the TurnstileClient interface
func (r *RealTurnstileClient) Verify(token, ip string) (*turnstile.Response, error) {
	return r.client.Verify(token, ip)
}

// TurnstileService handles Cloudflare Turnstile verification
type TurnstileService struct {
	client  TurnstileClient
	siteKey string
}

// NewTurnstileService creates a new Turnstile service
func NewTurnstileService(siteKey string) *TurnstileService {
	return &TurnstileService{
		client:  NewRealTurnstileClient(siteKey),
		siteKey: siteKey,
	}
}

// NewTurnstileServiceWithClient creates a new Turnstile service with a custom client (for testing)
func NewTurnstileServiceWithClient(client TurnstileClient, siteKey string) *TurnstileService {
	return &TurnstileService{
		client:  client,
		siteKey: siteKey,
	}
}

// VerifyToken verifies a Turnstile token against the provided IP address
func (t *TurnstileService) VerifyToken(ctx context.Context, token, remoteAddr string) error {
	// Extract IP from RemoteAddr
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		slog.Error("Failed to extract IP from RemoteAddr", "remoteAddr", remoteAddr, "error", err)
		return fmt.Errorf("failed to extract IP address: %w", err)
	}

	// Verify the token
	resp, err := t.client.Verify(token, ip)
	if err != nil {
		slog.Error("Turnstile verification failed", "ip", ip, "error", err)
		return fmt.Errorf("turnstile verification failed: %w", err)
	}

	if !resp.Success {
		slog.Warn("Turnstile verification unsuccessful", "ip", ip)
		return fmt.Errorf("turnstile verification unsuccessful")
	}

	slog.Info("Turnstile verification successful", "ip", ip)
	return nil
}

// VerifyFromRequest is a convenience method to verify from an HTTP request
func (t *TurnstileService) VerifyFromRequest(ctx context.Context, r *http.Request, token string) error {
	return t.VerifyToken(ctx, token, r.RemoteAddr)
}

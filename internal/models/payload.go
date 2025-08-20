package models

// PayloadRequest represents the incoming request structure
type PayloadRequest struct {
	Token         string `json:"token"`
	WalletAddress string `json:"walletAddress"`
}

// PayloadResponse represents the response structure
type PayloadResponse struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Payload *Payload `json:"payload,omitempty"`
}

// Payload represents the signed payload data
type Payload struct {
	Wallet    string `json:"wallet"`
	Deadline  int64  `json:"deadline"`
	Signature string `json:"signature"`
	Signer    string `json:"signer"`
}

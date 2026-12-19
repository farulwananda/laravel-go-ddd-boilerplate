package domain

import (
	"context"
	"net/http"
	"time"
)

// Gateway charges customers. DOKU (package doku) is the one in use.
type Gateway interface {
	CreateVirtualAccount(ctx context.Context, request VirtualAccountRequest) (Instruction, error)
	CreateQris(ctx context.Context, request QrisRequest) (Instruction, error)
	// HasBeenPaid asks the gateway whether payment has been paid, for a payment whose notification may have been
	// lost.
	HasBeenPaid(ctx context.Context, payment Payment) (bool, error)
	// ValidNotificationSignature checks that an incoming notification was signed by the gateway.
	ValidNotificationSignature(method, path string, header http.Header, body []byte) bool
}

type VirtualAccountRequest struct {
	Reference      string
	Amount         int64
	Bank           Bank
	CustomerNumber string
	CustomerName   string
	CustomerEmail  string
	ExpiresAt      time.Time
}

type QrisRequest struct {
	Reference string
	Amount    int64
	ExpiresAt time.Time
}

// Instruction is what the customer needs to pay: a virtual account number or a QRIS payload.
type Instruction struct {
	VirtualAccountNumber *string
	QrContent            *string
	ExpiresAt            time.Time
	Payload              Payload
}

// GatewayError means the gateway refused a request or could not be reached. Its message is for logs, not
// customers.
type GatewayError struct {
	Message string
	Err     error
}

func (e *GatewayError) Error() string { return e.Message }
func (e *GatewayError) Unwrap() error { return e.Err }

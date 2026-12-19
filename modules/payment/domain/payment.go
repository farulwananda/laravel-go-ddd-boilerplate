// Package domain holds the Payment module's model, its statuses, and the gateway it charges through.
package domain

import (
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/shared/publicid"
)

type Method string

const (
	VirtualAccount Method = "virtual_account"
	Qris           Method = "qris"
)

var Methods = []Method{VirtualAccount, Qris}

func (m Method) IsValid() bool { return slices.Contains(Methods, m) }

type Bank string

const (
	BCA     Bank = "bca"
	BRI     Bank = "bri"
	Mandiri Bank = "mandiri"
	BNI     Bank = "bni"
)

var Banks = []Bank{BCA, BRI, Mandiri, BNI}

type Status string

const (
	Pending Status = "pending"
	Paid    Status = "paid"
	Failed  Status = "failed"
	Expired Status = "expired"
)

var Statuses = []Status{Pending, Paid, Failed, Expired}

func (s Status) IsValid() bool { return slices.Contains(Statuses, s) }

// Payload is a raw gateway response, kept for support and audits.
type Payload = map[string]any

type Payment struct {
	model.Model
	publicid.Key
	ID                           int64
	OrderID                      int64
	UserID                       int64
	OrderPublicID                string
	UserPublicID                 string
	Reference                    string
	Method                       Method
	Bank                         *Bank
	Amount                       int64
	Status                       Status
	VirtualAccountCustomerNumber *string
	VirtualAccountNumber         *string
	QrContent                    *string
	ExpiresAt                    *time.Time
	PaidAt                       *time.Time
	GatewayPayload               *db.JSON[Payload] `json:"-"`
	CreatedAt                    time.Time
	UpdatedAt                    time.Time
}

// AwaitingPayment reports whether the customer may still pay this payment.
func (p Payment) AwaitingPayment(now time.Time) bool {
	return p.Status == Pending && (p.ExpiresAt == nil || p.ExpiresAt.After(now))
}

// Payload returns the stored gateway response, or nil.
func (p Payment) Payload() Payload {
	if p.GatewayPayload == nil {
		return nil
	}

	return p.GatewayPayload.V
}

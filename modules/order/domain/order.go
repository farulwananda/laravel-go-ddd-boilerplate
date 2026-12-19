// Package domain holds the Order module's models and status rules.
package domain

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/shared/publicid"
)

type Status string

const (
	Pending Status = "pending"
	Paid    Status = "paid"
	Expired Status = "expired"
)

// Statuses lists every status, for filters.
var Statuses = []Status{Pending, Paid, Expired}

// Label is the status as customers read it.
func (s Status) Label() string {
	switch s {
	case Pending:
		return "menunggu pembayaran"
	case Paid:
		return "dibayar"
	case Expired:
		return "kedaluwarsa"
	default:
		return string(s)
	}
}

type Order struct {
	model.Model
	publicid.Key
	ID           int64
	UserID       int64
	UserPublicID string
	Number       string
	Status       Status
	TotalAmount  int64
	ExpiresAt    time.Time
	PaidAt       *time.Time
	Items        []OrderItem `json:"-" model:"has_many"`
	ItemsCount   *int        `json:"-" model:"count"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type OrderItem struct {
	model.Model
	ID              int64
	OrderID         int64
	ProductID       *int64
	ProductPublicID string
	ProductName     string
	UnitPrice       int64
	Quantity        int
	Subtotal        int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewNumber is a new order number, such as ORD261219K3QZ8M.
func NewNumber(now time.Time) string {
	return "ORD" + now.Format("060102") + strings.ToUpper(str.Random(6))
}

// CurrentStatus is the stored status, except that a pending order past its deadline is already expired: orders:expire
// only records it after a grace period, for late payment notifications.
func (o Order) CurrentStatus(now time.Time) Status {
	if o.Status == Pending && !o.ExpiresAt.After(now) {
		return Expired
	}

	return o.Status
}

// Payable reports whether the order may still be paid.
func (o Order) Payable(now time.Time) bool {
	return o.CurrentStatus(now) == Pending
}

// WhereCurrentStatus narrows query to the orders whose CurrentStatus is status.
func WhereCurrentStatus(query *model.Builder[Order], status Status, now time.Time) *model.Builder[Order] {
	switch status {
	case Pending:
		return query.WhereEq("status", Pending).WhereGt("expires_at", now)
	case Expired:
		return query.WhereGroup(func(q *model.Builder[Order]) *model.Builder[Order] {
			return q.WhereEq("status", Expired).OrWhereGroup(func(q *model.Builder[Order]) *model.Builder[Order] {
				return q.WhereEq("status", Pending).WhereLe("expires_at", now)
			})
		})
	default:
		return query.WhereEq("status", status)
	}
}

func (s Status) IsValid() bool {
	return slices.Contains(Statuses, s)
}

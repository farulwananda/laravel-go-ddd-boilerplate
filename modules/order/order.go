// Package order is the public surface of the Order module: its permission, its messages, and what the Payment module
// may read and do with an order. The rest of its implementation lives in the module's subpackages.
package order

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/order/domain"
	"app/shared/messaging"
)

const PermissionView = "orders.view"

// OrderPaid is the message order.paid.v1: an order has been paid.
type OrderPaid struct {
	OrderID string `json:"order_id"`
}

func (OrderPaid) MessageName() string { return "order.paid.v1" }

// OrderExpired is the message order.expired.v1: an unpaid order passed its deadline. It carries the order's lines, so
// Catalog can put the stock back without reading Order's tables.
type OrderExpired struct {
	OrderID string        `json:"order_id"`
	Lines   []ExpiredLine `json:"lines"`
}

// ExpiredLine is a product (by public id) and the quantity an expired order held.
type ExpiredLine struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func (OrderExpired) MessageName() string { return "order.expired.v1" }

// PayableOrder is what the Payment module needs to charge an order.
type PayableOrder struct {
	ID        int64
	PublicID  string
	Number    string
	Amount    int64
	ExpiresAt time.Time
}

// NotPayable means the order cannot be paid (any more); its message is safe to show the customer.
type NotPayable struct {
	Message string
}

func (e *NotPayable) Error() string   { return e.Message }
func (e *NotPayable) StatusCode() int { return http.StatusUnprocessableEntity }

// PayableOrderFor returns the customer's order with publicID if it may still be paid, or *NotPayable.
func PayableOrderFor(ctx context.Context, publicID string, customerID int64) (PayableOrder, error) {
	found, err := model.Query[domain.Order]().WhereEq("public_id", publicID).WhereEq("user_id", customerID).First(ctx)
	if db.IsNotFound(err) {
		return PayableOrder{}, &NotPayable{Message: "Pesanan tidak ditemukan."}
	}
	if err != nil {
		return PayableOrder{}, err
	}

	if now := date.Now(ctx); !found.Payable(now) {
		return PayableOrder{}, &NotPayable{
			Message: fmt.Sprintf("Pesanan %s sudah %s dan tidak bisa dibayar.", found.Number, found.CurrentStatus(now).Label()),
		}
	}

	return PayableOrder{
		ID: found.ID, PublicID: found.PublicID, Number: found.Number, Amount: found.TotalAmount, ExpiresAt: found.ExpiresAt,
	}, nil
}

// MarkPaid marks the order with publicID paid and records OrderPaid in the same transaction. It is idempotent: a paid
// order is left as it is. An expired order is still marked paid, since the customer has paid, but its stock was
// already released, so it is logged for staff to check.
func MarkPaid(ctx context.Context, publicID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		found, err := model.Query[domain.Order]().WhereEq("public_id", publicID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if found.Status == domain.Paid {
			return nil
		}
		if found.Status == domain.Expired {
			slog.WarnContext(ctx, "Order paid after it expired; its stock was already released.", "order", found.Number)
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &found, db.Values{"status": domain.Paid, "paid_at": now}); err != nil {
			return err
		}

		return messaging.Record(ctx, OrderPaid{OrderID: found.PublicID})
	})
}

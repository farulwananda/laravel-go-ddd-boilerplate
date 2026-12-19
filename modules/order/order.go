// Package order is the public surface of the Order module: its permission, its events, and what the Payment module
// may read about an order. Its implementation lives in the module's subpackages.
package order

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/order/domain"
)

const PermissionView = "orders.view"

// OrderPaid is dispatched once an order has been paid.
type OrderPaid struct {
	OrderID int64
}

// OrderExpired is dispatched when an unpaid order ran out of time and its stock went back to the catalog.
type OrderExpired struct {
	OrderID int64
}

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
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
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

// Package listeners lists every event listener and every message handler. Laravel calls only the listeners listed
// here, and the outbox delivers a message only to the handlers listed here.
package listeners

import (
	"context"

	"app/modules/catalog"
	catalogapp "app/modules/catalog/application"
	"app/modules/order"
	orderapp "app/modules/order/application"
	"app/modules/payment"
	paymentapp "app/modules/payment/application"
	"app/shared/messaging"
)

var All = catalogapp.Listeners

// Messages subscribe each module to the messages of the others. A message may go against the dependency arrow
// (payment.succeeded.v1 to Order, order.expired.v1 to Catalog) because it is wired here, outside the modules: a module
// never imports one that depends on it.
var Messages = []messaging.Handler{
	messaging.Handle("order.mark-paid", func(ctx context.Context, e payment.PaymentSucceeded) error {
		return order.MarkPaid(ctx, e.OrderID)
	}),
	messaging.Handle("order.send-paid-email", orderapp.SendOrderPaidEmail),
	messaging.Handle("catalog.release-stock", func(ctx context.Context, e order.OrderExpired) error {
		quantities := make(map[string]int, len(e.Lines))
		for _, line := range e.Lines {
			quantities[line.ProductID] += line.Quantity
		}

		return catalog.ReleaseStock(ctx, quantities)
	}),
	messaging.Handle("payment.expire-pending", paymentapp.ExpirePaymentsOfExpiredOrder),
}

package application

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/payment"
)

var Listeners = []laravel.Listener{
	// A settled payment marks its order paid.
	laravel.Listen(func(ctx context.Context, e payment.PaymentSucceeded) error {
		return MarkPaid(ctx, e.OrderID)
	}),
	// The receipt email is queued, so a slow mail server never holds up the payment notification.
	laravel.ListenQueued(queueOrderPaidEmail),
}

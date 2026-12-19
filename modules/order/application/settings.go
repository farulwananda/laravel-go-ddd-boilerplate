// Package application holds the Order module's use cases: placing, paying and expiring orders.
package application

import (
	"context"
	"time"

	laravel "go.laravel.com"
)

// Settings configure the Order module. The application's services expose them through OrderSettings.
type Settings struct {
	// PaymentWindow is how long a customer has to pay a new order (ORDER_PAYMENT_WINDOW_MINUTES, at least 5).
	PaymentWindow time.Duration
	// ExpiryGrace is the extra wait after an order's deadline before orders:expire releases its stock, for late
	// payment notifications (ORDER_EXPIRY_GRACE_MINUTES).
	ExpiryGrace time.Duration
}

func SettingsFrom(ctx context.Context) Settings {
	return laravel.ServicesOf[interface{ OrderSettings() Settings }](ctx).OrderSettings()
}

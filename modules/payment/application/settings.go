// Package application holds the Payment module's use cases: creating, settling and checking payments.
package application

import (
	"context"
	"time"

	laravel "go.laravel.com"

	"app/modules/payment/domain"
)

// Settings configure the Payment module. The application's services expose them through PaymentSettings.
type Settings struct {
	// Gateway charges customers (DOKU).
	Gateway domain.Gateway
	// Expiry is how long a new payment stays open, never past its order's deadline (DOKU_PAYMENT_EXPIRY_MINUTES).
	Expiry time.Duration
}

func SettingsFrom(ctx context.Context) Settings {
	return laravel.ServicesOf[interface{ PaymentSettings() Settings }](ctx).PaymentSettings()
}

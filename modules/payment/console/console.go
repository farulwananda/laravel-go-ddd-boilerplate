// Package console holds the Payment module's commands.
package console

import (
	"context"

	"go.laravel.com/console"

	"app/modules/payment/application"
)

// CheckPending asks the payment gateway about pending payments whose notification may have been lost.
type CheckPending struct{}

func (*CheckPending) Name() string { return "payments:check-pending" }
func (*CheckPending) Description() string {
	return "Ask the payment gateway about pending payments whose notification may have been lost"
}

func (*CheckPending) Run(ctx context.Context, c *console.Console) error {
	paid, expired, err := application.CheckPending(ctx)
	if err != nil {
		return err
	}
	c.Infof("Settled %d payment(s), expired %d.", paid, expired)

	return nil
}

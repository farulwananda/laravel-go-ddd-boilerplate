// Package console holds the Order module's commands.
package console

import (
	"context"

	"go.laravel.com/console"

	"app/modules/order/application"
)

// ExpireOrders expires unpaid orders whose payment time has passed and puts their stock back.
type ExpireOrders struct{}

func (*ExpireOrders) Name() string { return "orders:expire" }
func (*ExpireOrders) Description() string {
	return "Expire unpaid orders whose payment time has passed and put their stock back"
}

func (*ExpireOrders) Run(ctx context.Context, c *console.Console) error {
	expired, err := application.ExpireOrders(ctx)
	if err != nil {
		return err
	}
	c.Infof("Expired %d order(s).", expired)

	return nil
}

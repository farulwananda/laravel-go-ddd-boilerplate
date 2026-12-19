// Package console holds the Order module's commands.
package console

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/schedule"

	"app/modules/order/application"
)

var Commands = []laravel.Command{&ExpireOrders{}}

func Schedule(s *schedule.Schedule) {
	s.Command("orders:expire").EveryMinute().WithoutOverlapping()
}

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

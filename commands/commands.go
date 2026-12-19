// Package commands lists every console command and the schedule.
package commands

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	authconsole "app/modules/auth/console"
	orderconsole "app/modules/order/console"
	paymentconsole "app/modules/payment/console"
	"app/shared/activity"
)

var All = []laravel.Command{
	&authconsole.SyncRoles{},
	&authconsole.PruneTokens{},
	&orderconsole.ExpireOrders{},
	&paymentconsole.CheckPending{},
	&PruneActivity{},
}

// PruneActivity deletes activity log entries older than a year.
type PruneActivity struct{}

func (*PruneActivity) Name() string        { return "activity:prune" }
func (*PruneActivity) Description() string { return "Delete activity log entries older than a year" }

func (*PruneActivity) Run(ctx context.Context, c *console.Console) error {
	deleted, err := activity.Prune(ctx, 365*24*time.Hour)
	if err != nil {
		return err
	}
	c.Infof("Deleted %d activity log entries.", deleted)

	return nil
}

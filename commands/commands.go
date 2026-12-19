// Package commands lists every console command and the schedule.
package commands

import (
	"context"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/schedule"

	authconsole "app/modules/auth/console"
	orderconsole "app/modules/order/console"
	paymentconsole "app/modules/payment/console"
	"app/shared/activity"
)

var All = slices.Concat(
	authconsole.Commands,
	orderconsole.Commands,
	paymentconsole.Commands,
	[]laravel.Command{&PruneActivity{}},
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	authconsole.Schedule(s)
	orderconsole.Schedule(s)
	paymentconsole.Schedule(s)
	s.Command("activity:prune").Daily()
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

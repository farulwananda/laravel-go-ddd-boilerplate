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
	"app/shared/messaging"
)

var All = slices.Concat(
	authconsole.Commands,
	orderconsole.Commands,
	paymentconsole.Commands,
	[]laravel.Command{&PruneActivity{}, &RelayMessages{}, &PruneMessages{}},
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	authconsole.Schedule(s)
	orderconsole.Schedule(s)
	paymentconsole.Schedule(s)
	s.Command("activity:prune").Daily()
	s.Command("messages:relay").EveryMinute().WithoutOverlapping()
	s.Command("messages:prune").Daily()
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

// RelayMessages hands module messages that a commit could not hand over to their handlers.
type RelayMessages struct{}

func (*RelayMessages) Name() string { return "messages:relay" }
func (*RelayMessages) Description() string {
	return "Relay outbox messages that were not handed to their handlers yet"
}

func (*RelayMessages) Run(ctx context.Context, c *console.Console) error {
	relayed, err := messaging.RelayPending(ctx)
	if err != nil {
		return err
	}
	c.Infof("Relayed %d message(s).", relayed)

	return nil
}

// PruneMessages deletes outbox messages and processed deliveries older than 30 days.
type PruneMessages struct{}

func (*PruneMessages) Name() string { return "messages:prune" }
func (*PruneMessages) Description() string {
	return "Delete relayed outbox messages and processed deliveries older than 30 days"
}

func (*PruneMessages) Run(ctx context.Context, c *console.Console) error {
	deleted, err := messaging.Prune(ctx, messaging.Keep)
	if err != nil {
		return err
	}
	c.Infof("Deleted %d message row(s).", deleted)

	return nil
}

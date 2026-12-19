package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("auth:prune-tokens").Daily()
	s.Command("activity:prune").Daily()
	s.Command("orders:expire").EveryMinute().WithoutOverlapping()
	s.Command("payments:check-pending").EveryFiveMinutes().WithoutOverlapping()
}

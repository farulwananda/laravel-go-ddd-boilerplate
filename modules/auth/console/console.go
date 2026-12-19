// Package console holds the Auth module's console commands.
package console

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/schedule"

	"app/modules/auth/domain"
)

var Commands = []laravel.Command{&SyncRoles{}, &PruneTokens{}}

func Schedule(s *schedule.Schedule) {
	s.Command("auth:prune-tokens").Daily()
}

// SyncRoles makes the roles and permissions tables match the Role type. Run it on every deploy.
type SyncRoles struct{}

func (*SyncRoles) Name() string { return "auth:sync-roles" }
func (*SyncRoles) Description() string {
	return "Make the roles and permissions tables match the Role type (run on every deploy)"
}

func (*SyncRoles) Run(ctx context.Context, c *console.Console) error {
	if err := domain.SyncRolesAndPermissions(ctx); err != nil {
		return err
	}
	c.Info("Roles and permissions are up to date.")

	return nil
}

// PruneTokens deletes access and refresh tokens that expired more than a day ago.
type PruneTokens struct{}

func (*PruneTokens) Name() string        { return "auth:prune-tokens" }
func (*PruneTokens) Description() string { return "Delete tokens that expired more than a day ago" }

func (*PruneTokens) Run(ctx context.Context, c *console.Console) error {
	deleted, err := domain.PruneExpiredTokens(ctx, 24*time.Hour)
	if err != nil {
		return err
	}
	c.Infof("Deleted %d expired tokens.", deleted)

	return nil
}

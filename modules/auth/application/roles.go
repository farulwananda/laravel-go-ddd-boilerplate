package application

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"

	"app/modules/auth/domain"
	"app/shared/activity"
)

var (
	// ErrSuperAdminOnly means only a super admin may grant or take away the super admin role.
	ErrSuperAdminOnly = errors.New("only a super admin may change the super admin role")
	// ErrOwnSuperAdmin means nobody may remove their own super admin role, so the last one cannot lock everyone out.
	ErrOwnSuperAdmin = errors.New("a super admin may not remove their own super admin role")
)

// AssignRoles replaces the user's roles and records the change in the activity log.
func AssignRoles(ctx context.Context, actorID int64, user domain.User, roles []domain.Role) ([]domain.Role, error) {
	actorRoles, err := domain.RolesOf(ctx, actorID)
	if err != nil {
		return nil, err
	}
	oldRoles, err := domain.RolesOf(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	grantsSuperAdmin := slices.Contains(roles, domain.SuperAdmin)
	hasSuperAdmin := slices.Contains(oldRoles, domain.SuperAdmin)
	if grantsSuperAdmin != hasSuperAdmin && !slices.Contains(actorRoles, domain.SuperAdmin) {
		return nil, ErrSuperAdminOnly
	}
	if hasSuperAdmin && !grantsSuperAdmin && actorID == user.ID {
		return nil, ErrOwnSuperAdmin
	}

	return db.TransactionValue(ctx, func(ctx context.Context) ([]domain.Role, error) {
		if err := domain.SyncRolesOf(ctx, user.ID, roles); err != nil {
			return nil, err
		}
		newRoles, err := domain.RolesOf(ctx, user.ID)
		if err != nil {
			return nil, err
		}

		if !slices.Equal(oldRoles, newRoles) {
			err := activity.Record(ctx, activity.Entry{
				Log: "auth", Event: "updated", Description: "roles.updated",
				SubjectType: "user", SubjectID: user.ID,
				Properties: map[string]any{"old": oldRoles, "attributes": newRoles},
			})
			if err != nil {
				return nil, err
			}
		}

		return newRoles, nil
	})
}

package seeders

import (
	"context"

	"app/database/factories"
	"app/modules/auth/domain"
)

// auth seeds the roles, the permissions and local/demo accounts. Every account uses the password "password".
func auth(ctx context.Context) error {
	if err := domain.SyncRolesAndPermissions(ctx); err != nil {
		return err
	}

	staff := []struct {
		email, name string
		role        domain.Role
	}{
		{"superadmin@example.com", "Super Admin", domain.SuperAdmin},
		{"admin@example.com", "Admin", domain.Admin},
		{"catalog@example.com", "Catalog Manager", domain.CatalogManager},
		{"support@example.com", "Support", domain.Support},
	}
	for _, member := range staff {
		user, err := factories.User.Create(ctx, func(user *domain.User) {
			user.Name, user.Email = member.name, member.email
		})
		if err != nil {
			return err
		}
		if err := domain.SyncRolesOf(ctx, user.ID, []domain.Role{member.role}); err != nil {
			return err
		}
	}

	_, err := factories.User.Create(ctx, func(user *domain.User) {
		user.Name, user.Email = "Test User", "test@example.com"
	})

	return err
}

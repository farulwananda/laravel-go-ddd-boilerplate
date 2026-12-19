package factories

import (
	"context"

	"go.laravel.com/factory"

	"app/modules/auth/domain"
)

var User = factory.New(func(fake *factory.Faker) domain.User {
	return domain.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        new(fake.Password()),
	}
})

// WithRole gives each created user role, after making the roles and permissions tables match the Role type.
func WithRole(role domain.Role) *factory.Factory[domain.User] {
	return User.AfterCreating(func(ctx context.Context, user *domain.User) error {
		if err := domain.SyncRolesAndPermissions(ctx); err != nil {
			return err
		}

		return domain.SyncRolesOf(ctx, user.ID, []domain.Role{role})
	})
}

func WithoutPassword(_ *factory.Faker, user *domain.User) {
	user.Password = nil
}

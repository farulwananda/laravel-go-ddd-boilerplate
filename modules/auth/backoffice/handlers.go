package backoffice

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/modules/auth"
	"app/modules/auth/application"
	"app/modules/auth/domain"
	"app/shared/api"
	"app/shared/rules"
)

// me answers the signed-in staff member with their roles and effective permissions, so the admin panel can show
// or hide menus.
func me(r *web.Request) *web.Response {
	user := r.User[domain.User]()

	roles, err := domain.RolesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := domain.PermissionsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, struct {
		userResource
		Permissions []string `json:"permissions"`
	}{newUserResource(*user, roles), permissions})
}

type roleResource struct {
	Name        domain.Role `json:"name"`
	Permissions []string    `json:"permissions"`
}

// listRoles answers the roles and the permissions each one grants. Roles are defined in code (domain.Role).
func listRoles(r *web.Request) *web.Response {
	data := make([]roleResource, 0, len(domain.Roles))
	for _, role := range domain.Roles {
		data = append(data, roleResource{Name: role, Permissions: role.Permissions()})
	}

	return api.OK(r, data)
}

type userFilters struct {
	// Search matches the name or email.
	Search string `json:"search"`
	// Role is a role name; an unknown one is ignored.
	Role domain.Role `json:"role"`
}

func listUsers(r *web.Request) *web.Response {
	filters, err := r.Query[userFilters]()
	if err != nil {
		return web.Fail(err)
	}

	users := model.Query[domain.User]().
		When(filters.Search != "", func(q *model.Builder[domain.User]) *model.Builder[domain.User] {
			return q.WhereGroup(func(q *model.Builder[domain.User]) *model.Builder[domain.User] {
				return q.WhereContains("name", filters.Search).OrWhereGroup(func(q *model.Builder[domain.User]) *model.Builder[domain.User] {
					return q.WhereContains("email", filters.Search)
				})
			})
		}).
		When(filters.Role.IsValid(), func(q *model.Builder[domain.User]) *model.Builder[domain.User] {
			return q.WhereIn("id", domain.UsersWithRole(filters.Role))
		}).
		OrderByDesc("id")

	return api.Paginated(r, users, func(users []domain.User) (any, error) {
		return presentUsers(r, users)
	})
}

func showUser(r *web.Request) *web.Response {
	user, err := model.FromRoute[domain.User](r)
	if err != nil {
		return web.Fail(err)
	}

	roles, err := domain.RolesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newUserResource(user, roles))
}

type assignRolesForm struct {
	Roles []domain.Role `json:"roles"`
}

func (f *assignRolesForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.Roles, "peran", rules.Present, rules.Each("peran", rules.Distinct, rules.In(domain.Roles...))),
	)
}

func updateUserRoles(r *web.Request) *web.Response {
	user, err := model.FromRoute[domain.User](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[assignRolesForm]()
	if err != nil {
		return web.Fail(err)
	}

	roles, err := application.AssignRoles(r, auth.UserID(r), user, form.Roles)
	switch {
	case errors.Is(err, application.ErrSuperAdminOnly):
		return web.Fail(&api.Error{Status: http.StatusForbidden, Message: "Hanya super admin yang bisa mengubah peran super admin."})
	case errors.Is(err, application.ErrOwnSuperAdmin):
		return web.Fail(&api.Error{Status: http.StatusForbidden, Message: "Kamu tidak bisa melepas peran super admin dari akunmu sendiri."})
	case err != nil:
		return web.Fail(err)
	}

	return api.Respond(r, http.StatusOK, "Peran pengguna berhasil diperbarui.", newUserResource(user, roles))
}

func presentUsers(ctx context.Context, users []domain.User) (any, error) {
	ids := make([]int64, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	roles, err := domain.RolesOfUsers(ctx, ids)
	if err != nil {
		return nil, err
	}

	data := make([]userResource, 0, len(users))
	for _, user := range users {
		data = append(data, newUserResource(user, roles[user.ID]))
	}

	return data, nil
}

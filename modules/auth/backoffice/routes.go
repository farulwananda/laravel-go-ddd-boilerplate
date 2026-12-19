// Package backoffice is the Auth module's backoffice channel: staff, users and roles.
package backoffice

import (
	"go.laravel.com/routing"

	"app/modules/auth"
	"app/modules/auth/domain"
)

func Routes(route *routing.Router) {
	route.Get("/me", me).Name("me")

	viewers := route.Middleware(auth.RequirePermission{Permission: domain.PermissionViewUsers})
	viewers.Get("/roles", listRoles).Name("roles.index")
	viewers.Get("/users", listUsers).Name("users.index")
	viewers.Get("/users/{user}", showUser).Name("users.show")

	route.Put("/users/{user}/roles", updateUserRoles).
		Middleware(auth.RequirePermission{Permission: domain.PermissionManageUsers}).
		Name("users.roles.update")
}

// Package routes mounts every module's channels. API versions live only in these prefixes, not in folders.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/modules/auth"
	authbackoffice "app/modules/auth/backoffice"
	authclient "app/modules/auth/client"
	catalogbackoffice "app/modules/catalog/backoffice"
	catalogclient "app/modules/catalog/client"
	"app/shared/api"
)

func API(route *routing.Router, cfg *config.Config) {
	client := route.Prefix("/v1").Middleware(api.RequireAppKey{})
	authclient.Routes(client)
	catalogclient.Routes(client)

	backoffice := route.Prefix("/backoffice/v1").Name("backoffice.").
		Middleware(api.RequireAppKey{}, auth.AccessToken, auth.RequirePermission{Permission: auth.PermissionAccessBackoffice})
	authbackoffice.Routes(backoffice)
	catalogbackoffice.Routes(backoffice)

	_ = route.Prefix("/webhooks").Name("webhooks.")
}

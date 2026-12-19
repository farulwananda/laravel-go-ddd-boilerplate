// Package client is the Auth module's client channel: registration, sign-in and the signed-in customer.
package client

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/auth"
	"app/modules/auth/domain"
)

var throttle = middleware.Throttle{Limit: rate.PerMinute(10), Bucket: "auth"}

var refreshToken = laravelauth.Via(func(r *web.Request) (*domain.User, error) {
	return domain.UserFromToken(r, r.BearerToken(), domain.AbilityRefresh)
})

func Routes(route *routing.Router) {
	// Laravel builds reset links from the route named exactly "password.reset", so it stays outside the "auth."
	// name group. The email points at the frontend instead (see frontendResetURL)...
	route.Get("/auth/reset-password/{token}", resetLink).Name("password.reset")

	route.Prefix("/auth").Name("auth.").Group(func(route *routing.Router) {
		guest := route.Middleware(throttle)
		guest.Post("/register", register).Name("register")
		guest.Post("/login", login).Name("login")
		guest.Post("/google", loginWithGoogle).Name("google")
		guest.Post("/forgot-password", forgotPassword).Name("password.forgot")
		guest.Post("/reset-password", resetPassword).Name("password.reset.store")

		route.Post("/refresh", refresh).Middleware(throttle, refreshToken).Name("refresh")

		signedIn := route.Middleware(auth.AccessToken)
		signedIn.Get("/me", me).Name("me")
		signedIn.Post("/logout", logout).Name("logout")
	})
}

func resetLink(*web.Request) *web.Response {
	return web.Abort(http.StatusNotFound)
}

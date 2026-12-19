// Package auth is the public surface of the Auth module: the middleware other modules' routes use, the signed-in
// user and customer details. Its implementation lives in the module's subpackages.
package auth

import (
	"context"
	"net/http"
	"strconv"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/auth/domain"
	"app/shared/api"
)

// PermissionAccessBackoffice is required for every backoffice route.
const PermissionAccessBackoffice = domain.PermissionAccessBackoffice

// AccessToken signs the request in with an access token (Authorization: Bearer); a refresh token is refused.
var AccessToken = laravelauth.Via(func(r *web.Request) (*domain.User, error) {
	return domain.UserFromToken(r, r.BearerToken(), domain.AbilityAccess)
})

// RequirePermission answers 403 unless one of the signed-in user's roles grants Permission. List it after
// AccessToken.
type RequirePermission struct {
	Permission string
}

func (m RequirePermission) Handle(r *web.Request, next web.Next) *web.Response {
	allowed, err := domain.HasPermission(r, UserID(r), m.Permission)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Fail(&api.Error{Status: http.StatusForbidden, Message: api.GenericMessage(http.StatusForbidden)})
	}

	return next(r)
}

// UserID is the signed-in user's id, or 0 for a guest.
func UserID(ctx context.Context) int64 {
	id, _ := strconv.ParseInt(laravelauth.ID(ctx), 10, 64)

	return id
}

// Customer is what other modules may know about a customer.
type Customer struct {
	ID       int64
	PublicID string
	Name     string
	Email    string
}

// FindCustomer returns the customer with id.
func FindCustomer(ctx context.Context, id int64) (Customer, error) {
	user, err := model.Find[domain.User](ctx, id)
	if err != nil {
		return Customer{}, err
	}

	return Customer{ID: user.ID, PublicID: user.PublicID, Name: user.Name, Email: user.Email}, nil
}

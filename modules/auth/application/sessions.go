package application

import (
	"context"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/web"

	"app/modules/auth/domain"
)

// Logout revokes the access token and the other token of its pair.
func Logout(ctx context.Context, accessToken string) error {
	token, err := domain.FindToken(ctx, accessToken, domain.AbilityAccess)
	if err != nil {
		return err
	}

	return domain.RevokeSession(ctx, token)
}

// ResetPassword sets a new password with a reset token from the email and revokes every API token of the user.
func ResetPassword(r *web.Request, email, token, password string) error {
	user, err := laravelauth.ResetPassword[domain.User](r, email, token, password)
	if err != nil {
		return err
	}

	return domain.RevokeAllTokens(context.Context(r), user.ID)
}

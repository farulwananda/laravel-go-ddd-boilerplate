package client

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/modules/auth/application"
	"app/modules/auth/domain"
	"app/shared/api"
)

type userResource struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	EmailVerifiedAt *string `json:"email_verified_at"`
	HasPassword     bool    `json:"has_password"`
	CreatedAt       string  `json:"created_at"`
}

func newUserResource(user domain.User) userResource {
	return userResource{
		ID:              user.PublicID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: api.OptionalTime(user.EmailVerifiedAt),
		HasPassword:     user.Password != nil,
		CreatedAt:       api.Time(user.CreatedAt),
	}
}

type tokenPairResource struct {
	TokenType             string       `json:"token_type"`
	AccessToken           string       `json:"access_token"`
	AccessTokenExpiresAt  string       `json:"access_token_expires_at"`
	ExpiresIn             int64        `json:"expires_in"`
	RefreshToken          string       `json:"refresh_token"`
	RefreshTokenExpiresAt string       `json:"refresh_token_expires_at"`
	User                  userResource `json:"user"`
}

func newTokenPairResource(r *web.Request, pair application.TokenPair) tokenPairResource {
	return tokenPairResource{
		TokenType:             "Bearer",
		AccessToken:           pair.AccessToken,
		AccessTokenExpiresAt:  api.Time(pair.AccessTokenExpiresAt),
		ExpiresIn:             pair.AccessTokenExpiresAt.Unix() - date.Now(r).Unix(),
		RefreshToken:          pair.RefreshToken,
		RefreshTokenExpiresAt: api.Time(pair.RefreshTokenExpiresAt),
		User:                  newUserResource(pair.User),
	}
}

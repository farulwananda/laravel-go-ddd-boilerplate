package application

import (
	"context"
	"time"

	laravel "go.laravel.com"
)

// Settings configure the Auth module. The application's services expose them through AuthSettings.
type Settings struct {
	// AccessTokenTTL is how long an access token works (AUTH_ACCESS_TOKEN_MINUTES).
	AccessTokenTTL time.Duration
	// RefreshTokenTTL is how long a refresh token works (AUTH_REFRESH_TOKEN_MINUTES).
	RefreshTokenTTL time.Duration
	// FrontendURL is where password reset links point (FRONTEND_URL).
	FrontendURL string
	// GoogleUserInfoURL is Google's OpenID userinfo endpoint.
	GoogleUserInfoURL string
}

// SettingsFrom returns the settings of the application ctx carries.
func SettingsFrom(ctx context.Context) Settings {
	return laravel.ServicesOf[interface{ AuthSettings() Settings }](ctx).AuthSettings()
}

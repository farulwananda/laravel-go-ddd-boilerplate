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
	// GoogleClientID is the OAuth client id Google ID tokens must be issued to (GOOGLE_CLIENT_ID). Empty refuses
	// every Google login.
	GoogleClientID string
}

// SettingsFrom returns the settings of the application ctx carries.
func SettingsFrom(ctx context.Context) Settings {
	return laravel.ServicesOf[interface{ AuthSettings() Settings }](ctx).AuthSettings()
}

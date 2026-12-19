// Package services builds the settings and clients every part of the application shares, from the environment.
// Each package that needs settings reads them through its own SettingsFrom, so no module imports this package.
package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	authapp "app/modules/auth/application"
	orderapp "app/modules/order/application"
	"app/shared/api"
)

type Services struct {
	API   api.Settings
	Auth  authapp.Settings
	Order orderapp.Settings
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		API: api.Settings{
			APIKey:              env.String("API_KEY"),
			AllowedOrigins:      env.List("CORS_ALLOWED_ORIGINS"),
			TrustedHosts:        lower(env.List("APP_TRUSTED_HOSTS")),
			HSTS:                env.Bool("SECURITY_HEADERS_HSTS", true),
			IdempotencyStore:    env.String("IDEMPOTENCY_STORE"),
			IdempotencyLifetime: time.Duration(max(60, env.Int("IDEMPOTENCY_LIFETIME_SECONDS", 86400))) * time.Second,
			IdempotencyLock:     time.Duration(max(1, env.Int("IDEMPOTENCY_LOCK_SECONDS", 30))) * time.Second,
		},
		Auth: authapp.Settings{
			AccessTokenTTL:    time.Duration(env.Int("AUTH_ACCESS_TOKEN_MINUTES", 15)) * time.Minute,
			RefreshTokenTTL:   time.Duration(env.Int("AUTH_REFRESH_TOKEN_MINUTES", 43200)) * time.Minute,
			FrontendURL:       strings.TrimRight(env.String("FRONTEND_URL", "http://localhost:3000"), "/"),
			GoogleUserInfoURL: "https://www.googleapis.com/oauth2/v3/userinfo",
		},
		Order: orderapp.Settings{
			PaymentWindow: time.Duration(max(5, env.Int("ORDER_PAYMENT_WINDOW_MINUTES", 60))) * time.Minute,
			ExpiryGrace:   time.Duration(max(0, env.Int("ORDER_EXPIRY_GRACE_MINUTES", 5))) * time.Minute,
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) APISettings() api.Settings        { return s.API }
func (s *Services) AuthSettings() authapp.Settings   { return s.Auth }
func (s *Services) OrderSettings() orderapp.Settings { return s.Order }

func lower(values []string) []string {
	for i, value := range values {
		values[i] = strings.ToLower(value)
	}

	return values
}

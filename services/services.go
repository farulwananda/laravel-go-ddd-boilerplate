// Package services builds the settings and clients every part of the application shares, from the environment.
// Each package that needs settings reads them through its own SettingsFrom, so no module imports this package.
package services

import (
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/listeners"
	authapp "app/modules/auth/application"
	orderapp "app/modules/order/application"
	paymentapp "app/modules/payment/application"
	"app/modules/payment/doku"
	paymentdomain "app/modules/payment/domain"
	"app/shared/api"
	"app/shared/messaging"
)

type Services struct {
	API     api.Settings
	Auth    authapp.Settings
	Order   orderapp.Settings
	Payment paymentapp.Settings
	// Messages are the handlers the outbox delivers each module message to.
	Messages []messaging.Handler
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
			AccessTokenTTL:  time.Duration(env.Int("AUTH_ACCESS_TOKEN_MINUTES", 15)) * time.Minute,
			RefreshTokenTTL: time.Duration(env.Int("AUTH_REFRESH_TOKEN_MINUTES", 43200)) * time.Minute,
			FrontendURL:     strings.TrimRight(env.String("FRONTEND_URL", "http://localhost:3000"), "/"),
			GoogleClientID:  env.String("GOOGLE_CLIENT_ID"),
		},
		Order: orderapp.Settings{
			PaymentWindow: time.Duration(max(5, env.Int("ORDER_PAYMENT_WINDOW_MINUTES", 60))) * time.Minute,
			ExpiryGrace:   time.Duration(max(0, env.Int("ORDER_EXPIRY_GRACE_MINUTES", 5))) * time.Minute,
		},
		Payment: paymentapp.Settings{
			Gateway: doku.New(doku.Config{
				BaseURL:              env.String("DOKU_BASE_URL", "https://api-sandbox.doku.com"),
				ClientID:             env.String("DOKU_CLIENT_ID"),
				ClientSecret:         env.String("DOKU_CLIENT_SECRET"),
				PrivateKey:           env.String("DOKU_PRIVATE_KEY_PATH"),
				PrivateKeyPassphrase: env.String("DOKU_PRIVATE_KEY_PASSPHRASE"),
				PartnerServiceIDs: map[paymentdomain.Bank]string{
					paymentdomain.BCA:     env.String("DOKU_VA_BCA_PARTNER_SERVICE_ID"),
					paymentdomain.BRI:     env.String("DOKU_VA_BRI_PARTNER_SERVICE_ID"),
					paymentdomain.Mandiri: env.String("DOKU_VA_MANDIRI_PARTNER_SERVICE_ID"),
					paymentdomain.BNI:     env.String("DOKU_VA_BNI_PARTNER_SERVICE_ID"),
				},
				QrisMerchantID: env.String("DOKU_QRIS_MERCHANT_ID"),
				QrisTerminalID: env.String("DOKU_QRIS_TERMINAL_ID"),
				QrisPostalCode: env.String("DOKU_QRIS_POSTAL_CODE"),
			}),
			Expiry: time.Duration(max(1, env.Int("DOKU_PAYMENT_EXPIRY_MINUTES", 60))) * time.Minute,
		},
		Messages: listeners.Messages,
	}
}

func (s *Services) APISettings() api.Settings            { return s.API }
func (s *Services) AuthSettings() authapp.Settings       { return s.Auth }
func (s *Services) OrderSettings() orderapp.Settings     { return s.Order }
func (s *Services) PaymentSettings() paymentapp.Settings { return s.Payment }
func (s *Services) MessageHandlers() []messaging.Handler { return s.Messages }

func lower(values []string) []string {
	for i, value := range values {
		values[i] = strings.ToLower(value)
	}

	return values
}

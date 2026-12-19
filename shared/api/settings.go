package api

import (
	"context"
	"time"

	laravel "go.laravel.com"
)

// Settings configure the shared middleware. The application's services expose them through APISettings.
type Settings struct {
	// APIKey is the key the app's own clients send in X-Api-Key (API_KEY). Empty refuses every request.
	APIKey string
	// AllowedOrigins are the browser origins that may call the API (CORS_ALLOWED_ORIGINS).
	AllowedOrigins []string
	// TrustedHosts are the hosts this API answers on, `*.example.com` covering subdomains (APP_TRUSTED_HOSTS).
	// Empty allows any host: set it in production.
	TrustedHosts []string
	// HSTS adds Strict-Transport-Security to secure requests (SECURITY_HEADERS_HSTS).
	HSTS bool
	// IdempotencyStore is the cache store for replayed responses and their locks; empty uses the default store.
	IdempotencyStore string
	// IdempotencyLifetime is how long a replayable response is kept.
	IdempotencyLifetime time.Duration
	// IdempotencyLock is the longest a request may hold its key's lock.
	IdempotencyLock time.Duration
}

// SettingsFrom returns the settings of the application ctx carries.
func SettingsFrom(ctx context.Context) Settings {
	return laravel.ServicesOf[interface{ APISettings() Settings }](ctx).APISettings()
}

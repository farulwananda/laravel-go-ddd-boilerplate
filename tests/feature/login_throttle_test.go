package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/modules/auth/domain"
	"app/tests"
)

func failedLogin(client *laraveltest.Client, email, peer, forwardedFor string) *webtest.Response {
	return client.WithIP(peer).WithHeader("X-Forwarded-For", forwardedFor).PostJSON("/api/v1/auth/login", map[string]any{
		"email": email, "password": "salah", "device_name": "web",
	})
}

func TestLoginAttemptsAreLimitedPerEmailWhateverTheirAddress(t *testing.T) {
	client := tests.App(t)
	client.Create(factories.User, func(u *domain.User) { u.Email = "sari@example.com" })

	for i := range 5 {
		failedLogin(client, "sari@example.com", fmt.Sprintf("203.0.113.%d", i+1), "").AssertUnprocessable()
	}

	failedLogin(client, "SARI@example.com", "203.0.113.6", "").AssertTooManyRequests().AssertHeaderPresent("Retry-After")
	failedLogin(client, "sarí@example.com", "203.0.113.6", "").AssertTooManyRequests()
	failedLogin(client, "budi@example.com", "203.0.113.6", "").AssertUnprocessable()
}

func TestClientsBehindATrustedProxyAreCountedApart(t *testing.T) {
	client := tests.App(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8, 192.168.0.1"}))

	// The proxy appends the address it saw; whatever the client sent before it doesn't count.
	for i := range 10 {
		failedLogin(client, fmt.Sprintf("user%d@example.com", i), "10.0.0.2", fmt.Sprintf("198.51.100.%d, 203.0.113.7", i+1)).
			AssertUnprocessable()
	}

	failedLogin(client, "user10@example.com", "10.0.0.2", "203.0.113.7").AssertTooManyRequests()
	failedLogin(client, "user11@example.com", "10.0.0.2", "203.0.113.8").AssertUnprocessable()
}

func TestForwardedAddressesFromAnUntrustedPeerAreIgnored(t *testing.T) {
	for _, proxies := range []string{"", "10.0.0.0/8"} {
		t.Run("TRUSTED_PROXIES="+proxies, func(t *testing.T) {
			client := tests.App(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": proxies}))

			for i := range 10 {
				failedLogin(client, fmt.Sprintf("user%d@example.com", i), "192.0.2.1", fmt.Sprintf("203.0.113.%d", i+1)).
					AssertUnprocessable()
			}

			failedLogin(client, "user10@example.com", "192.0.2.1", "203.0.113.11").AssertTooManyRequests()
		})
	}
}

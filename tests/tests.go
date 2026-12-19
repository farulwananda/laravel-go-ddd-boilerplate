package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	authapp "app/modules/auth/application"
	"app/modules/auth/domain"
	"app/shared/api"
)

// APIKey is the app key every test application accepts.
const APIKey = "test-api-key"

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"API_KEY":              APIKey,
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DATABASE_URL":         "sqlite:storage/database.sqlite",
			"FEATURE_STORE":        "memory",
			"FRONTEND_URL":         "https://app.example.test",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// App is a client that sends the app key, as the frontend does.
func App(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return New(t, with...).WithHeader(api.HeaderAPIKey, APIKey)
}

// SignIn returns a copy of client that sends a real access token for user.
func SignIn(t testing.TB, client *laraveltest.Client, user domain.User) *laraveltest.Client {
	t.Helper()

	pair, err := authapp.IssueTokenPair(client.Context(), user, "test", "")
	if err != nil {
		t.Fatal(err)
	}

	return client.WithToken(pair.AccessToken)
}

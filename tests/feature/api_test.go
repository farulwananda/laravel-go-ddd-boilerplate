package feature_test

import (
	"testing"

	"app/tests"
)

func TestHealthCheckNeedsNoAppKey(t *testing.T) {
	tests.New(t).Get("/up").AssertOK()
}

func TestClientRoutesRejectAMissingAppKey(t *testing.T) {
	tests.New(t).GetJSON("/api/v1/auth/me").
		AssertUnauthorized().
		AssertJSONPath("success", false).
		AssertJSONPath("code", 401).
		AssertJSONPath("message", "Aplikasi ini tidak dikenali. Muat ulang halaman lalu coba lagi.")
}

func TestClientRoutesRejectAWrongAppKey(t *testing.T) {
	tests.New(t).WithHeader("X-Api-Key", "wrong").GetJSON("/api/v1/auth/me").AssertUnauthorized()
}

func TestUnknownRoutesAnswerInIndonesian(t *testing.T) {
	tests.App(t).GetJSON("/api/v1/nothing-here").
		AssertNotFound().
		AssertJSONPath("success", false).
		AssertJSONPath("code", 404).
		AssertJSONPathWhere("server_time", func(v string) bool { return len(v) == len("2006-01-02 15:04:05") })
}

func TestResponsesCarrySecurityHeaders(t *testing.T) {
	tests.New(t).GetJSON("/api/v1/auth/me").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("X-Frame-Options", "DENY").
		AssertHeaderPresent("Referrer-Policy").
		AssertHeaderPresent("Permissions-Policy")
}

func TestValidationErrorsUseTheEnvelope(t *testing.T) {
	tests.App(t).PostJSON("/api/v1/auth/login", map[string]any{}).
		AssertUnprocessable().
		AssertJSONPath("success", false).
		AssertJSONPath("message", "Ada data yang perlu diperbaiki.").
		AssertJSONPath("data.email.0", "Email wajib diisi.")
}

// TestValidationMessagesAreIndonesian sends empty or malformed input to every form, so a rule without an
// Indonesian message shows up as Laravel's English default.
func TestValidationMessagesAreIndonesian(t *testing.T) {
	client := tests.App(t)
	forms := map[string]map[string]any{
		"/api/v1/auth/register":        {"email": "bukan-email", "password": "x", "name": 5},
		"/api/v1/auth/login":           {"email": "bukan-email", "device_name": []string{"x"}},
		"/api/v1/auth/google":          {},
		"/api/v1/auth/forgot-password": {"email": "bukan-email"},
		"/api/v1/auth/reset-password":  {"password": "x", "password_confirmation": "y"},
	}

	for path, body := range forms {
		res := client.PostJSON(path, body).AssertUnprocessable()
		for _, english := range []string{"The ", " must ", " field", "is required", "invalid"} {
			res.AssertDontSee(english)
		}
	}
}

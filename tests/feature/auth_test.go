package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	authapp "app/modules/auth/application"
	"app/modules/auth/domain"
	"app/tests"
)

func TestRegisteringReturnsATokenPair(t *testing.T) {
	client := tests.App(t)

	pair := client.PostJSON("/api/v1/auth/register", map[string]any{
		"name":                  "Budi",
		"email":                 "Budi@Example.com",
		"password":              "rahasia123",
		"password_confirmation": "rahasia123",
		"device_name":           "iphone",
	}).
		AssertCreated().
		AssertJSONPath("message", "Pendaftaran berhasil.").
		AssertJSONPath("data.token_type", "Bearer").
		AssertJSONPath("data.user.email", "budi@example.com").
		AssertJSONPath("data.user.has_password", true).
		JSON[struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}]().Data

	client.WithToken(pair.AccessToken).GetJSON("/api/v1/auth/me").AssertOK().AssertJSONPath("data.email", "budi@example.com")
	client.WithToken(pair.RefreshToken).PostJSON("/api/v1/auth/refresh", nil).AssertOK()
}

func TestRegisteringRejectsATakenEmailAndAWrongConfirmation(t *testing.T) {
	client := tests.App(t)
	client.Create(factories.User, func(u *domain.User) { u.Email = "budi@example.com" })

	client.PostJSON("/api/v1/auth/register", map[string]any{
		"name":                  "Budi",
		"email":                 "budi@example.com",
		"password":              "rahasia123",
		"password_confirmation": "beda",
		"device_name":           "iphone",
	}).
		AssertUnprocessable().
		AssertJSONPath("data.email.0", "Email sudah dipakai.").
		AssertJSONPath("data.password.0", "Konfirmasi kata sandi tidak sama.")
}

func TestLoggingIn(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": strings.ToUpper(user.Email), "password": "password", "device_name": "web",
	}).
		AssertOK().
		AssertJSONPath("message", "Berhasil masuk.").
		AssertJSONPath("data.user.id", user.PublicID)
}

func TestLoggingInWithAWrongPassword(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": "salah", "device_name": "web",
	}).
		AssertUnprocessable().
		AssertJSONPath("data.email.0", "Email atau kata sandi salah.")
}

func TestAnAccountWithoutPasswordCannotLogInWithOne(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User.State(factories.WithoutPassword))

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": "password", "device_name": "web",
	}).AssertUnprocessable()
}

func TestMeNeedsAnAccessToken(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)

	client.GetJSON("/api/v1/auth/me").AssertUnauthorized()
	client.WithToken("bukan-token").GetJSON("/api/v1/auth/me").AssertUnauthorized()
	tests.SignIn(t, client, user).GetJSON("/api/v1/auth/me").
		AssertOK().
		AssertJSONPath("data.email", user.Email)
}

func TestRefreshingRotatesTheRefreshToken(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)
	pair, err := authapp.IssueTokenPair(client.Context(), user, "web", "")
	if err != nil {
		t.Fatal(err)
	}

	// An access token is not a refresh token...
	client.WithToken(pair.AccessToken).PostJSON("/api/v1/auth/refresh", nil).AssertUnauthorized()

	client.WithToken(pair.RefreshToken).PostJSON("/api/v1/auth/refresh", nil).
		AssertOK().
		AssertJSONPathWhere("data.refresh_token", func(v string) bool { return v != pair.RefreshToken })

	// The old pair is revoked and cannot be reused.
	client.WithToken(pair.RefreshToken).PostJSON("/api/v1/auth/refresh", nil).AssertUnauthorized()
	client.WithToken(pair.AccessToken).GetJSON("/api/v1/auth/me").AssertUnauthorized()
}

func TestLoggingOutRevokesTheSession(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)
	pair, err := authapp.IssueTokenPair(client.Context(), user, "web", "")
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(pair.AccessToken).PostJSON("/api/v1/auth/logout", nil).
		AssertOK().
		AssertJSONPath("message", "Berhasil keluar.")

	client.WithToken(pair.AccessToken).GetJSON("/api/v1/auth/me").AssertUnauthorized()
	client.WithToken(pair.RefreshToken).PostJSON("/api/v1/auth/refresh", nil).AssertUnauthorized()
}

func TestLoggingInWithGoogleCreatesAVerifiedUser(t *testing.T) {
	client := tests.App(t)
	httpclienttest.New(client).Respond("googleapis.com/*", httpclienttest.JSON(map[string]string{
		"sub": "google-123", "email": "Sari@Gmail.com", "name": "Sari",
	}))

	client.PostJSON("/api/v1/auth/google", map[string]any{"access_token": "ya29.token", "device_name": "web"}).
		AssertOK().
		AssertJSONPath("data.user.email", "sari@gmail.com").
		AssertJSONPath("data.user.has_password", false)

	client.AssertDatabaseHas("users", db.Values{"email": "sari@gmail.com", "google_id": "google-123"})
}

func TestLoggingInWithGoogleLinksAnExistingAccount(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)
	httpclienttest.New(client).Respond("googleapis.com/*", httpclienttest.JSON(map[string]string{
		"sub": "google-456", "email": user.Email,
	}))

	client.PostJSON("/api/v1/auth/google", map[string]any{"access_token": "ya29.token", "device_name": "web"}).
		AssertOK().
		AssertJSONPath("data.user.id", user.PublicID)

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "google_id": "google-456"})
}

func TestLoggingInWithAnInvalidGoogleToken(t *testing.T) {
	client := tests.App(t)
	httpclienttest.New(client).Respond("googleapis.com/*", httpclienttest.Status(401))

	client.PostJSON("/api/v1/auth/google", map[string]any{"access_token": "kedaluwarsa", "device_name": "web"}).
		AssertUnprocessable().
		AssertJSONPath("data.access_token.0", "Login Google gagal atau sudah kedaluwarsa. Coba masuk dengan Google lagi.")
}

func TestForgotPasswordMailsAFrontendLink(t *testing.T) {
	client := tests.App(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/forgot-password", map[string]any{"email": user.Email}).
		AssertOK().
		AssertJSONPath("message", "Jika email terdaftar, link untuk mengatur ulang kata sandi sudah dikirim.")

	emails.AssertQueued(func(m authapp.ResetPasswordMail, email mail.QueuedEmail) bool {
		return email.HasTo(user.Email) && strings.HasPrefix(m.URL, "https://app.example.test/reset-password?")
	})
}

func TestForgotPasswordDoesNotRevealUnknownEmails(t *testing.T) {
	client := tests.App(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/v1/auth/forgot-password", map[string]any{"email": "tidakada@example.com"}).AssertOK()

	emails.AssertNothingSent()
}

func TestResettingThePasswordRevokesEveryToken(t *testing.T) {
	client := tests.App(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	signedIn := tests.SignIn(t, client, user)

	client.PostJSON("/api/v1/auth/forgot-password", map[string]any{"email": user.Email}).AssertOK()
	sent := emails.Queued[authapp.ResetPasswordMail]()
	if len(sent) != 1 {
		t.Fatalf("expected one reset mail, got %d", len(sent))
	}
	token := resetToken(t, sent[0].Mailable.URL)

	client.PostJSON("/api/v1/auth/reset-password", map[string]any{
		"token": token, "email": user.Email, "password": "barubaru1", "password_confirmation": "barubaru1",
	}).
		AssertOK().
		AssertJSONPath("message", "Kata sandi berhasil diubah. Silakan masuk dengan kata sandi baru.")

	signedIn.GetJSON("/api/v1/auth/me").AssertUnauthorized()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": "barubaru1", "device_name": "web",
	}).AssertOK()
}

func TestResettingWithAnInvalidToken(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/reset-password", map[string]any{
		"token": "salah", "email": user.Email, "password": "barubaru1", "password_confirmation": "barubaru1",
	}).
		AssertUnprocessable().
		AssertJSONPath("data.email.0", "Link atur ulang kata sandi tidak valid atau sudah kedaluwarsa. Minta link baru.")
}

func resetToken(t *testing.T, link string) string {
	t.Helper()

	parsed, err := url.Parse(link)
	if err != nil || parsed.Query().Get("token") == "" {
		t.Fatalf("no token in reset link %q", link)
	}

	return parsed.Query().Get("token")
}

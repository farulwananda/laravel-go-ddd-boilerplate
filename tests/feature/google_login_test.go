package feature_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

const (
	googleClientID = "our-app.apps.googleusercontent.com"
	googleKeysURL  = "www.googleapis.com/oauth2/v3/certs"
)

// googleKey signs ID tokens as Google would; made once since making one is slow.
var googleKey = sync.OnceValue(newRSAKey)

func newRSAKey() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}

	return key
}

// googleApp is an app with a Google client id, against a Google that publishes googleKey.
func googleApp(t *testing.T) *laraveltest.Client {
	client := tests.App(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": googleClientID}))
	fakeGoogleKeys(client)

	return client
}

func fakeGoogleKeys(client *laraveltest.Client) {
	public := googleKey().PublicKey
	httpclienttest.New(client).PreventStrayRequests().Respond(googleKeysURL, httpclienttest.JSON(map[string]any{
		"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "google-key",
			"n": base64.RawURLEncoding.EncodeToString(public.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(public.E)).Bytes()),
		}},
	}))
}

// googleIDToken is an ID token as Google issues it to this app, with claims changed; a nil claim is left out.
func googleIDToken(claims map[string]any) string {
	return signIDToken(googleKey(), "RS256", claims)
}

func signIDToken(key *rsa.PrivateKey, algorithm string, changes map[string]any) string {
	claims := map[string]any{
		"iss": "https://accounts.google.com", "aud": googleClientID, "sub": "google-123",
		"email": "Sari@Gmail.com", "email_verified": true, "name": "Sari",
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	maps.Copy(claims, changes)
	maps.DeleteFunc(claims, func(_ string, value any) bool { return value == nil })

	header, _ := json.Marshal(map[string]string{"alg": algorithm, "kid": "google-key", "typ": "JWT"})
	body, _ := json.Marshal(claims)
	signed := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(body)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		panic(err)
	}

	return signed + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func TestLoggingInWithGoogleCreatesAVerifiedUser(t *testing.T) {
	client := googleApp(t)

	client.PostJSON("/api/v1/auth/google", map[string]any{"id_token": googleIDToken(nil), "device_name": "web"}).
		AssertOK().
		AssertJSONPath("data.user.email", "sari@gmail.com").
		AssertJSONPath("data.user.has_password", false).
		AssertJSONPathWhere("data.user.email_verified_at", func(v string) bool { return v != "" })

	client.AssertDatabaseHas("users", db.Values{"email": "sari@gmail.com", "google_id": "google-123"})
}

func TestLoggingInWithGoogleLinksAVerifiedAccountAndKeepsItsPassword(t *testing.T) {
	client := googleApp(t)
	user := client.Create(factories.User)
	signedIn := tests.SignIn(t, client, user)

	client.PostJSON("/api/v1/auth/google", map[string]any{
		"id_token": googleIDToken(map[string]any{"email": user.Email}), "device_name": "web",
	}).
		AssertOK().
		AssertJSONPath("data.user.id", user.PublicID).
		AssertJSONPath("data.user.has_password", true)

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "google_id": "google-123"})
	signedIn.GetJSON("/api/v1/auth/me").AssertOK()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": "password", "device_name": "web",
	}).AssertOK()
}

func TestLoggingInWithGoogleShutsOutWhoeverRegisteredTheEmailBefore(t *testing.T) {
	client := googleApp(t)
	type session struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	attacker := client.PostJSON("/api/v1/auth/register", map[string]any{
		"name": "Penyerang", "email": "sari@gmail.com", "password": "rahasia123",
		"password_confirmation": "rahasia123", "device_name": "penyerang",
	}).AssertCreated().JSON[session]().Data

	owner := client.PostJSON("/api/v1/auth/google", map[string]any{"id_token": googleIDToken(nil), "device_name": "web"}).
		AssertOK().
		AssertJSONPath("data.user.has_password", false).
		JSON[session]().Data

	client.AssertDatabaseCount("users", 1)
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": "sari@gmail.com", "password": "rahasia123", "device_name": "penyerang",
	}).AssertUnprocessable()
	client.WithToken(attacker.AccessToken).GetJSON("/api/v1/auth/me").AssertUnauthorized()
	client.WithToken(attacker.RefreshToken).PostJSON("/api/v1/auth/refresh", nil).AssertUnauthorized()
	client.WithToken(owner.AccessToken).GetJSON("/api/v1/auth/me").AssertOK()
}

func TestGoogleTokensThatDoNotProveAVerifiedAccountOfThisAppAreRefused(t *testing.T) {
	const (
		invalid    = "Login Google gagal atau sudah kedaluwarsa. Coba masuk dengan Google lagi."
		unverified = "Akun Google ini tidak punya alamat email yang terverifikasi. Gunakan akun Google lain."
	)
	cases := map[string]struct {
		token   string
		message string
	}{
		"issued to another app": {googleIDToken(map[string]any{"aud": "other-app.apps.googleusercontent.com"}), invalid},
		"no audience":           {googleIDToken(map[string]any{"aud": nil}), invalid},
		"another issuer":        {googleIDToken(map[string]any{"iss": "https://accounts.example.com"}), invalid},
		"expired":               {googleIDToken(map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}), invalid},
		"no expiry":             {googleIDToken(map[string]any{"exp": nil}), invalid},
		"no account id":         {googleIDToken(map[string]any{"sub": nil}), invalid},
		"email not verified":    {googleIDToken(map[string]any{"email_verified": false}), unverified},
		"no email":              {googleIDToken(map[string]any{"email": nil}), unverified},
		"another key":           {signIDToken(newRSAKey(), "RS256", nil), invalid},
		"another algorithm":     {signIDToken(googleKey(), "none", nil), invalid},
		"an access token":       {"ya29.access-token", invalid},
	}

	for name, refused := range cases {
		t.Run(name, func(t *testing.T) {
			client := googleApp(t)

			client.PostJSON("/api/v1/auth/google", map[string]any{"id_token": refused.token, "device_name": "web"}).
				AssertUnprocessable().
				AssertJSONPath("data.id_token.0", refused.message)

			client.AssertDatabaseCount("users", 0)
		})
	}
}

func TestGoogleLoginIsRefusedWithoutAClientID(t *testing.T) {
	client := tests.App(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": ""}))
	fakeGoogleKeys(client)

	for _, audience := range []any{googleClientID, "", nil} {
		client.PostJSON("/api/v1/auth/google", map[string]any{
			"id_token": googleIDToken(map[string]any{"aud": audience}), "device_name": "web",
		}).AssertUnprocessable()
	}
}

func TestAGoogleOutageIsNotReportedAsABadToken(t *testing.T) {
	client := tests.App(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": googleClientID}))
	httpclienttest.New(client).Respond(googleKeysURL, httpclienttest.Status(503))

	client.PostJSON("/api/v1/auth/google", map[string]any{"id_token": googleIDToken(nil), "device_name": "web"}).
		AssertStatus(500)
}

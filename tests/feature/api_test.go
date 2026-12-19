package feature_test

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/modules/auth/domain"
	catalog "app/modules/catalog/domain"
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
		AssertJSONPath("message", "Data tidak ditemukan.").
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
	admin := tests.SignIn(t, client, client.Create(factories.WithRole(domain.SuperAdmin)))
	target := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(target))
	forms := []struct {
		method, path string
		body         map[string]any
	}{
		{"POST", "/api/v1/auth/register", map[string]any{"email": "bukan-email", "password": "x", "name": 5}},
		{"POST", "/api/v1/auth/login", map[string]any{"email": "bukan-email", "device_name": []string{"x"}}},
		{"POST", "/api/v1/auth/google", map[string]any{}},
		{"POST", "/api/v1/auth/forgot-password", map[string]any{"email": "bukan-email"}},
		{"POST", "/api/v1/auth/reset-password", map[string]any{"password": "x", "password_confirmation": "y"}},
		{"POST", "/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": 1, "quantity": "x"}}}},
		{"POST", "/api/v1/orders/" + unpaid.PublicID + "/payments", map[string]any{"method": 1, "bank": true}},
		{"POST", "/api/backoffice/v1/categories", map[string]any{"name": []string{"x"}}},
		{"POST", "/api/backoffice/v1/products", map[string]any{"category_id": 1, "price": "x", "stock": -1, "is_active": "x", "description": 5}},
		{"PUT", "/api/backoffice/v1/users/" + target.PublicID + "/roles", map[string]any{"roles": []string{"raja", "raja"}}},
	}

	for _, form := range forms {
		var res *webtest.Response
		if form.method == "PUT" {
			res = admin.PutJSON(form.path, form.body)
		} else {
			res = admin.PostJSON(form.path, form.body)
		}
		res.AssertUnprocessable()
		for _, english := range []string{"The ", " must ", " field", "is required", "invalid"} {
			res.AssertDontSee(english)
		}
	}
}

func TestTheSameIdempotencyKeyPlacesAnOrderOnce(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User)).WithHeader("Idempotency-Key", "order-key-1")
	item := client.Create(factories.Product, func(p *catalog.Product) { p.Stock = 10 })
	payload := map[string]any{"items": []map[string]any{{"product_id": item.PublicID, "quantity": 2}}}

	first := customer.PostJSON("/api/v1/orders", payload).AssertCreated().AssertHeaderMissing("Idempotent-Replayed")
	id := first.JSON[map[string]any]()["data"].(map[string]any)["id"]

	customer.PostJSON("/api/v1/orders", payload).
		AssertCreated().
		AssertHeader("Idempotent-Replayed", "true").
		AssertJSONPath("data.id", id)
	client.AssertDatabaseCount("orders", 1)
	client.AssertDatabaseHas("products", db.Values{"id": item.ID, "stock": 8})

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": item.PublicID, "quantity": 1}}}).
		AssertUnprocessable().
		AssertJSONPath("success", false)
}

func TestAMalformedIdempotencyKeyIsRefused(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))

	customer.WithHeader("Idempotency-Key", "bad key!").PostJSON("/api/v1/orders", map[string]any{}).
		AssertUnprocessable().
		AssertJSONPath("message", "Kode pengaman permintaan tidak valid. Muat ulang halaman lalu coba lagi.")
}

func TestTextBooleansAreReadAsBooleans(t *testing.T) {
	client := tests.App(t)
	admin := tests.SignIn(t, client, client.Create(factories.WithRole(domain.Admin)))
	client.Create(factories.Product)
	client.Create(factories.Product.State(factories.Inactive))
	category := client.Create(factories.Category)

	admin.GetJSON("/api/backoffice/v1/products?is_active=false").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.is_active", false)
	admin.GetJSON("/api/backoffice/v1/products?is_active=1").AssertJSONPath("data.0.is_active", true)
	admin.GetJSON("/api/backoffice/v1/products").AssertJSONCount("data", 2)
	admin.PostJSON("/api/backoffice/v1/products", map[string]any{
		"category_id": strings.ToUpper(category.PublicID), "name": "Teh Melati", "price": 25000, "stock": 3, "is_active": "false",
	}).
		AssertCreated().
		AssertJSONPath("data.is_active", false)
}

func TestUntrustedHostsAndOriginsAreRefused(t *testing.T) {
	client := tests.App(t, laraveltest.Env(map[string]string{
		"APP_TRUSTED_HOSTS":    "api.example.com",
		"CORS_ALLOWED_ORIGINS": "https://app.example.com",
	})).WithIP("10.0.0.5")

	client.GetJSON("http://evil.example.net/api/v1/categories").AssertBadRequest().AssertJSONPath("code", 400)
	client.WithHeader("Origin", "https://evil.example.net").GetJSON("http://api.example.com/api/v1/categories").
		AssertForbidden()
	client.WithHeader("Origin", "https://app.example.com").GetJSON("http://api.example.com/api/v1/categories").
		AssertOK().
		AssertHeader("Access-Control-Allow-Origin", "https://app.example.com")
}

// The container healthcheck calls 127.0.0.1 from inside the container; /up itself skips the middleware anyway.
func TestLoopbackCallsSkipTheTrustedHostCheck(t *testing.T) {
	client := tests.App(t, laraveltest.Env(map[string]string{"APP_TRUSTED_HOSTS": "api.example.com"}))

	client.WithIP("10.0.0.5").GetJSON("http://127.0.0.1/api/v1/categories").AssertBadRequest()
	client.WithIP("127.0.0.1").GetJSON("http://127.0.0.1/api/v1/categories").AssertOK()
	client.WithIP("10.0.0.5").Get("http://127.0.0.1/up").AssertOK()
}

func TestThrottledRequestsKeepTheRetryHeader(t *testing.T) {
	client := tests.App(t)
	for range 10 {
		client.PostJSON("/api/v1/auth/login", map[string]any{})
	}

	client.PostJSON("/api/v1/auth/login", map[string]any{}).
		AssertTooManyRequests().
		AssertJSONPath("code", 429).
		AssertHeaderPresent("Retry-After")
}

func TestPublicIDsAreLowercaseULIDsFoundInEitherCase(t *testing.T) {
	client := tests.App(t)
	item := client.Create(factories.Product)

	if !regexp.MustCompile(`^[0-9a-z]{26}$`).MatchString(item.PublicID) {
		t.Fatalf("public id %q is not a lowercase ULID", item.PublicID)
	}
	client.GetJSON("/api/v1/products/"+strings.ToUpper(item.PublicID)).AssertOK().AssertJSONPath("data.id", item.PublicID)
	client.GetJSON(fmt.Sprintf("/api/v1/products/%d", item.ID)).AssertNotFound()
}

func TestListFiltersAreNormalizedLikeOtherInput(t *testing.T) {
	client := tests.App(t)
	item := client.Create(factories.Product)
	client.Create(factories.Product)

	client.GetJSON("/api/v1/products?category_id="+strings.ToUpper(item.Category.PublicID)).
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", item.PublicID)
	client.GetJSON("/api/v1/products?search=%20"+url.QueryEscape(item.Name)+"%20").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", item.PublicID)
}

func TestOrderLinesOutliveTheirProduct(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))
	admin := tests.SignIn(t, client, client.Create(factories.WithRole(domain.Admin)))
	item := client.Create(factories.Product)
	placed := customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": item.PublicID, "quantity": 1}}}).
		AssertCreated().
		JSON[struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}]()

	admin.DeleteJSON("/api/backoffice/v1/products/" + item.PublicID).AssertOK()

	customer.GetJSON("/api/v1/orders/"+placed.Data.ID).
		AssertOK().
		AssertJSONPath("data.items.0.product_name", item.Name).
		AssertJSONPath("data.items.0.product_id", item.PublicID)
}

func TestACustomerWithOrdersCannotBeDeleted(t *testing.T) {
	client := tests.App(t)
	customer := client.Create(factories.User)
	client.Create(factories.OrderFor(customer))

	if err := model.Delete(client.Context(), &customer); err == nil {
		t.Fatal("deleting a customer with orders should fail")
	}
}

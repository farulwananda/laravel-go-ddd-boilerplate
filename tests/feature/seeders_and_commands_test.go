package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	authapp "app/modules/auth/application"
	"app/tests"
)

func TestSyncingRolesIsIdempotent(t *testing.T) {
	client := tests.New(t)

	client.Command("auth:sync-roles").AssertSuccessful()
	client.Command("auth:sync-roles").AssertSuccessful()

	client.AssertDatabaseCount("roles", 4)
	client.AssertDatabaseCount("permissions", 7)
	client.AssertDatabaseHas("roles", db.Values{"name": "catalog-manager"})
	client.AssertDatabaseHas("permissions", db.Values{"name": "orders.view"})
}

func TestPruningTokensKeepsLiveOnes(t *testing.T) {
	client := tests.App(t)
	user := client.Create(factories.User)
	if _, err := authapp.IssueTokenPair(client.Context(), user, "old", ""); err != nil {
		t.Fatal(err)
	}
	client.Travel(32 * 24 * time.Hour)
	live, err := authapp.IssueTokenPair(client.Context(), user, "web", "")
	if err != nil {
		t.Fatal(err)
	}

	client.Command("auth:prune-tokens").AssertSuccessful()

	client.AssertDatabaseCount("access_tokens", 2)
	client.WithToken(live.RefreshToken).PostJSON("/api/v1/auth/refresh", nil).AssertOK()
}

func TestSeedingCreatesTheStaffAccounts(t *testing.T) {
	client := tests.New(t)

	client.Seed("auth")

	client.AssertDatabaseHas("users", db.Values{"email": "superadmin@example.com"})
	client.AssertDatabaseHas("users", db.Values{"email": "support@example.com"})
}

func TestSeedingCreatesTheDemoCatalog(t *testing.T) {
	client := tests.New(t)

	client.Seed("catalog")

	client.AssertDatabaseCount("categories", 3)
	client.AssertDatabaseCount("products", 7)
	client.AssertDatabaseHas("products", db.Values{"name": "Kopi Gayo 250g", "price": 85000})
}

package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/modules/auth/domain"
	"app/tests"
)

func TestSyncingRolesIsIdempotent(t *testing.T) {
	client := tests.New(t)

	client.Command("auth:sync-roles").AssertSuccessful()
	client.Command("auth:sync-roles").AssertSuccessful()

	client.AssertDatabaseCount("roles", len(domain.Roles))
	client.AssertDatabaseCount("permissions", len(domain.AllPermissions))
	client.AssertDatabaseHas("permissions", db.Values{"name": "orders.view"})
}

func TestPruningTokensKeepsLiveOnes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()

	if _, _, err := domain.IssueToken(ctx, user.ID, "web", domain.AbilityAccess, "f1", time.Now().Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := domain.IssueToken(ctx, user.ID, "web", domain.AbilityRefresh, "f1", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	client.Command("auth:prune-tokens").AssertSuccessful()

	client.AssertDatabaseCount("access_tokens", 1)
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

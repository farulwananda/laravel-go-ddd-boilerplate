package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/modules/auth/domain"
	catalog "app/modules/catalog/domain"
	ordermodule "app/modules/order"
	orderapp "app/modules/order/application"
	order "app/modules/order/domain"
	"app/tests"
)

func product(client *laraveltest.Client, price int64, stock int) catalog.Product {
	return client.Create(factories.Product, func(p *catalog.Product) { p.Price, p.Stock = price, stock })
}

func stockOf(t *testing.T, client *laraveltest.Client, p catalog.Product) int {
	t.Helper()
	fresh, err := model.Find[catalog.Product](client.Context(), p.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh.Stock
}

func orderByPublicID(t *testing.T, client *laraveltest.Client, publicID string) order.Order {
	t.Helper()
	found, err := model.Query[order.Order]().WhereEq("public_id", publicID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestPlacingAnOrderSnapshotsPricesAndReservesStock(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))
	coffee, tea := product(client, 50000, 10), product(client, 20000, 5)

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{
		{"product_id": coffee.PublicID, "quantity": 2},
		{"product_id": strings.ToUpper(tea.PublicID), "quantity": 1},
		{"product_id": coffee.PublicID, "quantity": 1},
	}}).
		AssertCreated().
		AssertJSONPath("message", "Pesanan berhasil dibuat.").
		AssertJSONPath("data.status", "pending").
		AssertJSONPath("data.total_amount", 170000).
		AssertJSONCount("data.items", 2).
		AssertJSONPath("data.items.0.product_id", coffee.PublicID).
		AssertJSONPath("data.items.0.quantity", 3)

	if got := stockOf(t, client, coffee); got != 7 {
		t.Errorf("coffee stock = %d, want 7", got)
	}
	if got := stockOf(t, client, tea); got != 4 {
		t.Errorf("tea stock = %d, want 4", got)
	}
}

func TestANewOrderGetsAPaymentDeadline(t *testing.T) {
	client := tests.App(t).Freeze()
	customer := tests.SignIn(t, client, client.Create(factories.User))
	item := product(client, 10000, 5)

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": item.PublicID, "quantity": 1}}}).
		AssertCreated().
		AssertJSONPath("data.expires_at", client.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05+00:00"))
}

func TestAnOrderAboveTheStockKeepsStockUnchanged(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))
	tea := product(client, 20000, 5)
	coffee := client.Create(factories.Product, func(p *catalog.Product) { p.Name, p.Stock = "Kopi Gayo", 1 })

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{
		{"product_id": tea.PublicID, "quantity": 2},
		{"product_id": coffee.PublicID, "quantity": 3},
	}}).
		AssertUnprocessable().
		AssertJSONPath("data.items.0", "Stok Kopi Gayo tinggal 1.")

	if got := stockOf(t, client, tea); got != 5 {
		t.Errorf("tea stock = %d, want 5", got)
	}
	client.AssertDatabaseCount("orders", 0)
}

func TestStockComesBackWhenTheOrderCannotBeCreated(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))
	coffee := product(client, 50000, 10)
	if _, err := db.Exec(client.Context(), "drop table order_items"); err != nil {
		t.Fatal(err)
	}

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": coffee.PublicID, "quantity": 3}}}).
		AssertServerError()

	if got := stockOf(t, client, coffee); got != 10 {
		t.Errorf("coffee stock = %d, want 10", got)
	}
	client.AssertDatabaseCount("orders", 0)
}

func TestHiddenProductsCannotBeOrdered(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))
	hidden := client.Create(factories.Product.State(factories.Inactive))

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": hidden.PublicID, "quantity": 1}}}).
		AssertUnprocessable().
		AssertJSONPath("data.items.0", "Ada produk yang sudah tidak tersedia. Muat ulang halaman lalu pilih lagi.")
}

func TestOrderLinesAreValidated(t *testing.T) {
	client := tests.App(t)
	customer := tests.SignIn(t, client, client.Create(factories.User))

	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{}}).AssertUnprocessable()
	customer.PostJSON("/api/v1/orders", map[string]any{"items": []map[string]any{{"product_id": "bukan", "quantity": 0}}}).
		AssertUnprocessable().
		AssertSee("Produk tidak valid.").
		AssertSee("Jumlah minimal 1.")
}

func TestOrdersNeedASignedInCustomer(t *testing.T) {
	tests.App(t).GetJSON("/api/v1/orders").AssertUnauthorized()
}

func TestCustomersSeeOnlyTheirOwnOrders(t *testing.T) {
	client := tests.App(t)
	owner := client.Create(factories.User)
	theirs := client.Create(factories.OrderFor(owner))
	client.Create(factories.OrderFor(client.Create(factories.User)))

	tests.SignIn(t, client, owner).GetJSON("/api/v1/orders").AssertOK().AssertJSONCount("data", 1)
	tests.SignIn(t, client, owner).GetJSON("/api/v1/orders/" + theirs.PublicID).AssertOK()
	tests.SignIn(t, client, client.Create(factories.User)).GetJSON("/api/v1/orders/" + theirs.PublicID).AssertForbidden()
}

func TestAnOrderPastItsDeadlineShowsAsExpired(t *testing.T) {
	client := tests.App(t)
	owner := client.Create(factories.User)
	late := client.Create(factories.OrderFor(owner).State(factories.PastDeadline))

	tests.SignIn(t, client, owner).GetJSON("/api/v1/orders/"+late.PublicID).AssertJSONPath("data.status", "expired")
}

func TestExpiringOrdersWaitsForTheGracePeriodAndPutsStockBack(t *testing.T) {
	client := tests.App(t)
	customer := client.Create(factories.User)
	item := product(client, 10000, 10)
	placed, err := orderapp.PlaceOrder(client.Context(), customer.ID, []orderapp.Line{{ProductID: item.PublicID, Quantity: 3}})
	if err != nil {
		t.Fatal(err)
	}
	paid := client.Create(factories.OrderFor(customer).State(factories.PaidOrder, factories.PastDeadline))

	client.TravelTo(placed.ExpiresAt.Add(2 * time.Minute))
	client.Command("orders:expire").AssertSuccessful()
	client.AssertDatabaseHas("orders", db.Values{"id": placed.ID, "status": "pending"})

	client.TravelTo(placed.ExpiresAt.Add(6 * time.Minute))
	client.Command("orders:expire").AssertSuccessful().AssertErrorOutputContains("Expired 1 order(s).")

	client.AssertDatabaseHas("orders", db.Values{"id": placed.ID, "status": "expired"})
	client.AssertDatabaseHas("orders", db.Values{"id": paid.ID, "status": "paid"})
	if got := stockOf(t, client, item); got != 10 {
		t.Errorf("stock = %d, want 10", got)
	}
}

func TestPayingAnOrderEmailsAReceiptOnceInIndonesian(t *testing.T) {
	client := tests.App(t).TravelTo(time.Date(2026, 12, 18, 7, 5, 0, 0, time.UTC))
	emails := mailtest.New(client)
	customer := client.Create(factories.User)
	item := client.Create(factories.Product, func(p *catalog.Product) { p.Name, p.Price, p.Stock = "Kopi Gayo", 85000, 5 })
	placed, err := orderapp.PlaceOrder(client.Context(), customer.ID, []orderapp.Line{{ProductID: item.PublicID, Quantity: 2}})
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := ordermodule.MarkPaid(client.Context(), placed.PublicID); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("orders", db.Values{"id": placed.ID, "status": "paid"})
	emails.AssertSentTimes[orderapp.OrderPaidMail](1)
	emails.AssertSent(func(m orderapp.OrderPaidMail, email *mail.Email) bool {
		return email.HasTo(customer.Email) &&
			email.Subject == "Pembayaran pesanan "+placed.Number+" berhasil" &&
			strings.Contains(email.HTML, "Kopi Gayo") &&
			strings.Contains(email.HTML, "Rp170.000") &&
			strings.Contains(email.HTML, "18 Desember 2026, 14.05 WIB")
	})
}

func TestStaffFilterOrdersByTheStatusCustomersSee(t *testing.T) {
	client := tests.App(t)
	admin := tests.SignIn(t, client, client.Create(factories.WithRole(domain.Admin)))
	customer := client.Create(factories.User)
	waiting := client.Create(factories.OrderFor(customer))
	late := client.Create(factories.OrderFor(customer).State(factories.PastDeadline))
	paid := client.Create(factories.OrderFor(customer).State(factories.PaidOrder))

	admin.GetJSON("/api/backoffice/v1/orders?status=pending").AssertJSONCount("data", 1).AssertJSONPath("data.0.id", waiting.PublicID)
	admin.GetJSON("/api/backoffice/v1/orders?status=expired").AssertJSONCount("data", 1).AssertJSONPath("data.0.id", late.PublicID)
	admin.GetJSON("/api/backoffice/v1/orders?status=paid").
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.user_id", customer.PublicID).
		AssertJSONPath("data.0.items_count", 0)
	admin.GetJSON("/api/backoffice/v1/orders/"+paid.PublicID).AssertOK().AssertJSONPath("data.status", "paid")
}

func TestCatalogManagersCannotSeeOrders(t *testing.T) {
	client := tests.App(t)
	manager := tests.SignIn(t, client, client.Create(factories.WithRole(domain.CatalogManager)))

	manager.GetJSON("/api/backoffice/v1/orders").AssertForbidden()
}

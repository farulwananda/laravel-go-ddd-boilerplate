package feature_test

import (
	"encoding/json"
	"regexp"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/modules/auth/domain"
	catalog "app/modules/catalog/domain"
	"app/tests"
)

func staff(t *testing.T, client *laraveltest.Client, role domain.Role) (*laraveltest.Client, domain.User) {
	t.Helper()
	user := client.Create(factories.WithRole(role))

	return tests.SignIn(t, client, user), user
}

func TestClientsSeeActiveProductsFilteredByCategory(t *testing.T) {
	client := tests.App(t)
	category := client.Create(factories.Category)
	client.CreateMany(2, factories.Product.For(category))
	client.Create(factories.Product.For(category).State(factories.Inactive))
	client.Create(factories.Product)

	client.GetJSON("/api/v1/products?category_id="+category.PublicID).
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONMissingPath("data.0.stock").
		AssertJSONPath("data.0.in_stock", true).
		AssertJSONPath("data.0.category.id", category.PublicID)

	client.GetJSON("/api/v1/categories/"+category.PublicID).
		AssertOK().
		AssertJSONPath("data.products_count", 2)
}

func TestClientsCannotSeeAHiddenProduct(t *testing.T) {
	client := tests.App(t)
	product := client.Create(factories.Product.State(factories.Inactive))

	client.GetJSON("/api/v1/products/" + product.PublicID).AssertNotFound()
}

func TestTheClientCatalogIsReadOnly(t *testing.T) {
	tests.App(t).PostJSON("/api/v1/categories", map[string]any{"name": "Minuman"}).AssertMethodNotAllowed()
}

func TestSupportCanViewButNotChangeTheCatalog(t *testing.T) {
	client := tests.App(t)
	support, _ := staff(t, client, domain.Support)

	support.GetJSON("/api/backoffice/v1/products").AssertOK()
	support.PostJSON("/api/backoffice/v1/categories", map[string]any{"name": "Minuman"}).AssertForbidden()
}

func TestAdminsCreateProducts(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)
	category := client.Create(factories.Category)

	admin.PostJSON("/api/backoffice/v1/products", map[string]any{
		"category_id": category.PublicID, "name": "Kopi Gayo", "price": 85000, "stock": 10,
	}).
		AssertCreated().
		AssertJSONPath("message", "Produk berhasil dibuat.").
		AssertJSONPath("data.name", "Kopi Gayo").
		AssertJSONPath("data.stock", 10).
		AssertJSONPath("data.is_active", true).
		AssertJSONPath("data.category.id", category.PublicID)
}

func TestProductsCanStartWithNoStock(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)
	category := client.Create(factories.Category)

	admin.PostJSON("/api/backoffice/v1/products", map[string]any{
		"category_id": category.PublicID, "name": "Kopi Gayo", "price": 85000, "stock": 0, "is_active": false,
	}).
		AssertCreated().
		AssertJSONPath("data.stock", 0).
		AssertJSONPath("data.is_active", false)
}

func TestProductValidation(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)

	admin.PostJSON("/api/backoffice/v1/products", map[string]any{
		"category_id": "01ARZ3NDEKTSV4RRFFQ69G5FAV", "name": "", "price": 0, "stock": -1,
	}).
		AssertUnprocessable().
		AssertJSONPath("data.category_id.0", "Kategori yang dipilih tidak ditemukan.").
		AssertJSONPath("data.name.0", "Nama wajib diisi.").
		AssertJSONPath("data.price.0", "Harga minimal 1.").
		AssertJSONPath("data.stock.0", "Stok minimal 0.")
}

func TestACategoryWithProductsCannotBeDeleted(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)

	id := admin.PostJSON("/api/backoffice/v1/categories", map[string]any{"name": "Minuman Dingin"}).
		AssertCreated().
		AssertJSONPath("data.slug", "minuman-dingin").
		JSON[struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}]().Data.ID
	admin.PostJSON("/api/backoffice/v1/products", map[string]any{"category_id": id, "name": "Es Kopi", "price": 20000, "stock": 1}).
		AssertCreated()

	admin.DeleteJSON("/api/backoffice/v1/categories/"+id).
		AssertUnprocessable().
		AssertJSONPath("data.category.0", "Kategori ini masih punya produk. Pindahkan atau hapus produknya terlebih dahulu.")

	empty := client.Create(factories.Category)
	admin.DeleteJSON("/api/backoffice/v1/categories/"+empty.PublicID).
		AssertOK().
		AssertJSONPath("message", "Kategori berhasil dihapus.")
}

func TestRenamingKeepsProductSlugsButNotCategorySlugs(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)
	category := client.Create(factories.Category, func(c *catalog.Category) { c.Name = "Kopi" })
	product := client.Create(factories.Product.For(category), func(p *catalog.Product) { p.Name = "Kopi Gayo" })

	if !regexp.MustCompile(`^kopi-gayo-[a-z0-9]{6}$`).MatchString(product.Slug) {
		t.Fatalf("product slug %q should be made from its name", product.Slug)
	}

	admin.PutJSON("/api/backoffice/v1/categories/"+category.PublicID, map[string]any{"name": "Kopi Nusantara"}).
		AssertOK().
		AssertJSONPath("data.slug", "kopi-nusantara")
	admin.PutJSON("/api/backoffice/v1/products/"+product.PublicID, map[string]any{
		"category_id": category.PublicID, "name": "Kopi Gayo Premium", "price": 90000, "stock": 5,
	}).
		AssertOK().
		AssertJSONPath("data.slug", product.Slug)
}

func TestAnEditWithoutIsActiveKeepsAHiddenProductHidden(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For(category).State(factories.Inactive))

	admin.PutJSON("/api/backoffice/v1/products/"+product.PublicID, map[string]any{
		"category_id": category.PublicID, "name": product.Name, "price": 5000, "stock": 1,
	}).
		AssertOK().
		AssertJSONPath("data.is_active", false)
}

func TestCategoryNamesMustMakeDistinctSlugs(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)
	client.Create(factories.Category, func(c *catalog.Category) { c.Name = "Kopi Susu" })

	admin.PostJSON("/api/backoffice/v1/categories", map[string]any{"name": "Kopi & Susu"}).
		AssertUnprocessable().
		AssertJSONPath("data.name.0", "Nama sudah dipakai.")
}

func TestNamesWithoutLettersStillGetASlug(t *testing.T) {
	client := tests.App(t)
	admin, _ := staff(t, client, domain.Admin)

	slug := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	validSlug := func(v string) bool { return slug.MatchString(v) }

	admin.PostJSON("/api/backoffice/v1/categories", map[string]any{"name": []string{"Kopi"}}).AssertUnprocessable()
	first := admin.PostJSON("/api/backoffice/v1/categories", map[string]any{"name": "!!!"}).
		AssertCreated().
		AssertJSONPathWhere("data.slug", validSlug).
		JSON[struct {
		Data struct {
			ID   string `json:"id"`
			Slug string `json:"slug"`
		} `json:"data"`
	}]().Data
	admin.PostJSON("/api/backoffice/v1/categories", map[string]any{"name": "???"}).
		AssertCreated().
		AssertJSONPathWhere("data.slug", func(v string) bool { return validSlug(v) && v != first.Slug })
	admin.PostJSON("/api/backoffice/v1/products", map[string]any{"category_id": first.ID, "name": "!!!", "price": 1000, "stock": 1}).
		AssertCreated().
		AssertJSONPathWhere("data.slug", validSlug)
}

func TestCatalogChangesAreLoggedWithTheirCauser(t *testing.T) {
	client := tests.App(t)
	admin, user := staff(t, client, domain.Admin)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For(category), func(p *catalog.Product) { p.Price = 10000 })

	admin.PutJSON("/api/backoffice/v1/products/"+product.PublicID, map[string]any{
		"category_id": category.PublicID, "name": product.Name, "description": product.Description,
		"price": 12000, "stock": product.Stock,
	}).AssertOK()

	properties := latestActivity(t, client, "product", product.ID, user.ID)
	assertJSON(t, properties["attributes"], `{"price":12000}`)
	assertJSON(t, properties["old"], `{"price":10000}`)
}

func TestACategoryRenameIsLoggedWithItsSlug(t *testing.T) {
	client := tests.App(t)
	admin, user := staff(t, client, domain.Admin)
	category := client.Create(factories.Category, func(c *catalog.Category) { c.Name = "Kopi" })

	admin.PutJSON("/api/backoffice/v1/categories/"+category.PublicID, map[string]any{"name": "Kopi Nusantara"}).
		AssertOK()

	properties := latestActivity(t, client, "category", category.ID, user.ID)
	assertJSON(t, properties["attributes"], `{"name":"Kopi Nusantara","slug":"kopi-nusantara"}`)
}

// latestActivity returns the properties of the newest catalog entry on the subject, after checking its causer.
func latestActivity(t *testing.T, client *laraveltest.Client, subjectType string, subjectID, causerID int64) map[string]json.RawMessage {
	t.Helper()
	client.AssertDatabaseHas("activity_log", db.Values{
		"log_name": "catalog", "event": "updated", "subject_type": subjectType, "subject_id": subjectID, "causer_id": causerID,
	})

	rows, err := db.Table("activity_log").
		WhereEq("subject_type", subjectType).WhereEq("subject_id", subjectID).WhereEq("event", "updated").
		OrderByDesc("id").Pluck[string](client.Context(), "properties")
	if err != nil || len(rows) == 0 {
		t.Fatalf("no activity for %s %d: %v", subjectType, subjectID, err)
	}

	var properties map[string]json.RawMessage
	if err := json.Unmarshal([]byte(rows[0]), &properties); err != nil {
		t.Fatal(err)
	}

	return properties
}

func assertJSON(t *testing.T, got json.RawMessage, want string) {
	t.Helper()
	var a, b any
	_ = json.Unmarshal(got, &a)
	_ = json.Unmarshal([]byte(want), &b)
	gotJSON, _ := json.Marshal(a)
	wantJSON, _ := json.Marshal(b)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("got %s, want %s", gotJSON, wantJSON)
	}
}

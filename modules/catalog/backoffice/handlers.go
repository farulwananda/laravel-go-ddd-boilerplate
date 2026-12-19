package backoffice

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/catalog/domain"
	"app/shared/api"
)

func listCategories(r *web.Request) *web.Response {
	categories, err := model.Query[domain.Category]().WithCount("products").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, api.Map(categories, newCategoryResource))
}

func showCategory(r *web.Request) *web.Response {
	category, err := model.Query[domain.Category]().WithCount("products").
		WhereEq("public_id", r.PathValue("category")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newCategoryResource(category))
}

func storeCategory(r *web.Request) *web.Response {
	form, err := r.Validate[categoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := slugTaken(r, form.Name, 0); invalid != nil {
		return invalid
	}

	category := domain.Category{Name: form.Name}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	return api.Created(r, "Kategori berhasil dibuat.", newCategoryResource(category))
}

func updateCategory(r *web.Request) *web.Response {
	category, err := model.FromRoute[domain.Category](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[categoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := slugTaken(r, form.Name, category.ID); invalid != nil {
		return invalid
	}

	if err := model.Update(r, &category, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	return api.Respond(r, http.StatusOK, "Kategori berhasil diperbarui.", newCategoryResource(category))
}

func slugTaken(r *web.Request, name string, ignoreID int64) *web.Response {
	taken, err := domain.SlugTaken(r, domain.SlugFor(name), ignoreID)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "Nama sudah dipakai.")
	}

	return nil
}

func destroyCategory(r *web.Request) *web.Response {
	category, err := model.FromRoute[domain.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	hasProducts, err := model.Query[domain.Product]().WhereEq("category_id", category.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasProducts {
		return web.Invalid("category", "Kategori ini masih punya produk. Pindahkan atau hapus produknya terlebih dahulu.")
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	return api.Message(r, "Kategori berhasil dihapus.")
}

type productFilters struct {
	CategoryID string `json:"category_id"`
	IsActive   *bool  `json:"is_active"`
	Search     string `json:"search"`
}

// listProducts answers every product, inactive ones included.
func listProducts(r *web.Request) *web.Response {
	filters, err := r.Query[productFilters]()
	if err != nil {
		return web.Fail(err)
	}

	products := model.Query[domain.Product]().
		With("category").
		When(filters.CategoryID != "", func(q *model.Builder[domain.Product]) *model.Builder[domain.Product] {
			return q.WhereRelationEq("category", "public_id", filters.CategoryID)
		}).
		When(filters.IsActive != nil, func(q *model.Builder[domain.Product]) *model.Builder[domain.Product] {
			return q.WhereEq("is_active", *filters.IsActive)
		}).
		When(filters.Search != "", func(q *model.Builder[domain.Product]) *model.Builder[domain.Product] {
			return q.WhereContains("name", filters.Search)
		}).
		OrderByDesc("id")

	return api.Paginated(r, products, api.Each(newProductResource))
}

func showProduct(r *web.Request) *web.Response {
	product, err := findProduct(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newProductResource(product))
}

func findProduct(r *web.Request) (domain.Product, error) {
	return model.Query[domain.Product]().With("category").WhereEq("public_id", r.PathValue("product")).First(r)
}

func storeProduct(r *web.Request) *web.Response {
	form, err := r.Validate[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	categoryID, err := categoryKey(r, form.CategoryID)
	if err != nil {
		return web.Fail(err)
	}

	product := domain.Product{
		CategoryID: categoryID, Name: form.Name, Description: form.Description, Price: form.Price, Stock: form.Stock,
		IsActive: !form.IsActive.Present || form.IsActive.Value,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &product, "category"); err != nil {
		return web.Fail(err)
	}

	return api.Created(r, "Produk berhasil dibuat.", newProductResource(product))
}

func updateProduct(r *web.Request) *web.Response {
	product, err := findProduct(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	categoryID, err := categoryKey(r, form.CategoryID)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &product, db.Values{
		"category_id": categoryID, "name": form.Name, "description": form.Description, "price": form.Price,
		"stock": form.Stock, "is_active": form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &product, "category"); err != nil {
		return web.Fail(err)
	}

	return api.Respond(r, http.StatusOK, "Produk berhasil diperbarui.", newProductResource(product))
}

func destroyProduct(r *web.Request) *web.Response {
	product, err := model.FromRoute[domain.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return api.Message(r, "Produk berhasil dihapus.")
}

func categoryKey(r *web.Request, publicID string) (int64, error) {
	category, err := model.Query[domain.Category]().WhereEq("public_id", publicID).First(r)

	return category.ID, err
}

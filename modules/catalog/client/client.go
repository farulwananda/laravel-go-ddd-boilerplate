// Package client is the Catalog module's client channel: the categories and products a customer may browse.
package client

import (
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/catalog/domain"
	"app/shared/api"
)

func Routes(route *routing.Router) {
	route.Get("/categories", listCategories).Name("categories.index")
	route.Get("/categories/{category}", showCategory).Name("categories.show")
	route.Get("/products", listProducts).Name("products.index")
	route.Get("/products/{product}", showProduct).Name("products.show")
}

type categoryResource struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	ProductsCount *int   `json:"products_count,omitzero"`
}

func newCategoryResource(c domain.Category) categoryResource {
	return categoryResource{ID: c.PublicID, Name: c.Name, Slug: c.Slug, ProductsCount: c.ProductsCount}
}

type productResource struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description *string           `json:"description"`
	Price       int64             `json:"price"`
	InStock     bool              `json:"in_stock"`
	Category    *categoryResource `json:"category,omitzero"`
}

func newProductResource(p domain.Product) productResource {
	resource := productResource{
		ID: p.PublicID, Name: p.Name, Slug: p.Slug, Description: p.Description, Price: p.Price, InStock: p.Stock > 0,
	}
	if p.Category != nil {
		category := newCategoryResource(*p.Category)
		resource.Category = &category
	}

	return resource
}

// categories counts only the products a client can see.
func categories() *model.Builder[domain.Category] {
	return model.Query[domain.Category]().WithCountWhere("products", domain.Active).OrderBy("name")
}

func listCategories(r *web.Request) *web.Response {
	found, err := categories().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, api.Map(found, newCategoryResource))
}

func showCategory(r *web.Request) *web.Response {
	category, err := categories().WhereEq("public_id", r.PathValue("category")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newCategoryResource(category))
}

type productFilters struct {
	CategoryID string `json:"category_id"`
	Search     string `json:"search"`
}

// listProducts answers active products only.
func listProducts(r *web.Request) *web.Response {
	filters, err := r.Query[productFilters]()
	if err != nil {
		return web.Fail(err)
	}

	products := domain.Active(model.Query[domain.Product]()).
		With("category").
		When(filters.CategoryID != "", func(q *model.Builder[domain.Product]) *model.Builder[domain.Product] {
			return q.WhereRelationEq("category", "public_id", filters.CategoryID)
		}).
		When(filters.Search != "", func(q *model.Builder[domain.Product]) *model.Builder[domain.Product] {
			return q.WhereContains("name", filters.Search)
		}).
		OrderByDesc("id")

	return api.Paginated(r, products, api.Each(newProductResource))
}

func showProduct(r *web.Request) *web.Response {
	product, err := domain.Active(model.Query[domain.Product]()).
		With("category").
		WhereEq("public_id", r.PathValue("product")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newProductResource(product))
}

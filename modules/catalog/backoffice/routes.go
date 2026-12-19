// Package backoffice is the Catalog module's backoffice channel: staff manage categories and products.
package backoffice

import (
	"go.laravel.com/routing"

	"app/modules/auth"
	"app/modules/catalog"
)

func Routes(route *routing.Router) {
	viewers := route.Middleware(auth.RequirePermission{Permission: catalog.PermissionView})
	viewers.Get("/categories", listCategories).Name("categories.index")
	viewers.Get("/categories/{category}", showCategory).Name("categories.show")
	viewers.Get("/products", listProducts).Name("products.index")
	viewers.Get("/products/{product}", showProduct).Name("products.show")

	managers := route.Middleware(auth.RequirePermission{Permission: catalog.PermissionManage})
	managers.Post("/categories", storeCategory).Name("categories.store")
	managers.Put("/categories/{category}", updateCategory).Name("categories.update")
	managers.Delete("/categories/{category}", destroyCategory).Name("categories.destroy")
	managers.Post("/products", storeProduct).Name("products.store")
	managers.Put("/products/{product}", updateProduct).Name("products.update")
	managers.Delete("/products/{product}", destroyProduct).Name("products.destroy")
}

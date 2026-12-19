package backoffice

import (
	"app/modules/catalog/domain"
	"app/shared/api"
)

type categoryResource struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	ProductsCount *int   `json:"products_count,omitzero"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

func newCategoryResource(c domain.Category) categoryResource {
	return categoryResource{
		ID: c.PublicID, Name: c.Name, Slug: c.Slug, ProductsCount: c.ProductsCount,
		CreatedAt: api.Time(c.CreatedAt), UpdatedAt: api.Time(c.UpdatedAt),
	}
}

type productResource struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description *string           `json:"description"`
	Price       int64             `json:"price"`
	Stock       int               `json:"stock"`
	IsActive    bool              `json:"is_active"`
	Category    *categoryResource `json:"category,omitzero"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
}

func newProductResource(p domain.Product) productResource {
	resource := productResource{
		ID: p.PublicID, Name: p.Name, Slug: p.Slug, Description: p.Description, Price: p.Price, Stock: p.Stock,
		IsActive: p.IsActive, CreatedAt: api.Time(p.CreatedAt), UpdatedAt: api.Time(p.UpdatedAt),
	}
	if p.Category != nil {
		category := newCategoryResource(*p.Category)
		resource.Category = &category
	}

	return resource
}

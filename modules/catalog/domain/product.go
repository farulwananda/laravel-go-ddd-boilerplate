package domain

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/shared/publicid"
)

type Product struct {
	model.Model
	publicid.Key
	ID          int64
	CategoryID  int64
	Category    *Category `json:"-" model:"belongs_to"`
	Name        string
	Slug        string
	Description *string
	Price       int64
	Stock       int
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Creating makes the slug from the first name and keeps it on rename, so product links stay valid; the suffix keeps
// products with the same name apart.
func (p *Product) Creating(ctx context.Context) error {
	if p.Slug == "" {
		p.Slug = strings.TrimLeft(str.Slug(p.Name)+"-"+strings.ToLower(str.Random(6)), "-")
	}

	return p.Key.Creating(ctx)
}

// Active narrows a query to the products on sale.
func Active(query *model.Builder[Product]) *model.Builder[Product] {
	return query.WhereEq("is_active", true)
}

// LogAttributes are the fields the activity log keeps.
func (p Product) LogAttributes() map[string]any {
	return map[string]any{
		"public_id": p.PublicID, "category_id": p.CategoryID, "name": p.Name, "slug": p.Slug,
		"description": p.Description, "price": p.Price, "stock": p.Stock, "is_active": p.IsActive,
	}
}

func (p Product) LogSubject() (string, int64) { return "product", p.ID }

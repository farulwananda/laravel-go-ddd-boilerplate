// Package domain holds the Catalog module's models and stock rules.
package domain

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/shared/publicid"
)

type Category struct {
	model.Model
	publicid.Key
	ID            int64
	Name          string
	Slug          string
	Products      []Product `json:"-" model:"has_many"`
	ProductsCount *int      `json:"-" model:"count"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// SlugFor is a category's slug. A name with no letters or digits ("!!!") gets a random slug, so it neither ends
// up empty nor clashes.
func SlugFor(name string) string {
	if slug := str.Slug(name); slug != "" {
		return slug
	}

	return strings.ToLower(str.Random(8))
}

// SlugTaken reports whether another category already has slug. Names that differ only in punctuation or case
// ("Kopi & Susu", "kopi susu") make the same slug.
func SlugTaken(ctx context.Context, slug string, ignoreID int64) (bool, error) {
	return model.Query[Category]().WhereEq("slug", slug).WhereNe("id", ignoreID).Exists(ctx)
}

func (c *Category) Creating(ctx context.Context) error {
	c.Slug = SlugFor(c.Name)

	return c.Key.Creating(ctx)
}

// Updating keeps the slug in step with the name.
func (c *Category) Updating(_ context.Context, values db.Values) error {
	if name, ok := values["name"].(string); ok {
		values["slug"] = SlugFor(name)
	}

	return nil
}

// LogAttributes are the fields the activity log keeps.
func (c Category) LogAttributes() map[string]any {
	return map[string]any{"public_id": c.PublicID, "name": c.Name, "slug": c.Slug}
}

func (c Category) LogSubject() (string, int64) { return "category", c.ID }

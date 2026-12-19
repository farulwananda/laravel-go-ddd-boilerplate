package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCatalogTables(ctx context.Context) error {
	err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ULID("public_id").Unique()
		table.String("name").Unique()
		table.String("slug").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ULID("public_id").Unique()
		table.ForeignID("category_id").Constrained().RestrictOnDelete()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.BigInteger("price").Unsigned()
		table.Integer("stock").Unsigned().Default(0)
		table.Boolean("is_active").Default(true).Index()
		table.Timestamps()
	})
}

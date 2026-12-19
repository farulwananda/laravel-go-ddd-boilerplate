package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createOrderTables points foreign keys into the Auth (users) and Catalog (products) tables, so it runs after them.
func createOrderTables(ctx context.Context) error {
	err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.ULID("public_id").Unique()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		// The customer's public id, copied on create so the API can show it without reading the Auth module.
		table.ULID("user_public_id").Index()
		table.String("number").Unique()
		table.String("status").Index()
		table.BigInteger("total_amount").Unsigned()
		// Pay by this time, or the order expires and its stock goes back (orders:expire).
		table.Timestamp("expires_at").Index()
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		// Nullable so a product can be deleted; the line keeps its name and price snapshot.
		table.ForeignID("product_id").Nullable().Constrained().NullOnDelete()
		table.ULID("product_public_id")
		table.String("product_name")
		table.BigInteger("unit_price").Unsigned()
		table.Integer("quantity").Unsigned()
		table.BigInteger("subtotal").Unsigned()
		table.Timestamps()
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPaymentsTable points foreign keys into the Order (orders) and Auth (users) tables, so it runs after them.
func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ULID("public_id").Unique()
		table.ForeignID("order_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		// Public ids of the order and customer, copied on create so the API can show them without reading other
		// modules.
		table.ULID("order_public_id").Index()
		table.ULID("user_public_id")
		table.String("reference").Unique()
		table.String("method")
		table.String("bank").Nullable()
		table.BigInteger("amount").Unsigned()
		table.String("status").Index()
		// DOKU customerNo of a VA payment: random digits, so the VA number does not reveal how many payments exist.
		table.String("virtual_account_customer_number").Length(10).Nullable().Unique()
		table.String("virtual_account_number").Nullable().Index()
		table.Text("qr_content").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.JSON("gateway_payload").Nullable()
		table.Timestamps()
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createOutboxTables holds the messages between modules (shared/messaging). Every port of this boilerplate uses the
// same tables and columns, so a module moved to another language reads and records them as they are.
func createOutboxTables(ctx context.Context) error {
	err := schema.Create(ctx, "outbox_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ULID("message_id").Unique()
		table.String("name").Index()
		table.JSON("payload")
		table.Timestamp("occurred_at")
		table.Timestamp("relayed_at").Nullable().Index()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "processed_messages", func(table *schema.Blueprint) {
		table.ID()
		table.String("consumer")
		table.ULID("message_id")
		table.Timestamp("processed_at").Index()
		table.Unique("consumer", "message_id")
	})
}

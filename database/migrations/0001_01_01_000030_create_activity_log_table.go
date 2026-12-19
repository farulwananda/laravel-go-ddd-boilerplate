package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivityLogTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_log", func(table *schema.Blueprint) {
		table.ID()
		table.String("log_name").Index()
		table.String("event")
		table.String("description")
		table.String("subject_type")
		table.BigInteger("subject_id").Unsigned()
		table.ForeignID("causer_id").Nullable().References("users").NullOnDelete()
		table.JSON("properties")
		table.Timestamp("created_at").Index()
		table.Index("subject_type", "subject_id")
	})
}

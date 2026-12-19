package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionTables(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Primary("role_id", "permission_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Primary("user_id", "role_id")
		table.Index("role_id")
	})
}

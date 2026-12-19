package domain

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// RolesOf lists the user's roles, sorted.
func RolesOf(ctx context.Context, userID int64) ([]Role, error) {
	names, err := db.Table("user_roles").
		Join("roles", "roles.id", "=", "user_roles.role_id").
		WhereEq("user_roles.user_id", userID).
		OrderBy("roles.name").
		Pluck[Role](ctx, "roles.name")
	if err != nil {
		return nil, err
	}

	return names, nil
}

// RolesOfUsers lists the roles of several users at once, keyed by user id.
func RolesOfUsers(ctx context.Context, userIDs []int64) (map[int64][]Role, error) {
	type row struct {
		UserID int64 `db:"user_id"`
		Name   Role  `db:"name"`
	}

	roles := make(map[int64][]Role, len(userIDs))
	if len(userIDs) == 0 {
		return roles, nil
	}

	rows, err := db.Table("user_roles").
		Select("user_roles.user_id", "roles.name").
		Join("roles", "roles.id", "=", "user_roles.role_id").
		WhereIn("user_roles.user_id", userIDs).
		OrderBy("roles.name").
		Get[row](ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		roles[r.UserID] = append(roles[r.UserID], r.Name)
	}

	return roles, nil
}

// PermissionsOf lists every permission the user's roles grant, sorted.
func PermissionsOf(ctx context.Context, userID int64) ([]string, error) {
	names, err := db.Table("user_roles").
		Join("role_permissions", "role_permissions.role_id", "=", "user_roles.role_id").
		Join("permissions", "permissions.id", "=", "role_permissions.permission_id").
		WhereEq("user_roles.user_id", userID).
		Distinct().
		OrderBy("permissions.name").
		Pluck[string](ctx, "permissions.name")
	if err != nil {
		return nil, err
	}

	return names, nil
}

// HasPermission reports whether one of the user's roles grants permission.
func HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	return db.Table("user_roles").
		Join("role_permissions", "role_permissions.role_id", "=", "user_roles.role_id").
		Join("permissions", "permissions.id", "=", "role_permissions.permission_id").
		WhereEq("user_roles.user_id", userID).
		WhereEq("permissions.name", permission).
		Exists(ctx)
}

// SyncRolesOf replaces the user's roles. The roles must already exist (SyncRolesAndPermissions).
func SyncRolesOf(ctx context.Context, userID int64, roles []Role) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("user_roles").WhereEq("user_id", userID).Delete(ctx); err != nil {
			return err
		}
		if len(roles) == 0 {
			return nil
		}

		ids, err := db.Table("roles").WhereIn("name", roles).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}

		rows := make([]db.Values, 0, len(ids))
		for _, id := range ids {
			rows = append(rows, db.Values{"user_id": userID, "role_id": id})
		}

		return db.Table("user_roles").Insert(ctx, rows...)
	})
}

// SyncRolesAndPermissions makes the roles and permissions tables match the Role type. Idempotent: run it on every
// deploy (`auth:sync-roles`, also run by the seeder) after adding a permission or changing a role.
func SyncRolesAndPermissions(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		permissionIDs, err := ensureNamed(ctx, "permissions", AllPermissions)
		if err != nil {
			return err
		}

		roleNames := make([]string, 0, len(Roles))
		for _, role := range Roles {
			roleNames = append(roleNames, string(role))
		}
		roleIDs, err := ensureNamed(ctx, "roles", roleNames)
		if err != nil {
			return err
		}

		for _, role := range Roles {
			roleID := roleIDs[string(role)]
			if _, err := db.Table("role_permissions").WhereEq("role_id", roleID).Delete(ctx); err != nil {
				return err
			}

			rows := make([]db.Values, 0, len(role.Permissions()))
			for _, permission := range role.Permissions() {
				rows = append(rows, db.Values{"role_id": roleID, "permission_id": permissionIDs[permission]})
			}
			if err := db.Table("role_permissions").Insert(ctx, rows...); err != nil {
				return err
			}
		}

		return nil
	})
}

// ensureNamed inserts the names table lacks and returns the id of every name.
func ensureNamed(ctx context.Context, table string, names []string) (map[string]int64, error) {
	now := date.Now(ctx).UTC()
	rows := make([]db.Values, 0, len(names))
	for _, name := range names {
		rows = append(rows, db.Values{"name": name, "created_at": now, "updated_at": now})
	}
	if _, err := db.Table(table).InsertOrIgnore(ctx, rows...); err != nil {
		return nil, err
	}

	type row struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	found, err := db.Table(table).Select("id", "name").WhereIn("name", names).Get[row](ctx)
	if err != nil {
		return nil, err
	}

	ids := make(map[string]int64, len(found))
	for _, r := range found {
		ids[r.Name] = r.ID
	}
	if len(ids) != len(names) {
		return nil, fmt.Errorf("%s: found %d of %d names after insert", table, len(ids), len(names))
	}

	return ids, nil
}

// UsersWithRole is a subquery of the ids of the users who hold role.
func UsersWithRole(role Role) *db.Query {
	return db.Table("user_roles").
		Select("user_roles.user_id").
		Join("roles", "roles.id", "=", "user_roles.role_id").
		WhereEq("roles.name", role)
}

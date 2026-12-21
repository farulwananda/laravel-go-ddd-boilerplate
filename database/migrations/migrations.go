package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000010_create_permission_tables", Run: createPermissionTables},
	{Name: "0001_01_01_000020_create_access_tokens_table", Run: createAccessTokensTable},
	{Name: "0001_01_01_000030_create_activity_log_table", Run: createActivityLogTable},
	{Name: "0001_01_01_000100_create_catalog_tables", Run: createCatalogTables},
	{Name: "0001_01_01_000200_create_order_tables", Run: createOrderTables},
	{Name: "0001_01_01_000300_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_21_000100_create_outbox_tables", Run: createOutboxTables},
}

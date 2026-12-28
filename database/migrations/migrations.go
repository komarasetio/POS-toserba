package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_01_01_000001_create_roles_table", Run: createRolesTable},
	{Name: "2026_01_01_000002_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_01_01_000003_create_role_user_table", Run: createRoleUserTable},
	{Name: "2026_01_01_000004_create_permission_role_table", Run: createPermissionRoleTable},
	{Name: "2026_01_01_000005_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_01_01_000006_create_products_table", Run: createProductsTable},
	{Name: "2026_01_01_000007_create_product_units_table", Run: createProductUnitsTable},
	{Name: "2026_01_01_000008_create_stock_movements_table", Run: createStockMovementsTable},
	{Name: "2026_01_01_000009_create_transactions_table", Run: createTransactionsTable},
	{Name: "2026_01_01_000010_create_transaction_items_table", Run: createTransactionItemsTable},
}

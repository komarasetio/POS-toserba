package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Nullable().Constrained().NullOnDelete()
		table.String("sku").Unique()
		table.String("name")
		table.String("base_unit").Default("pcs")
		table.Integer("stock").Default(0)
		table.Integer("min_stock").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("name")
		table.Index("stock", "min_stock")
	})
}

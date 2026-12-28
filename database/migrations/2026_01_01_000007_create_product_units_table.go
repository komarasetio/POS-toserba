package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "product_units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("unit_name")
		table.Integer("conversion_factor").Default(1)
		table.String("barcode").Nullable().Unique()
		table.BigInteger("cost_price").Default(0)
		table.BigInteger("sell_price").Default(0)
		table.Boolean("is_default").Default(false)
		table.Timestamps()

		table.Unique("product_id", "unit_name")
	})
}

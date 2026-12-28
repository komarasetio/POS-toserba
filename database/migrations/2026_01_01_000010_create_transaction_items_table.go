package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "transaction_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("transaction_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained()
		table.ForeignID("product_unit_id").Constrained()
		table.String("product_name")
		table.String("unit_name")
		table.Integer("conversion_factor")
		table.Integer("qty")
		table.BigInteger("unit_price")
		table.BigInteger("cost_price")
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("subtotal")
		table.Timestamps()
	})
}

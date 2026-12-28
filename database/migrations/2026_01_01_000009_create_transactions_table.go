package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.String("invoice_number").Unique()
		table.ForeignID("user_id").Constrained()
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("total_amount").Default(0)
		table.BigInteger("paid_amount").Default(0)
		table.BigInteger("change_amount").Default(0)
		table.String("payment_method")
		table.String("status").Default("completed")
		table.Text("notes").Nullable()
		table.Timestamp("voided_at").Nullable()
		table.ForeignID("voided_by").Nullable()
		table.Timestamps()

		table.Index("created_at", "status")
		table.Index("user_id", "created_at")
	})
}

package reports

import (
	"fmt"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func SalesPDF(r *web.Request) *web.Response {
	txs, err := model.Query[models.Transaction]().
		Where("status", "=", models.TransactionStatusCompleted).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	var totalRevenue int64
	lines := make([]string, 0, len(txs)+3)
	for _, tx := range txs {
		totalRevenue += tx.TotalAmount
		lines = append(lines, fmt.Sprintf("%s | %s | Rp %d | %s",
			tx.CreatedAt.Format("2006-01-02 15:04"),
			tx.InvoiceNumber,
			tx.TotalAmount,
			tx.PaymentMethod,
		))
	}
	lines = append(lines, "------------------------------------------------------------")
	lines = append(lines, fmt.Sprintf("Total Transaksi: %d | Total Omzet: Rp %d", len(txs), totalRevenue))

	data := buildSimplePDF("Laporan Penjualan Demokr@sinet", lines)
	resp := web.Text(string(data))
	resp.Header.Set("Content-Type", "application/pdf")
	resp.Header.Set("Content-Disposition", `attachment; filename="laporan-penjualan.pdf"`)
	return resp
}

func LowStockPDF(r *web.Request) *web.Response {
	items, err := model.Query[models.Product]().
		WhereRaw("stock <= min_stock").
		Where("is_active", "=", true).
		OrderBy("stock").
		Get(r)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	lines := make([]string, 0, len(items)+2)
	for _, p := range items {
		lines = append(lines, fmt.Sprintf("%s | %s | Stok: %d %s (Min: %d)",
			p.SKU, p.Name, p.Stock, p.BaseUnit, p.MinStock,
		))
	}
	if len(items) == 0 {
		lines = append(lines, "Semua stok produk berada di atas batas minimum.")
	}

	data := buildSimplePDF("Laporan Stok Minimum Demokr@sinet", lines)
	resp := web.Text(string(data))
	resp.Header.Set("Content-Type", "application/pdf")
	resp.Header.Set("Content-Disposition", `attachment; filename="laporan-stok-minimum.pdf"`)
	return resp
}

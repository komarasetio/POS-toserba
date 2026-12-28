package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/categories"
	"app/handlers/products"
	"app/handlers/reports"
	"app/handlers/stock"
	"app/handlers/transactions"
	"app/handlers/welcome"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/login", auth.ShowLogin)
	route.Post("/login", auth.Login)
	route.Post("/logout", auth.Logout)

	route.Get("/pos/cashier", func(r *web.Request) *web.Response {
		return inertia.Render("pos/Cashier", nil)
	}).Middleware(middleware.RequirePermission("pos.access"))
	route.Get("/pos/products", func(r *web.Request) *web.Response {
		return inertia.Render("pos/Products", nil)
	}).Middleware(middleware.RequirePermission("products.view"))
	route.Get("/pos/history", func(r *web.Request) *web.Response {
		return inertia.Render("pos/History", nil)
	}).Middleware(middleware.RequirePermission("transactions.view"))

	route.Group(func(api *routing.Router) {
		api.Get("/api/categories", categories.Index).Middleware(middleware.RequirePermission("products.view"))
		api.Post("/api/categories", categories.Store).Middleware(middleware.RequirePermission("products.manage"))
		api.Put("/api/categories/{id}", categories.Update).Middleware(middleware.RequirePermission("products.manage"))
		api.Delete("/api/categories/{id}", categories.Destroy).Middleware(middleware.RequirePermission("products.manage"))

		api.Get("/api/products", products.Index).Middleware(middleware.RequirePermission("products.view"))
		api.Get("/api/products/{id}", products.Show).Middleware(middleware.RequirePermission("products.view"))
		api.Get("/api/products/barcode/{barcode}", products.LookupBarcode).Middleware(middleware.RequirePermission("products.view"))
		api.Post("/api/products", products.Store).Middleware(middleware.RequirePermission("products.manage"))
		api.Put("/api/products/{id}", products.Update).Middleware(middleware.RequirePermission("products.manage"))
		api.Delete("/api/products/{id}", products.Destroy).Middleware(middleware.RequirePermission("products.manage"))

		api.Get("/api/stock/low", stock.LowStock).Middleware(middleware.RequirePermission("products.view"))
		api.Post("/api/stock/adjust", stock.Adjust).Middleware(middleware.RequirePermission("stock.manage"))

		api.Get("/api/transactions", transactions.Index).Middleware(middleware.RequirePermission("transactions.view"))
		api.Get("/api/transactions/{id}", transactions.Show).Middleware(middleware.RequirePermission("transactions.view"))
		api.Post("/api/transactions", transactions.Store).Middleware(middleware.RequirePermission("pos.access"))
		api.Post("/api/transactions/{id}/void", transactions.Void).Middleware(middleware.RequirePermission("transactions.void"))

		api.Get("/api/reports/sales.pdf", reports.SalesPDF).Middleware(middleware.RequirePermission("reports.export"))
		api.Get("/api/reports/low-stock.pdf", reports.LowStockPDF).Middleware(middleware.RequirePermission("reports.export"))
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

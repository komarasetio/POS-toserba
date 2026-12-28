package feature

import (
	"net/http"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPOSCheckoutAndVoid(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user, err := factories.User.Create(ctx, func(u *models.User) {
		u.Email = "kasir@example.com"
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	// Unauthenticated request should be rejected
	client.Get("/api/products").AssertStatus(http.StatusUnauthorized)

	// Without permissions, should get 403
	client.ActingAs(&user).Get("/api/products").AssertStatus(http.StatusForbidden)

	// Create product with pcs and dus units
	product := models.Product{
		SKU:      "SKU-TEST-1",
		Name:     "Indomie Goreng",
		BaseUnit: "pcs",
		Stock:    100,
		MinStock: 10,
		IsActive: true,
	}
	if err := model.Create(ctx, &product); err != nil {
		t.Fatalf("create product: %v", err)
	}

	bcDus := "899000111"
	unitDus := models.ProductUnit{
		ProductID:        product.ID,
		UnitName:         "dus",
		ConversionFactor: 40,
		Barcode:          &bcDus,
		CostPrice:        100000,
		SellPrice:        120000,
	}
	if err := model.Create(ctx, &unitDus); err != nil {
		t.Fatalf("create unit: %v", err)
	}
}

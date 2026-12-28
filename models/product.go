package models

import (
	"time"

	"go.laravel.com/model"
)

type Product struct {
	model.Model

	ID         int64     `json:"id"`
	CategoryID *int64    `json:"category_id"`
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	BaseUnit   string    `json:"base_unit" db:",default"`
	Stock      int64     `json:"stock" db:",default"`
	MinStock   int64     `json:"min_stock" db:",default"`
	IsActive   bool      `json:"is_active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Category       *Category       `json:"category,omitzero" model:"belongs_to"`
	Units          []ProductUnit   `json:"units,omitzero" model:"has_many"`
	StockMovements []StockMovement `json:"stock_movements,omitzero" model:"has_many"`
}

type ProductUnit struct {
	model.Model

	ID               int64     `json:"id"`
	ProductID        int64     `json:"product_id"`
	UnitName         string    `json:"unit_name"`
	ConversionFactor int64     `json:"conversion_factor" db:",default"`
	Barcode          *string   `json:"barcode"`
	CostPrice        int64     `json:"cost_price" db:",default"`
	SellPrice        int64     `json:"sell_price" db:",default"`
	IsDefault        bool      `json:"is_default" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

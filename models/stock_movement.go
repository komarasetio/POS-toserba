package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	StockMovementSale       = "sale"
	StockMovementPurchase   = "purchase"
	StockMovementAdjustment = "adjustment"
	StockMovementVoid       = "void"
)

type StockMovement struct {
	model.Model

	ID            int64     `json:"id"`
	ProductID     int64     `json:"product_id"`
	UserID        *int64    `json:"user_id"`
	Type          string    `json:"type"`
	QtyChange     int64     `json:"qty_change"`
	StockBefore   int64     `json:"stock_before"`
	StockAfter    int64     `json:"stock_after"`
	ReferenceType *string   `json:"reference_type"`
	ReferenceID   *int64    `json:"reference_id"`
	Note          *string   `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
	User    *User    `json:"user,omitzero" model:"belongs_to"`
}

package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	TransactionStatusCompleted = "completed"
	TransactionStatusVoid      = "void"

	PaymentMethodCash     = "cash"
	PaymentMethodQRIS     = "qris"
	PaymentMethodTransfer = "transfer"
	PaymentMethodDebit    = "debit"
)

type Transaction struct {
	model.Model

	ID             int64      `json:"id"`
	InvoiceNumber  string     `json:"invoice_number"`
	UserID         int64      `json:"user_id"`
	Subtotal       int64      `json:"subtotal" db:",default"`
	DiscountAmount int64      `json:"discount_amount" db:",default"`
	TotalAmount    int64      `json:"total_amount" db:",default"`
	PaidAmount     int64      `json:"paid_amount" db:",default"`
	ChangeAmount   int64      `json:"change_amount" db:",default"`
	PaymentMethod  string     `json:"payment_method"`
	Status         string     `json:"status" db:",default"`
	Notes          *string    `json:"notes"`
	VoidedAt       *time.Time `json:"voided_at"`
	VoidedBy       *int64     `json:"voided_by"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	User  *User             `json:"user,omitzero" model:"belongs_to"`
	Items []TransactionItem `json:"items,omitzero" model:"has_many"`
}

type TransactionItem struct {
	model.Model

	ID               int64     `json:"id"`
	TransactionID    int64     `json:"transaction_id"`
	ProductID        int64     `json:"product_id"`
	ProductUnitID    int64     `json:"product_unit_id"`
	ProductName      string    `json:"product_name"`
	UnitName         string    `json:"unit_name"`
	ConversionFactor int64     `json:"conversion_factor"`
	Qty              int64     `json:"qty"`
	UnitPrice        int64     `json:"unit_price"`
	CostPrice        int64     `json:"cost_price"`
	DiscountAmount   int64     `json:"discount_amount" db:",default"`
	Subtotal         int64     `json:"subtotal"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
	Product     *Product     `json:"product,omitzero" model:"belongs_to"`
	ProductUnit *ProductUnit `json:"product_unit,omitzero" model:"belongs_to"`
}

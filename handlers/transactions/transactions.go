package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type checkoutItemInput struct {
	ProductUnitID  int64 `json:"product_unit_id"`
	Qty            int64 `json:"qty"`
	DiscountAmount int64 `json:"discount_amount"`
}

type checkoutInput struct {
	Items          []checkoutItemInput `json:"items"`
	DiscountAmount int64               `json:"discount_amount"`
	PaidAmount     int64               `json:"paid_amount"`
	PaymentMethod  string              `json:"payment_method"`
	Notes          *string             `json:"notes"`
}

var errInsufficientStock = errors.New("insufficient stock")

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Transaction]().
		With("user", "items").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	return web.JSON(items)
}

func Show(r *web.Request) *web.Response {
	item, err := model.Query[models.Transaction]().
		With("user", "items").
		Where("id", "=", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(item)
}

func Store(r *web.Request) *web.Response {
	var in checkoutInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || len(in.Items) == 0 {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	if in.PaymentMethod == "" {
		in.PaymentMethod = models.PaymentMethodCash
	}

	var created models.Transaction
	err := db.Transaction(r, func(ctx context.Context) error {
		var subtotal int64
		var txItems []models.TransactionItem

		for _, itemIn := range in.Items {
			if itemIn.Qty <= 0 {
				return errors.New("invalid qty")
			}

			unit, err := model.Query[models.ProductUnit]().
				Where("id", "=", itemIn.ProductUnitID).
				First(ctx)
			if err != nil {
				return err
			}

			product, err := model.Query[models.Product]().
				Where("id", "=", unit.ProductID).
				First(ctx)
			if err != nil {
				return err
			}

			neededStock := itemIn.Qty * unit.ConversionFactor
			if product.Stock < neededStock {
				return errInsufficientStock
			}

			lineSubtotal := (itemIn.Qty * unit.SellPrice) - itemIn.DiscountAmount
			if lineSubtotal < 0 {
				lineSubtotal = 0
			}
			subtotal += lineSubtotal

			txItems = append(txItems, models.TransactionItem{
				ProductID:        product.ID,
				ProductUnitID:    unit.ID,
				ProductName:      product.Name,
				UnitName:         unit.UnitName,
				ConversionFactor: unit.ConversionFactor,
				Qty:              itemIn.Qty,
				UnitPrice:        unit.SellPrice,
				CostPrice:        unit.CostPrice,
				DiscountAmount:   itemIn.DiscountAmount,
				Subtotal:         lineSubtotal,
			})

			before := product.Stock
			after := before - neededStock
			product.Stock = after
			if err := model.Save(ctx, &product); err != nil {
				return err
			}

			refType := "transaction"
			movement := models.StockMovement{
				ProductID:     product.ID,
				UserID:        &user.ID,
				Type:          models.StockMovementSale,
				QtyChange:     -neededStock,
				StockBefore:   before,
				StockAfter:    after,
				ReferenceType: &refType,
			}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}

		total := subtotal - in.DiscountAmount
		if total < 0 {
			total = 0
		}
		change := in.PaidAmount - total
		if change < 0 {
			change = 0
		}

		now := time.Now()
		created = models.Transaction{
			InvoiceNumber:  fmt.Sprintf("INV-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000),
			UserID:         user.ID,
			Subtotal:       subtotal,
			DiscountAmount: in.DiscountAmount,
			TotalAmount:    total,
			PaidAmount:     in.PaidAmount,
			ChangeAmount:   change,
			PaymentMethod:  in.PaymentMethod,
			Status:         models.TransactionStatusCompleted,
			Notes:          in.Notes,
		}
		if err := model.Create(ctx, &created); err != nil {
			return err
		}

		for i := range txItems {
			txItems[i].TransactionID = created.ID
			if err := model.Create(ctx, &txItems[i]); err != nil {
				return err
			}
		}
		created.Items = txItems
		return nil
	})
	if err != nil {
		if errors.Is(err, errInsufficientStock) {
			return web.Abort(http.StatusUnprocessableEntity)
		}
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(created)
}

func Void(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	var voided models.Transaction
	err := db.Transaction(r, func(ctx context.Context) error {
		tx, err := model.Query[models.Transaction]().
			With("items").
			Where("id", "=", r.PathValue("id")).
			First(ctx)
		if err != nil {
			return err
		}
		if tx.Status == models.TransactionStatusVoid {
			voided = tx
			return nil
		}

		now := time.Now()
		tx.Status = models.TransactionStatusVoid
		tx.VoidedAt = &now
		tx.VoidedBy = &user.ID
		if err := model.Save(ctx, &tx); err != nil {
			return err
		}

		for _, item := range tx.Items {
			product, err := model.Query[models.Product]().
				Where("id", "=", item.ProductID).
				First(ctx)
			if err != nil {
				return err
			}

			restore := item.Qty * item.ConversionFactor
			before := product.Stock
			after := before + restore
			product.Stock = after
			if err := model.Save(ctx, &product); err != nil {
				return err
			}

			refType := "transaction"
			movement := models.StockMovement{
				ProductID:     product.ID,
				UserID:        &user.ID,
				Type:          models.StockMovementVoid,
				QtyChange:     restore,
				StockBefore:   before,
				StockAfter:    after,
				ReferenceType: &refType,
				ReferenceID:   &tx.ID,
			}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}

		voided = tx
		return nil
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(voided)
}

package stock

import (
	"context"
	"encoding/json"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type adjustInput struct {
	ProductID int64   `json:"product_id"`
	Type      string  `json:"type"`
	QtyChange int64   `json:"qty_change"`
	Note      *string `json:"note"`
}

func LowStock(r *web.Request) *web.Response {
	items, err := model.Query[models.Product]().
		WhereRaw("stock <= min_stock").
		Where("is_active", "=", true).
		OrderBy("stock").
		Get(r)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	return web.JSON(items)
}

func Adjust(r *web.Request) *web.Response {
	var in adjustInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.ProductID == 0 || in.QtyChange == 0 {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	if in.Type == "" {
		in.Type = models.StockMovementAdjustment
	}

	var userID *int64
	if u := models.CurrentUser(r); u != nil {
		userID = &u.ID
	}

	var updated models.Product
	err := db.Transaction(r, func(ctx context.Context) error {
		product, err := model.Query[models.Product]().Where("id", "=", in.ProductID).First(ctx)
		if err != nil {
			return err
		}

		before := product.Stock
		after := before + in.QtyChange
		if after < 0 {
			after = 0
		}

		product.Stock = after
		if err := model.Save(ctx, &product); err != nil {
			return err
		}

		refType := "opname"
		movement := models.StockMovement{
			ProductID:     product.ID,
			UserID:        userID,
			Type:          in.Type,
			QtyChange:     in.QtyChange,
			StockBefore:   before,
			StockAfter:    after,
			ReferenceType: &refType,
			Note:          in.Note,
		}
		if err := model.Create(ctx, &movement); err != nil {
			return err
		}

		updated = product
		return nil
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(updated)
}

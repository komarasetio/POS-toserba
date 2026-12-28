package products

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type unitInput struct {
	UnitName         string  `json:"unit_name"`
	ConversionFactor int64   `json:"conversion_factor"`
	Barcode          *string `json:"barcode"`
	CostPrice        int64   `json:"cost_price"`
	SellPrice        int64   `json:"sell_price"`
	IsDefault        bool    `json:"is_default"`
}

type productInput struct {
	CategoryID *int64      `json:"category_id"`
	SKU        string      `json:"sku"`
	Name       string      `json:"name"`
	BaseUnit   string      `json:"base_unit"`
	Stock      int64       `json:"stock"`
	MinStock   int64       `json:"min_stock"`
	IsActive   *bool       `json:"is_active"`
	Units      []unitInput `json:"units"`
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Product]().
		With("category", "units").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	return web.JSON(items)
}

func Show(r *web.Request) *web.Response {
	item, err := model.Query[models.Product]().
		With("category", "units").
		Where("id", "=", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(item)
}

func LookupBarcode(r *web.Request) *web.Response {
	barcode := strings.TrimSpace(r.PathValue("barcode"))
	if barcode == "" {
		return web.Abort(http.StatusBadRequest)
	}

	unit, err := model.Query[models.ProductUnit]().
		With("product").
		Where("barcode", "=", barcode).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(unit)
}

func Store(r *web.Request) *web.Response {
	var in productInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.SKU) == "" || strings.TrimSpace(in.Name) == "" {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	baseUnit := strings.TrimSpace(in.BaseUnit)
	if baseUnit == "" {
		baseUnit = "pcs"
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	var created models.Product
	err := db.Transaction(r, func(ctx context.Context) error {
		created = models.Product{
			CategoryID: in.CategoryID,
			SKU:        strings.TrimSpace(in.SKU),
			Name:       strings.TrimSpace(in.Name),
			BaseUnit:   baseUnit,
			Stock:      in.Stock,
			MinStock:   in.MinStock,
			IsActive:   isActive,
		}
		if err := model.Create(ctx, &created); err != nil {
			return err
		}

		for _, u := range in.Units {
			factor := u.ConversionFactor
			if factor <= 0 {
				factor = 1
			}
			unit := models.ProductUnit{
				ProductID:        created.ID,
				UnitName:         strings.TrimSpace(u.UnitName),
				ConversionFactor: factor,
				Barcode:          u.Barcode,
				CostPrice:        u.CostPrice,
				SellPrice:        u.SellPrice,
				IsDefault:        u.IsDefault,
			}
			if err := model.Create(ctx, &unit); err != nil {
				return err
			}
			created.Units = append(created.Units, unit)
		}
		return nil
	})
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(created)
}

func Update(r *web.Request) *web.Response {
	item, err := model.Query[models.Product]().Where("id", "=", r.PathValue("id")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var in productInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	if in.CategoryID != nil {
		item.CategoryID = in.CategoryID
	}
	if strings.TrimSpace(in.SKU) != "" {
		item.SKU = strings.TrimSpace(in.SKU)
	}
	if strings.TrimSpace(in.Name) != "" {
		item.Name = strings.TrimSpace(in.Name)
	}
	if strings.TrimSpace(in.BaseUnit) != "" {
		item.BaseUnit = strings.TrimSpace(in.BaseUnit)
	}
	item.MinStock = in.MinStock
	if in.IsActive != nil {
		item.IsActive = *in.IsActive
	}

	if err := model.Save(r, &item); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(item)
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.Query[models.Product]().Where("id", "=", r.PathValue("id")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(map[string]bool{"deleted": true})
}

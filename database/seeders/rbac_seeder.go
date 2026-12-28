package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func seedRBAC(ctx context.Context) error {
	roles := []models.Role{
		{Name: "owner", DisplayName: "Owner / Admin"},
		{Name: "kasir", DisplayName: "Kasir"},
		{Name: "gudang", DisplayName: "Staf Gudang"},
	}

	for i := range roles {
		existing, err := model.Query[models.Role]().Where("name", "=", roles[i].Name).First(ctx)
		if err == nil {
			roles[i] = existing
			continue
		}
		if err := model.Create(ctx, &roles[i]); err != nil {
			return err
		}
	}

	permissions := []string{
		"pos.access",
		"products.view",
		"products.manage",
		"stock.manage",
		"transactions.view",
		"transactions.void",
		"reports.export",
		"users.manage",
	}

	permMap := make(map[string]int64, len(permissions))
	for _, name := range permissions {
		existing, err := model.Query[models.Permission]().Where("name", "=", name).First(ctx)
		if err == nil {
			permMap[name] = existing.ID
			continue
		}
		p := models.Permission{Name: name}
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
		permMap[name] = p.ID
	}

	rolePerms := map[string][]string{
		"owner":  permissions,
		"kasir":  {"pos.access", "products.view", "transactions.view"},
		"gudang": {"products.view", "products.manage", "stock.manage", "reports.export"},
	}

	for _, role := range roles {
		for _, permName := range rolePerms[role.Name] {
			permID := permMap[permName]
			exists, err := db.Table("permission_role").
				Where("role_id", "=", role.ID).
				Where("permission_id", "=", permID).
				Exists(ctx)
			if err != nil {
				return err
			}
			if !exists {
				err := db.Table("permission_role").Insert(ctx, map[string]any{
					"role_id":       role.ID,
					"permission_id": permID,
				})
				if err != nil {
					return err
				}
			}
		}
	}

	// Assign roles to default users
	defaultUsers := []struct {
		email string
		name  string
		role  string
	}{
		{"test@example.com", "Owner", "owner"},
		{"kasir@demokrasinet.local", "Kasir", "kasir"},
		{"gudang@demokrasinet.local", "Staf Gudang", "gudang"},
	}

	for _, du := range defaultUsers {
		user, err := model.Query[models.User]().Where("email", "=", du.email).First(ctx)
		if err != nil {
			user, err = factories.User.Create(ctx, func(u *models.User) {
				u.Name = du.name
				u.Email = du.email
			})
			if err != nil {
				return err
			}
		}

		if role, err := model.Query[models.Role]().Where("name", "=", du.role).First(ctx); err == nil {
			exists, _ := db.Table("role_user").
				Where("user_id", "=", user.ID).
				Where("role_id", "=", role.ID).
				Exists(ctx)
			if !exists {
				_ = db.Table("role_user").Insert(ctx, map[string]any{
					"user_id": user.ID,
					"role_id": role.ID,
				})
			}
		}
	}

	// Seed sample products if none exist
	if count, err := model.Query[models.Product]().Count(ctx); err == nil && count == 0 {
		cat := models.Category{Name: "Makanan & Minuman", Slug: "makanan-minuman"}
		if err := model.Create(ctx, &cat); err == nil {
			indomie := models.Product{
				CategoryID: &cat.ID,
				SKU:        "SKU-IND-001",
				Name:       "Indomie Goreng",
				BaseUnit:   "pcs",
				Stock:      120,
				MinStock:   20,
				IsActive:   true,
			}
			if err := model.Create(ctx, &indomie); err == nil {
				bcPcs := "899886620001"
				bcDus := "899886620002"
				_ = model.Create(ctx, &models.ProductUnit{
					ProductID: indomie.ID, UnitName: "pcs", ConversionFactor: 1,
					Barcode: &bcPcs, CostPrice: 2800, SellPrice: 3500, IsDefault: true,
				})
				_ = model.Create(ctx, &models.ProductUnit{
					ProductID: indomie.ID, UnitName: "dus", ConversionFactor: 40,
					Barcode: &bcDus, CostPrice: 110000, SellPrice: 132000, IsDefault: false,
				})
			}
		}
	}

	return nil
}

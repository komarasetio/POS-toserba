package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Role struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
	Users       []User       `json:"users,omitzero" model:"belongs_to_many"`
}

type Permission struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

func (u User) HasRole(ctx context.Context, roleName string) (bool, error) {
	return db.Table("role_user").
		Join("roles", "roles.id", "=", "role_user.role_id").
		Where("role_user.user_id", "=", u.ID).
		Where("roles.name", "=", roleName).
		Exists(ctx)
}

func (u User) HasPermission(ctx context.Context, permissionName string) (bool, error) {
	return db.Table("role_user").
		Join("permission_role", "permission_role.role_id", "=", "role_user.role_id").
		Join("permissions", "permissions.id", "=", "permission_role.permission_id").
		Where("role_user.user_id", "=", u.ID).
		Where("permissions.name", "=", permissionName).
		Exists(ctx)
}

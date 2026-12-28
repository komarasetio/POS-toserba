package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

type permissionMiddleware struct {
	permission string
}

func RequirePermission(permission string) web.Middleware {
	return permissionMiddleware{permission: permission}
}

func (m permissionMiddleware) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	allowed, err := user.HasPermission(r, m.permission)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

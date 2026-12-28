package auth

import (
	"encoding/json"
	"net/http"

	lauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("auth/Login", nil)
}

func Login(r *web.Request) *web.Response {
	var in loginInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	if err := lauth.Attempt(r, in.Email, in.Password, false); err != nil {
		return web.Abort(http.StatusUnauthorized)
	}

	return web.JSON(map[string]string{"redirect": "/pos/cashier"})
}

func Logout(r *web.Request) *web.Response {
	_ = lauth.Logout(r)
	return web.Redirect("/login")
}

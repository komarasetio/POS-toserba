package categories

import (
	"encoding/json"
	"net/http"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type categoryInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	return web.JSON(items)
}

func Store(r *web.Request) *web.Response {
	var in categoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	slug := strings.TrimSpace(in.Slug)
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(in.Name), " ", "-"))
	}

	cat := models.Category{
		Name: strings.TrimSpace(in.Name),
		Slug: slug,
	}
	if err := model.Create(r, &cat); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(cat)
}

func Update(r *web.Request) *web.Response {
	cat, err := model.Query[models.Category]().Where("id", "=", r.PathValue("id")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var in categoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	cat.Name = strings.TrimSpace(in.Name)
	if strings.TrimSpace(in.Slug) != "" {
		cat.Slug = strings.TrimSpace(in.Slug)
	}

	if err := model.Save(r, &cat); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(cat)
}

func Destroy(r *web.Request) *web.Response {
	cat, err := model.Query[models.Category]().Where("id", "=", r.PathValue("id")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &cat); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	return web.JSON(map[string]bool{"deleted": true})
}

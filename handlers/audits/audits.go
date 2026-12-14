package audits

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	audits, err := model.Query[models.Audit]().Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Audits/Index", inertia.Props{"audits": audits})
}

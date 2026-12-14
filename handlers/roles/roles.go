package roles

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/triage"
)

func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/")
	}

	return inertia.Render("Login", inertia.Props{})
}

type SwitchRole struct {
	Role string `json:"role"`
}

func (f *SwitchRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleReviewer, models.RolePublisher)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SwitchRole]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("role", form.Role).OrderBy("id").First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := triage.RecordRoleSwitch(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Now acting as "+user.Name+" ("+user.Role+").")

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}

package candidates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/triage"
)

func Publish(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	issue, err := triage.Publish(r, models.CurrentUser(r), &candidate)
	if err != nil {
		return invalid(err)
	}

	inertia.Flash(r, "toast", "Published to GitHub: "+issue.URL)

	return web.RedirectRoute("candidates.show", "candidate", candidate.ID)
}

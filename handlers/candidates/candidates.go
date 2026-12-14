package candidates

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	candidates, err := model.Query[models.Candidate]().Latest("created_at").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	quarantines, err := model.Query[models.Quarantine]().Latest("created_at").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	needsFollowUp, err := model.Query[models.Candidate]().WhereEq("status", models.StatusNeedsFollowUp).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	approved, err := model.Query[models.Candidate]().WhereEq("status", models.StatusApproved).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	published, err := model.Query[models.Candidate]().WhereEq("status", models.StatusPublished).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Candidates/Index", inertia.Props{
		"candidates":  candidates,
		"quarantines": quarantines,
		"stats": map[string]int{
			"candidates":  len(candidates),
			"followUp":    needsFollowUp,
			"approved":    approved,
			"published":   published,
			"quarantined": len(quarantines),
		},
	})
}

func Show(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	signal, err := model.Find[models.Signal](r, candidate.SignalID)
	if err != nil {
		return web.Fail(err)
	}

	audits, err := model.Query[models.Audit]().
		WhereEq("candidate_id", candidate.ID).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var issue *models.Issue
	found, err := model.Query[models.Issue]().WhereEq("candidate_id", candidate.ID).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		issue = &found
	}

	user := models.CurrentUser(r)

	return inertia.Render("Candidates/Show", inertia.Props{
		"candidate":   candidate,
		"signal":      signal,
		"audits":      audits,
		"issue":       issue,
		"isPublisher": user != nil && user.Role == models.RolePublisher,
		"threshold":   services.From(r).ConfidenceThreshold,
	})
}

package candidates

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/triage"
)

type UpdateCandidate struct {
	Title             string  `json:"title"`
	Description       string  `json:"description"`
	Priority          string  `json:"priority"`
	SuggestedAssignee *string `json:"suggested_assignee"`
	Labels            string  `json:"labels"`
}

func (f *UpdateCandidate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required, rule.Max(20000)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.PriorityP1, models.PriorityP2, models.PriorityP3)),
		rule.Field(&f.SuggestedAssignee, rule.Max(255)),
		rule.Field(&f.Labels, rule.Max(500)),
	)
}

func Update(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateCandidate]()
	if err != nil {
		return web.Fail(err)
	}

	err = triage.Edit(r, models.CurrentUser(r), &candidate, triage.EditInput{
		Title:             form.Title,
		Description:       form.Description,
		Priority:          form.Priority,
		SuggestedAssignee: form.SuggestedAssignee,
		Labels:            splitLabels(form.Labels),
	})
	if err != nil {
		return invalid(err)
	}

	inertia.Flash(r, "toast", "Candidate updated. The edit is in the audit log.")

	return web.RedirectRoute("candidates.show", "candidate", candidate.ID)
}

type AnswerFollowUp struct {
	Answer string `json:"answer"`
}

func (f *AnswerFollowUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Answer, rule.Required, rule.Max(5000)),
	)
}

func Answer(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AnswerFollowUp]()
	if err != nil {
		return web.Fail(err)
	}

	if err := triage.Answer(r, models.CurrentUser(r), &candidate, form.Answer); err != nil {
		return invalid(err)
	}

	inertia.Flash(r, "toast", "Follow-up answer stored as evidence.")

	return web.RedirectRoute("candidates.show", "candidate", candidate.ID)
}

type RecordOverride struct {
	Reason string `json:"reason"`
}

func (f *RecordOverride) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(2000)),
	)
}

func Override(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RecordOverride]()
	if err != nil {
		return web.Fail(err)
	}

	if err := triage.Override(r, models.CurrentUser(r), &candidate, form.Reason); err != nil {
		return invalid(err)
	}

	inertia.Flash(r, "toast", "Publisher override recorded.")

	return web.RedirectRoute("candidates.show", "candidate", candidate.ID)
}

type ApproveCandidate struct {
	P1Confirmed bool   `json:"p1_confirmed"`
	P1Note      string `json:"p1_note"`
}

func Approve(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[ApproveCandidate]()
	if err != nil {
		return web.Fail(err)
	}

	if err := triage.Approve(r, models.CurrentUser(r), &candidate, form.P1Confirmed, form.P1Note); err != nil {
		return invalid(err)
	}

	inertia.Flash(r, "toast", "Candidate approved. Publish it when you are ready.")

	return web.RedirectRoute("candidates.show", "candidate", candidate.ID)
}

type RejectCandidate struct {
	Reason string `json:"reason"`
}

func (f *RejectCandidate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(2000)),
	)
}

func Reject(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.Candidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RejectCandidate]()
	if err != nil {
		return web.Fail(err)
	}

	if err := triage.Reject(r, models.CurrentUser(r), &candidate, form.Reason); err != nil {
		return invalid(err)
	}

	inertia.Flash(r, "toast", "Candidate rejected. The reason is in the audit log.")

	return web.RedirectRoute("candidates.show", "candidate", candidate.ID)
}

func invalid(err error) *web.Response {
	switch {
	case errors.Is(err, triage.ErrPublisherOnly):
		return web.Invalid("role", err.Error())
	case errors.Is(err, triage.ErrReasonRequired):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, triage.ErrFollowUpUnresolved):
		return web.Invalid("follow_up_answer", err.Error())
	case errors.Is(err, triage.ErrP1NoteRequired):
		return web.Invalid("p1_note", err.Error())
	case errors.Is(err, triage.ErrNotApproved):
		return web.Invalid("publish", err.Error())
	case errors.Is(err, triage.ErrCannotApprove):
		return web.Invalid("approve", err.Error())
	case errors.Is(err, triage.ErrCannotReject):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, triage.ErrCannotEdit):
		return web.Invalid("edit", err.Error())
	default:
		return web.Fail(err)
	}
}

func splitLabels(value string) []string {
	parts := strings.Split(value, ",")
	labels := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			labels = append(labels, part)
		}
	}

	return labels
}

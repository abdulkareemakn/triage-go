package triage

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type EditInput struct {
	Title             string
	Description       string
	Priority          string
	SuggestedAssignee *string
	Labels            []string
}

func Edit(ctx context.Context, actor *models.User, candidate *models.Candidate, input EditInput) error {
	if candidate.Status == models.StatusPublished || candidate.Status == models.StatusApproved || candidate.Status == models.StatusRejected {
		return ErrCannotEdit
	}

	before := snapshot(candidate)

	assignee := trimPtr(input.SuggestedAssignee)
	if err := model.Update(ctx, candidate, db.Values{
		"title":              strings.TrimSpace(input.Title),
		"description":        strings.TrimSpace(input.Description),
		"priority":           input.Priority,
		"suggested_assignee": assignee,
		"labels":             db.NewJSON(input.Labels),
	}); err != nil {
		return err
	}

	return recordAudit(ctx, "edit", actor, candidate, &candidate.SignalID, before, snapshot(candidate))
}

func Answer(ctx context.Context, actor *models.User, candidate *models.Candidate, answer string) error {
	if candidate.Status == models.StatusPublished || candidate.Status == models.StatusRejected {
		return ErrCannotEdit
	}

	before := snapshot(candidate)

	answer = strings.TrimSpace(answer)
	evidence := candidate.Evidence
	if evidence != "" {
		evidence += "\n\n"
	}
	evidence += "Follow-up answer: " + answer

	values := db.Values{
		"follow_up_answer": answer,
		"evidence":         evidence,
		"status":           models.StatusReady,
	}
	if err := model.Update(ctx, candidate, values); err != nil {
		return err
	}

	return recordAudit(ctx, "follow_up", actor, candidate, &candidate.SignalID, before, snapshot(candidate))
}

func Override(ctx context.Context, actor *models.User, candidate *models.Candidate, reason string) error {
	if actor.Role != models.RolePublisher {
		return ErrPublisherOnly
	}

	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrReasonRequired
	}
	if candidate.Status == models.StatusPublished || candidate.Status == models.StatusRejected {
		return ErrCannotEdit
	}

	before := snapshot(candidate)

	if err := model.Update(ctx, candidate, db.Values{
		"override_reason": reason,
		"status":          models.StatusReady,
	}); err != nil {
		return err
	}

	return recordAudit(ctx, "override", actor, candidate, &candidate.SignalID, before, snapshot(candidate))
}

func Approve(ctx context.Context, actor *models.User, candidate *models.Candidate, p1Confirmed bool, p1Note string) error {
	if actor.Role != models.RolePublisher {
		return ErrPublisherOnly
	}
	if candidate.Status == models.StatusPublished || candidate.Status == models.StatusRejected {
		return ErrCannotApprove
	}
	if candidate.NeedsFollowUp && !candidate.FollowUpCleared() {
		return ErrFollowUpUnresolved
	}

	p1Note = strings.TrimSpace(p1Note)
	if candidate.RequiresConfirmation() && (!p1Confirmed || p1Note == "") {
		return ErrP1NoteRequired
	}

	before := snapshot(candidate)
	now := date.Now(ctx)

	values := db.Values{
		"status":       models.StatusApproved,
		"approved_by":  actor.ID,
		"approved_at":  now,
		"p1_confirmed": p1Confirmed,
	}
	if candidate.RequiresConfirmation() {
		values["p1_note"] = p1Note
	}

	if err := model.Update(ctx, candidate, values); err != nil {
		return err
	}

	return recordAudit(ctx, "approve", actor, candidate, &candidate.SignalID, before, snapshot(candidate))
}

func Reject(ctx context.Context, actor *models.User, candidate *models.Candidate, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrReasonRequired
	}
	if candidate.Status == models.StatusPublished {
		return ErrCannotReject
	}

	before := snapshot(candidate)
	now := date.Now(ctx)

	if err := model.Update(ctx, candidate, db.Values{
		"status":           models.StatusRejected,
		"rejected_by":      actor.ID,
		"rejected_at":      now,
		"rejection_reason": reason,
	}); err != nil {
		return err
	}

	return recordAudit(ctx, "reject", actor, candidate, &candidate.SignalID, before, snapshot(candidate))
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

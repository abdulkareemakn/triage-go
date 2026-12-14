package triage

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/models"
	"app/services"
)

func recordAudit(ctx context.Context, action string, actor *models.User, candidate *models.Candidate, signalID *int64, before, after map[string]any) error {
	tenantID := services.From(ctx).TenantID
	var candidateID *int64
	if candidate != nil {
		candidateID = &candidate.ID
		if candidate.TenantID != "" {
			tenantID = candidate.TenantID
		}
	}

	audit := models.Audit{
		TenantID:      tenantID,
		CorrelationID: uuid.New().String(),
		Action:        action,
		ActorName:     "System",
		CandidateID:   candidateID,
		SignalID:      signalID,
		Before:        db.NewJSON(orEmpty(before)),
		After:         db.NewJSON(orEmpty(after)),
		CreatedAt:     date.Now(ctx),
	}

	if actor != nil {
		actorID := actor.ID
		audit.ActorID = &actorID
		audit.ActorName = actor.Name
	}

	return model.Create(ctx, &audit)
}

func orEmpty(values map[string]any) map[string]any {
	if values == nil {
		return map[string]any{}
	}

	return values
}

func snapshot(candidate *models.Candidate) map[string]any {
	return map[string]any{
		"title":              candidate.Title,
		"description":        candidate.Description,
		"priority":           candidate.Priority,
		"evidence":           candidate.Evidence,
		"confidence":         candidate.Confidence,
		"suggested_assignee": candidate.SuggestedAssignee,
		"labels":             candidate.Labels.V,
		"status":             candidate.Status,
		"needs_follow_up":    candidate.NeedsFollowUp,
		"follow_up_question": candidate.FollowUpQuestion,
		"follow_up_answer":   candidate.FollowUpAnswer,
		"override_reason":    candidate.OverrideReason,
		"approved_by":        candidate.ApprovedBy,
		"approved_at":        formatTime(candidate.ApprovedAt),
		"p1_confirmed":       candidate.P1Confirmed,
		"p1_note":            candidate.P1Note,
		"rejected_by":        candidate.RejectedBy,
		"rejected_at":        formatTime(candidate.RejectedAt),
		"rejection_reason":   candidate.RejectionReason,
		"published_at":       formatTime(candidate.PublishedAt),
		"issue_url":          candidate.IssueURL,
	}
}

func formatTime(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UTC().Format(time.RFC3339)
}

// RecordRoleSwitch logs a role event, which FR-21 lists next to the candidate
// transitions.
func RecordRoleSwitch(ctx context.Context, actor *models.User) error {
	return recordAudit(ctx, "role", actor, nil, nil, nil, map[string]any{
		"role": actor.Role,
	})
}

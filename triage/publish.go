package triage

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/github"
	"app/models"
	"app/services"
)

// publishIssue is the single call path to the external tracker. The body always
// carries the candidate marker, so a created issue can be traced back.
func publishIssue(ctx context.Context, candidate *models.Candidate) (github.Issue, error) {
	return services.From(ctx).GitHub.CreateIssue(ctx, candidate.ID, candidate.Title, issueBody(candidate))
}

func issueBody(candidate *models.Candidate) string {
	return fmt.Sprintf("%s\n\n---\nPriority: %s\nConfidence: %.0f%%\nSignal: #%d\n\n<!-- triage-candidate:%d -->",
		strings.TrimSpace(candidate.Description),
		candidate.Priority,
		candidate.Confidence*100,
		candidate.SignalID,
		candidate.ID,
	)
}

// Publish creates the external issue exactly once. The candidates row is locked,
// an existing issue is reused, and issues.candidate_id is unique, so a retry
// cannot create a second issue.
func Publish(ctx context.Context, actor *models.User, candidate *models.Candidate) (*models.Issue, error) {
	if actor.Role != models.RolePublisher {
		return nil, ErrPublisherOnly
	}

	var published models.Issue

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.Table("candidates").WhereEq("id", candidate.ID).LockForUpdate().First[models.Candidate](ctx)
		if err != nil {
			return err
		}

		existing, err := model.Query[models.Issue]().WhereEq("candidate_id", locked.ID).First(ctx)
		if err == nil {
			published = existing
			*candidate = locked

			if locked.Status != models.StatusPublished {
				now := date.Now(ctx)
				return model.Update(ctx, candidate, db.Values{
					"status":       models.StatusPublished,
					"published_at": now,
					"issue_url":    existing.URL,
				})
			}

			return nil
		}
		if !db.IsNotFound(err) {
			return err
		}

		if locked.Status != models.StatusApproved {
			return ErrNotApproved
		}

		before := snapshot(&locked)

		created, err := publishIssue(ctx, &locked)
		if err != nil {
			return err
		}

		issue := models.Issue{
			CandidateID: locked.ID,
			Provider:    "github",
			ExternalID:  created.ExternalID,
			URL:         created.URL,
		}
		if err := model.Create(ctx, &issue); err != nil {
			return err
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &locked, db.Values{
			"status":       models.StatusPublished,
			"published_at": now,
			"issue_url":    created.URL,
		}); err != nil {
			return err
		}

		if err := recordAudit(ctx, "publish", actor, &locked, &locked.SignalID, before, snapshot(&locked)); err != nil {
			return err
		}

		*candidate = locked
		published = issue

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &published, nil
}

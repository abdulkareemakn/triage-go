package triage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
)

type IngestInput struct {
	TenantID   string
	SourceType string
	Provenance string
	Content    string
}

type IngestResult struct {
	Signal        *models.Signal
	Candidate     *models.Candidate
	Quarantine    *models.Quarantine
	NeedsFollowUp bool
}

// extractCandidate is the single seam between ingest and the configured AI
// provider. Provider and API key are read from the environment in services.New.
func extractCandidate(ctx context.Context, content string) (ai.Draft, string, error) {
	return services.From(ctx).AI.Extract(ctx, content)
}

// Ingest normalises a signal, asks the model for a candidate, validates the
// output, and either creates the candidate or quarantines the response.
func Ingest(ctx context.Context, input IngestInput) (IngestResult, error) {
	content := strings.TrimSpace(input.Content)
	now := date.Now(ctx)

	signal := models.Signal{
		TenantID:    input.TenantID,
		SourceType:  input.SourceType,
		Provenance:  input.Provenance,
		ContentHash: contentHash(content),
		Content:     content,
		ReceivedAt:  now,
	}
	if err := model.Create(ctx, &signal); err != nil {
		return IngestResult{}, err
	}

	result := IngestResult{Signal: &signal}

	draft, raw, err := extractCandidate(ctx, content)
	if err != nil {
		if !errors.Is(err, ai.ErrInvalidOutput) {
			return result, err
		}

		quarantine := models.Quarantine{
			TenantID:  signal.TenantID,
			SignalID:  signal.ID,
			Reason:    err.Error(),
			RawOutput: raw,
			CreatedAt: now,
		}
		if err := model.Create(ctx, &quarantine); err != nil {
			return result, err
		}

		if err := recordAudit(ctx, "quarantine", nil, nil, &signal.ID, nil, map[string]any{
			"reason":     quarantine.Reason,
			"raw_output": quarantine.RawOutput,
		}); err != nil {
			return result, err
		}

		result.Quarantine = &quarantine

		return result, nil
	}

	threshold := services.From(ctx).ConfidenceThreshold
	candidate := models.Candidate{
		SignalID:          signal.ID,
		TenantID:          signal.TenantID,
		Title:             draft.Title,
		Description:       draft.Description,
		Priority:          draft.Priority,
		Evidence:          draft.Evidence,
		Confidence:        draft.Confidence,
		SuggestedAssignee: draft.SuggestedAssignee,
		Labels:            db.NewJSON(draft.Labels),
		Status:            models.StatusReady,
		NeedsFollowUp:     draft.Confidence < threshold,
	}
	if candidate.NeedsFollowUp {
		candidate.Status = models.StatusNeedsFollowUp
		question := followUpQuestion
		candidate.FollowUpQuestion = &question
	}

	if err := model.Create(ctx, &candidate); err != nil {
		return result, err
	}

	if err := recordAudit(ctx, "create", nil, &candidate, &signal.ID, nil, snapshot(&candidate)); err != nil {
		return result, err
	}

	result.Candidate = &candidate
	result.NeedsFollowUp = candidate.NeedsFollowUp

	return result, nil
}

const followUpQuestion = "What is the expected behaviour, which account or environment is affected, and how often does it happen?"

func contentHash(content string) string {
	sum := sha256.Sum256([]byte(content))

	return hex.EncodeToString(sum[:])
}

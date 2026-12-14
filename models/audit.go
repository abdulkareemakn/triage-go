package models

import (
	"time"

	"go.laravel.com/db"
)

// Audit is append-only: the application only ever inserts rows into the audits
// table and exposes no update or delete path for them.
type Audit struct {
	ID            int64                   `json:"id"`
	TenantID      string                  `json:"tenant_id"`
	CorrelationID string                  `json:"correlation_id"`
	Action        string                  `json:"action"`
	ActorName     string                  `json:"actor_name"`
	ActorID       *int64                  `json:"actor_id"`
	CandidateID   *int64                  `json:"candidate_id"`
	SignalID      *int64                  `json:"signal_id"`
	Before        db.JSON[map[string]any] `json:"before"`
	After         db.JSON[map[string]any] `json:"after"`
	CreatedAt     time.Time               `json:"created_at"`
}

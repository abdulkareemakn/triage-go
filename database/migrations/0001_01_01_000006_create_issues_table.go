package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The unique candidate_id is what makes publication idempotent: a retry can
// never store a second issue for the same candidate.
func createIssuesTable(ctx context.Context) error {
	return schema.Create(ctx, "issues", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("candidate_id").Constrained().CascadeOnDelete()
		table.String("provider")
		table.String("external_id")
		table.String("url")
		table.Timestamps()
		table.Unique("candidate_id")
	})
}

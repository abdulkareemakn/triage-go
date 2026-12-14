package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditsAndQuarantinesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "audits", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id")
		table.String("correlation_id")
		table.String("action")
		table.String("actor_name")
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("candidate_id").Nullable().References("candidates").NullOnDelete()
		table.ForeignID("signal_id").Nullable().References("signals").NullOnDelete()
		table.JSONB("before")
		table.JSONB("after")
		table.Timestamp("created_at")
		table.Index("candidate_id", "created_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "quarantines", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id")
		table.ForeignID("signal_id").Constrained().CascadeOnDelete()
		table.String("reason")
		table.Text("raw_output")
		table.Timestamp("created_at")
	})
}

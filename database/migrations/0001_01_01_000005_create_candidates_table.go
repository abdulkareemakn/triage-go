package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCandidatesTable(ctx context.Context) error {
	return schema.Create(ctx, "candidates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("signal_id").Constrained().CascadeOnDelete()
		table.String("tenant_id")
		table.String("title")
		table.Text("description")
		table.String("priority")
		table.Text("evidence")
		table.Double("confidence")
		table.String("suggested_assignee").Nullable()
		table.JSONB("labels")
		table.String("status").Default("ready")
		table.Boolean("needs_follow_up").Default(false)
		table.Text("follow_up_question").Nullable()
		table.Text("follow_up_answer").Nullable()
		table.Text("override_reason").Nullable()
		table.ForeignID("approved_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("approved_at").Nullable()
		table.Boolean("p1_confirmed").Default(false)
		table.Text("p1_note").Nullable()
		table.ForeignID("rejected_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("rejected_at").Nullable()
		table.Text("rejection_reason").Nullable()
		table.Timestamp("published_at").Nullable()
		table.String("issue_url").Nullable()
		table.Timestamps()
		table.Index("tenant_id", "status")
	})
}

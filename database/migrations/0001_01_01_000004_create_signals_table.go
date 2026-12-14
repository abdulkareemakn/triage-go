package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSignalsTable(ctx context.Context) error {
	return schema.Create(ctx, "signals", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id")
		table.String("source_type")
		table.String("provenance")
		table.String("content_hash")
		table.Text("content")
		table.Timestamp("received_at")
		table.Timestamps()
		table.Index("tenant_id", "content_hash")
	})
}

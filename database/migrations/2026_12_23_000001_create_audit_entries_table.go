package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_entries", func(table *schema.Blueprint) {
		table.ID()
		table.String("actor")
		table.String("action")
		table.String("subject")
		table.Timestamp("created_at")
	})
}

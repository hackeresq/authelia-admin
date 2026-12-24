package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLogoToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Binary("logo").Nullable()
		table.String("logo_type").Default("")
	})
}

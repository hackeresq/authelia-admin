package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addConsentAndLifespansToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.String("consent_mode").Default("")
		table.String("consent_duration").Default("")
		table.JSON("allowed_groups").Default("[]")
		table.String("lifespan").Default("")
		table.JSON("token_lifespans").Default("{}")
	})
}

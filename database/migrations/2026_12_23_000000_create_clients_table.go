package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClientsTable(ctx context.Context) error {
	return schema.Create(ctx, "clients", func(table *schema.Blueprint) {
		table.ID()
		table.String("client_id").Unique()
		table.String("name")
		table.Boolean("public")
		table.String("secret_hash")
		table.String("policy")
		table.Boolean("require_pkce")
		table.String("token_auth_method")
		table.JSON("redirect_uris")
		table.JSON("scopes")
		table.Timestamps()
	})
}

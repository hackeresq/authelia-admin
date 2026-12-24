package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "2026_12_23_000000_create_clients_table", Run: createClientsTable},
	{Name: "2026_12_23_000001_create_audit_entries_table", Run: createAuditEntriesTable},
	{Name: "2026_12_24_000000_add_consent_and_lifespans_to_clients_table", Run: addConsentAndLifespansToClientsTable},
	{Name: "2026_12_25_000000_add_logo_to_clients_table", Run: addLogoToClientsTable},
}

package feature_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/authelia"
	"app/models"
	"app/services"
	"app/tests"
)

const existingConfig = `
authentication_backend:
  file:
    path: /config/data/users.yml
    watch: true
identity_providers:
  oidc:
    hmac_secret: their-own-hmac-secret
    clients:
      - client_id: nextcloud
        client_name: Nextcloud
        client_secret: $pbkdf2-sha512$310000$theirs$hash
        authorization_policy: one_factor
        consent_mode: implicit
        audience: [https://nextcloud.example.com]
        redirect_uris:
          - https://nextcloud.example.com/apps/oidc_login/oidc
        scopes: [openid, profile, email, groups]
      - client_id: app
        public: true
        redirect_uris: [app://callback]
`

// existingInstall builds a client for an Authelia that was configured by
// hand, with an administrator in its users file.
func existingInstall(t *testing.T, config string) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	store := services.From(client.Context()).Authelia

	if err := os.WriteFile(filepath.Join(store.Dir, "configuration.yml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(config, "/config/data/users.yml") {
		if err := os.Mkdir(filepath.Join(store.Dir, "data"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if store.Incompatibility() != "" {
		return client
	}

	admin := tests.CreateUser(t, client, tests.AdminUsername, "admins")

	return client.ActingAs(&models.Admin{Username: admin.Username, Password: admin.Password})
}

type fakeContainer struct{ files []string }

func (f fakeContainer) ConfigFiles(context.Context) ([]string, error) {
	return f.files, nil
}

func TestTheUsersFileIsFoundWhereTheConfigurationPutsIt(t *testing.T) {
	client := existingInstall(t, existingConfig)
	store := services.From(client.Context()).Authelia

	if _, err := os.Stat(filepath.Join(store.Dir, "data", "users.yml")); err != nil {
		t.Fatalf("the administrator wasn't written to the configured users file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.Dir, "users_database.yml")); err == nil {
		t.Error("a second users file was created at the default path")
	}

	client.Get("/users").AssertOK().AssertPropCount("users", 1)
	client.NewBrowser().WithIP(tests.LANAddress).Post("/login", credentials(tests.AdminUsername, tests.AdminPassword)).AssertRedirect("/")
}

func TestAnLDAPInstallationIsReportedAsIncompatible(t *testing.T) {
	client := existingInstall(t, "authentication_backend:\n  ldap:\n    address: ldap://openldap\n")

	client.Get("/").AssertStatus(503).AssertInertia("Incompatible")
	client.Get("/setup").AssertStatus(503).AssertInertia("Incompatible")
}

func TestAUsersFileOutsideTheSharedDirectoryIsReportedAsIncompatible(t *testing.T) {
	client := existingInstall(t, "authentication_backend:\n  file:\n    path: /etc/authelia/users.yml\n")

	client.Get("/login").AssertStatus(503).AssertInertia("Incompatible")
}

func TestClientsFromTheConfigurationCanBeImported(t *testing.T) {
	client := existingInstall(t, existingConfig)

	client.Get("/clients").
		AssertPropCount("notices", 1).
		AssertProp("notices.0.import", true)

	client.Post("/client-imports", nil).AssertRedirect("/clients").AssertPropCount("notices", 0).AssertPropCount("clients", 2)

	nextcloud := findClient(t, client, "nextcloud")
	if nextcloud.SecretHash != "$pbkdf2-sha512$310000$theirs$hash" || nextcloud.Policy != "one_factor" || nextcloud.TokenAuthMethod != models.TokenAuthAny || nextcloud.ConsentMode != "implicit" {
		t.Errorf("nextcloud imported as %+v", nextcloud)
	}

	app := findClient(t, client, "app")
	if !app.Public || app.Name != "app" || app.Policy != "two_factor" || len(app.Scopes.V) != 4 {
		t.Errorf("app imported as %+v", app)
	}

	client.Post("/client-imports", nil)
	client.AssertDatabaseCount("clients", 2)
}

func TestTheImportNoticeNamesSettingsThatWontCarryOver(t *testing.T) {
	client := existingInstall(t, existingConfig)

	detail := client.Get("/").Prop[string]("notices.0.detail")
	if !strings.Contains(detail, "nextcloud (audience)") {
		t.Errorf("the notice doesn't name nextcloud's audience: %s", detail)
	}
}

func TestAnInstallationWithItsOwnProviderKeepsItsSecrets(t *testing.T) {
	client := existingInstall(t, existingConfig)
	services.From(client.Context()).Restarter = &fakeRestarter{}

	client.Post("/client-imports", nil)
	createClient(t, client, clientForm())
	client.Post("/deployments", nil)

	live := liveOIDC(t, client.Context())
	for _, want := range []string{"client_id: nextcloud", "client_id: grafana", "$pbkdf2-sha512$310000$theirs$hash"} {
		if !strings.Contains(live, want) {
			t.Errorf("oidc.yml lacks %q", want)
		}
	}
	for _, unwanted := range []string{"hmac_secret", "jwks", "PRIVATE KEY"} {
		if strings.Contains(live, unwanted) {
			t.Errorf("oidc.yml holds %q although configuration.yml configures the provider", unwanted)
		}
	}
}

func TestTheDashboardWarnsWhenAutheliaDoesntWatchItsUsersFile(t *testing.T) {
	client := existingInstall(t, "authentication_backend:\n  file:\n    path: /config/users_database.yml\n")

	client.Get("/").AssertProp("notices.0.title", "User changes need a restart of Authelia")
}

func TestTheDashboardWarnsWhenAutheliaDoesntLoadTheClientsFile(t *testing.T) {
	client := actingAsAdmin(t)
	svc := services.From(client.Context())

	svc.Container = fakeContainer{files: []string{"/config/configuration.yml"}}
	client.Get("/").AssertProp("notices.0.title", "Authelia doesn't load oidc.yml")

	svc.Container = fakeContainer{files: []string{"/config/oidc.yml", "/config/configuration.yml"}}
	client.Get("/").AssertProp("notices.0.title", "Authelia loads oidc.yml before configuration.yml")

	svc.Container = fakeContainer{files: []string{"/config/configuration.yml", "/config/oidc.yml"}}
	client.Get("/").AssertPropCount("notices", 0)
}

func findClient(t *testing.T, client *laraveltest.Client, id string) models.Client {
	t.Helper()

	found, err := modelQueryClient(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return found
}

var _ authelia.ConfigLister = fakeContainer{}

func TestADeployThatWouldDropUnimportedClientsIsRefused(t *testing.T) {
	client := existingInstall(t, existingConfig)
	restarter := &fakeRestarter{}
	services.From(client.Context()).Restarter = restarter

	createClient(t, client, clientForm())

	message := client.From("/clients").Post("/deployments", nil).AssertRedirect("/clients").Flash[string]("error")
	if !strings.Contains(message, "nextcloud, app") || !strings.Contains(message, "Nothing was deployed") {
		t.Errorf("the refusal says %q", message)
	}
	if restarter.restarts != 0 || strings.Contains(liveOIDC(t, client.Context()), "grafana") {
		t.Errorf("the deploy went ahead: %d restarts", restarter.restarts)
	}

	client.Post("/client-imports", nil)
	client.From("/clients").Post("/deployments", nil).AssertFlash("success", "Authelia restarted with your changes.")

	live := liveOIDC(t, client.Context())
	for _, want := range []string{"client_id: grafana", "client_id: nextcloud", "client_id: app"} {
		if !strings.Contains(live, want) {
			t.Errorf("oidc.yml lacks %q", want)
		}
	}
}

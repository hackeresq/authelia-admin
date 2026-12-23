package feature_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/authelia"
	"app/models"
	"app/services"
)

func clientForm() url.Values {
	return url.Values{
		"client_id":         {"grafana"},
		"name":              {"Grafana"},
		"policy":            {"two_factor"},
		"token_auth_method": {"client_secret_basic"},
		"redirect_uris[]":   {"https://grafana.example.com/login/generic_oauth"},
		"scopes[]":          {"openid", "profile", "email"},
	}
}

func modelQueryClient(ctx context.Context, id string) (models.Client, error) {
	return model.Query[models.Client]().WhereEq("client_id", id).First(ctx)
}

func createClient(t *testing.T, client *laraveltest.Client, form url.Values) models.Client {
	t.Helper()

	client.Post("/clients", form)

	created, err := model.Query[models.Client]().WhereEq("client_id", form.Get("client_id")).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return created
}

func TestAdministratorsCanCreateAConfidentialClient(t *testing.T) {
	client := actingAsAdmin(t)

	response := client.Post("/clients", clientForm())

	created, err := model.Query[models.Client]().WhereEq("client_id", "grafana").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	secret := response.AssertRedirectToRoute("clients.edit", &created).
		AssertInertia("Clients/Edit").
		AssertProp("client.client_id", "grafana").
		AssertPropMissing("client.secret_hash").
		Flash[string]("clientSecret")

	if !authelia.CheckPassword(secret, created.SecretHash) {
		t.Error("the secret shown to the administrator doesn't match the stored hash")
	}

	client.AssertDatabaseHas("audit_entries", db.Values{"action": "Created client", "subject": "grafana"})
}

func TestAPublicClientHasNoSecretAndAlwaysUsesPKCE(t *testing.T) {
	client := actingAsAdmin(t)
	form := clientForm()
	form.Set("public", "1")

	created := createClient(t, client, form)

	if created.SecretHash != "" || !created.RequirePKCE {
		t.Errorf("public client stored as %+v", created)
	}
}

func TestCreatingAClientValidatesItsFields(t *testing.T) {
	client := actingAsAdmin(t)
	createClient(t, client, clientForm())

	client.Post("/clients", clientForm()).AssertInvalid("client_id")

	client.Post("/clients", url.Values{
		"client_id":         {"has spaces"},
		"name":              {""},
		"policy":            {"no_factor"},
		"token_auth_method": {"none"},
		"redirect_uris[]":   {"not-a-uri"},
		"scopes[]":          {"profile", "admin"},
	}).AssertInvalid("client_id", "name", "policy", "token_auth_method", "redirect_uris.0", "scopes")
}

func TestAdministratorsCanUpdateAClient(t *testing.T) {
	client := actingAsAdmin(t)
	created := createClient(t, client, clientForm())

	form := clientForm()
	form.Set("name", "Grafana Dashboards")
	form.Set("policy", "one_factor")
	form["redirect_uris[]"] = []string{"https://grafana.example.com/a", "https://grafana.example.com/b"}

	client.Put(client.Route("clients.update", &created), form).AssertRedirectToRoute("clients.edit", &created)

	updated := client.Find[models.Client](created.ID)
	if updated.Name != "Grafana Dashboards" || updated.Policy != "one_factor" || len(updated.RedirectURIs.V) != 2 {
		t.Errorf("client stored as %+v", updated)
	}
	if updated.SecretHash != created.SecretHash {
		t.Error("updating a client replaced its secret")
	}
}

func TestRegeneratingASecretShowsTheNewOneOnce(t *testing.T) {
	client := actingAsAdmin(t)
	created := createClient(t, client, clientForm())

	secret := client.Post(client.Route("clients.secret.store", &created), nil).
		AssertRedirectToRoute("clients.edit", &created).
		Flash[string]("clientSecret")

	updated := client.Find[models.Client](created.ID)
	if updated.SecretHash == created.SecretHash {
		t.Fatal("the secret's hash didn't change")
	}

	client.GetRoute("clients.edit", &created).AssertFlashMissing("clientSecret")
	if !authelia.CheckPassword(secret, updated.SecretHash) {
		t.Error("the secret shown to the administrator doesn't match the stored hash")
	}
}

func TestAdministratorsCanDeleteAClient(t *testing.T) {
	client := actingAsAdmin(t)
	created := createClient(t, client, clientForm())

	client.Delete(client.Route("clients.destroy", &created)).AssertRedirect("/clients")

	client.AssertModelMissing(&created)
}

func TestAClientCanBeLimitedToGroupsWithItsOwnLifespans(t *testing.T) {
	client := actingAsAdmin(t)
	services.From(client.Context()).Restarter = &fakeRestarter{}

	form := clientForm()
	form["allowed_groups[]"] = []string{"family", "admins"}
	form.Set("consent_mode", "pre-configured")
	form.Set("consent_duration", "1 week")
	form.Set("access_token_lifespan", "2h")
	created := createClient(t, client, form)

	if created.ConsentMode != "pre-configured" || len(created.AllowedGroups.V) != 2 || created.TokenLifespans.V.AccessToken != "2h" {
		t.Fatalf("client stored as %+v", created)
	}

	client.Post("/deployments", nil)

	live := liveOIDC(t, client.Context())
	for _, want := range []string{"default_policy: deny", "subject: group:family", "subject: group:admins", "access_token: 2h", "consent_mode: pre-configured", "pre_configured_consent_duration: 1 week"} {
		if !strings.Contains(live, want) {
			t.Errorf("oidc.yml lacks %q", want)
		}
	}
}

func TestClientSettingsThatDontFitTogetherAreRejected(t *testing.T) {
	client := actingAsAdmin(t)

	form := clientForm()
	form.Set("policy", "a_policy_nobody_defined")
	client.Post("/clients", form).AssertInvalid("policy")

	form = clientForm()
	form.Set("access_token_lifespan", "a while")
	form.Set("consent_mode", "sometimes")
	client.Post("/clients", form).AssertInvalid("access_token_lifespan", "consent_mode")
}

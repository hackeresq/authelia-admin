package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/authelia"
	"app/models"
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

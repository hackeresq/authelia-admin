package feature_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/authelia"
	"app/services"
)

type fakeRestarter struct {
	restarts int
	fail     func(restart int) error
}

func (f *fakeRestarter) Restart(context.Context) error {
	f.restarts++
	if f.fail == nil {
		return nil
	}

	return f.fail(f.restarts)
}

func liveOIDC(t *testing.T, ctx context.Context) string {
	t.Helper()

	live, err := services.From(ctx).Authelia.LiveOIDC()
	if err != nil {
		t.Fatal(err)
	}

	return string(live)
}

func TestClientChangesArePendingUntilDeployed(t *testing.T) {
	client := actingAsAdmin(t)
	restarter := &fakeRestarter{}
	services.From(client.Context()).Restarter = restarter

	client.Get("/clients").AssertProp("pendingChanges", false)

	createClient(t, client, clientForm())
	client.Get("/clients").AssertProp("pendingChanges", true)

	client.From("/clients").Post("/deployments", nil).AssertRedirect("/clients")

	if restarter.restarts != 1 {
		t.Errorf("Authelia restarted %d times, want 1", restarter.restarts)
	}

	live := liveOIDC(t, client.Context())
	for _, want := range []string{"client_id: grafana", "hmac_secret:", "BEGIN PRIVATE KEY", "$pbkdf2-sha512$"} {
		if !strings.Contains(live, want) {
			t.Errorf("oidc.yml lacks %q", want)
		}
	}

	client.Get("/clients").AssertProp("pendingChanges", false)
	client.AssertDatabaseHas("audit_entries", db.Values{"action": "Deployed clients"})
}

func TestAFailedDeployRestoresThePreviousConfiguration(t *testing.T) {
	client := actingAsAdmin(t)
	restarter := &fakeRestarter{}
	services.From(client.Context()).Restarter = restarter

	createClient(t, client, clientForm())
	client.Post("/deployments", nil)
	deployed := liveOIDC(t, client.Context())

	form := clientForm()
	form.Set("client_id", "broken")
	createClient(t, client, form)

	restarter.fail = func(restart int) error {
		if restart == 2 {
			return errors.New("Authelia did not become healthy")
		}

		return nil
	}

	client.From("/clients").Post("/deployments", nil).
		AssertRedirect("/clients").
		AssertFlash("error", "The deploy failed: Authelia did not become healthy; the previous configuration was restored")

	if restarter.restarts != 3 {
		t.Errorf("Authelia restarted %d times, want a failed restart and one more after restoring", restarter.restarts)
	}
	if liveOIDC(t, client.Context()) != deployed {
		t.Error("oidc.yml wasn't restored to the configuration that last worked")
	}

	client.Get("/clients").AssertProp("pendingChanges", true)
	client.AssertDatabaseMissing("audit_entries", db.Values{"subject": "broken", "action": "Deployed clients"})
}

func TestWithoutDockerADeployOnlyWritesTheConfiguration(t *testing.T) {
	client := actingAsAdmin(t)

	if _, manual := services.From(client.Context()).Restarter.(authelia.ManualRestart); !manual {
		t.Fatal("without DOCKER_HOST, the restarter should be manual")
	}

	createClient(t, client, clientForm())
	client.From("/clients").Post("/deployments", nil).AssertRedirect("/clients")

	if !strings.Contains(liveOIDC(t, client.Context()), "client_id: grafana") {
		t.Error("oidc.yml lacks the new client")
	}
}

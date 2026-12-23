package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/authelia"
	"app/services"
)

func accessVersion(t *testing.T, store *authelia.Store) string {
	t.Helper()

	access, err := store.AccessControl()
	if err != nil {
		t.Fatal(err)
	}

	return access.Version
}

func TestTheAccessControlPageShowsTheRules(t *testing.T) {
	client := actingAsAdmin(t)

	client.Get("/access-control").
		AssertInertia("AccessControl").
		AssertProp("editable", true).
		AssertProp("access.default_policy", "deny").
		AssertPropCount("access.rules", 1).
		AssertProp("access.rules.0.domains", []string{"*.example.com"}).
		AssertProp("access.rules.0.policy", "two_factor").
		AssertProp("canCheck", false)
}

func TestAdministratorsCanChangeTheRules(t *testing.T) {
	client := actingAsAdmin(t)
	svc := services.From(client.Context())
	restarter := &fakeRestarter{}
	svc.Restarter = restarter

	client.PutJSON("/access-control", map[string]any{
		"version":        accessVersion(t, svc.Authelia),
		"default_policy": "deny",
		"rules": []map[string]any{
			{"original": -1, "domains": []string{"public.example.com"}, "policy": "bypass"},
			{"original": 0, "domains": []string{"*.example.com"}, "policy": "one_factor", "subjects": []string{"group:family", "user:jane"}},
		},
	})

	config := configuration(t, client)
	for _, want := range []string{"'public.example.com'", "policy: 'bypass'", "policy: 'one_factor'", "['group:family']", "['user:jane']", "session:"} {
		if !strings.Contains(config, want) {
			t.Errorf("configuration.yml lacks %q:\n%s", want, config)
		}
	}
	if strings.Index(config, "public.example.com") > strings.Index(config, "*.example.com") || restarter.restarts != 1 {
		t.Errorf("the new rule isn't first, or Authelia restarted %d times", restarter.restarts)
	}
}

func TestRulesAreValidated(t *testing.T) {
	client := actingAsAdmin(t)
	store := services.From(client.Context()).Authelia
	before := configuration(t, client)

	client.PutJSON("/access-control", map[string]any{
		"version":        accessVersion(t, store),
		"default_policy": "maybe",
		"rules": []map[string]any{
			{"original": -1, "domains": []string{"app.example.com"}, "policy": "sometimes", "subjects": []string{"jane"}, "resources": []string{"("}, "methods": []string{"FETCH"}},
		},
	}).AssertInvalid("default_policy", "rules.0.policy", "rules.0.subjects.0", "rules.0.resources.0", "rules.0.methods.0")

	client.PutJSON("/access-control", map[string]any{
		"version":        accessVersion(t, store),
		"default_policy": "deny",
		"rules":          []map[string]any{{"original": -1, "domains": []string{}, "policy": "deny"}},
	}).AssertInvalid("rules.0.domains")

	if configuration(t, client) != before {
		t.Error("invalid rules changed configuration.yml")
	}
}

func TestRulesAutheliaRejectsNeverReachIt(t *testing.T) {
	client := actingAsAdmin(t)
	svc := services.From(client.Context())
	restarter := &fakeRestarter{}
	svc.Restarter = restarter
	commander := withCommander(client)
	commander.err = &authelia.CommandError{
		Arguments: []string{"validate-config"},
		Output:    "Configuration parsed and loaded with errors:\n\n\t - access_control: rule #1: 'policy' option 'bypass' is not supported when 'subject' option is configured\n",
	}
	before := configuration(t, client)

	client.From("/access-control").PutJSON("/access-control", map[string]any{
		"version":        accessVersion(t, svc.Authelia),
		"default_policy": "deny",
		"rules":          []map[string]any{{"original": -1, "domains": []string{"app.example.com"}, "policy": "bypass", "subjects": []string{"group:family"}}},
	})

	commander.ran(t, "validate-config", "--config", "/config/configuration.draft.yml,/config/oidc.yml")
	if configuration(t, client) != before || restarter.restarts != 0 {
		t.Errorf("rejected rules were written, or Authelia restarted %d times", restarter.restarts)
	}
}

func TestTheDraftIsRemovedAfterValidation(t *testing.T) {
	client := actingAsAdmin(t)
	svc := services.From(client.Context())
	svc.Restarter = &fakeRestarter{}
	withCommander(client)

	client.PutJSON("/access-control", map[string]any{
		"version":        accessVersion(t, svc.Authelia),
		"default_policy": "deny",
		"rules":          []map[string]any{{"original": 0, "domains": []string{"*.example.com"}, "policy": "one_factor"}},
	})

	if _, err := os.Stat(filepath.Join(svc.Authelia.Dir, "configuration.draft.yml")); err == nil {
		t.Error("the draft configuration was left behind")
	}
}

func TestAdministratorsCanAskWhichRuleARequestMatches(t *testing.T) {
	client := actingAsAdmin(t)
	commander := withCommander(client)

	client.PostJSON("/access-control/checks", map[string]any{"url": "https://app.example.com/x", "username": "admin", "method": "POST", "ip": "192.168.1.9"})
	commander.ran(t, "access-control", "check-policy", "--url=https://app.example.com/x", "--username=admin", "--groups=admins", "--method=POST", "--ip=192.168.1.9")

	client.PostJSON("/access-control/checks", map[string]any{"url": "not a url"}).AssertInvalid("url")
	client.PostJSON("/access-control/checks", map[string]any{"url": "https://app.example.com", "username": "nobody"}).AssertInvalid("username")
}

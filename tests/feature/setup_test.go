package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/authelia"
	"app/services"
	"app/tests"
)

func installForm() url.Values {
	return url.Values{
		"token":                 {tests.SetupToken},
		"domain":                {"example.com"},
		"url":                   {"https://auth.example.com"},
		"policy":                {"two_factor"},
		"username":              {"corey"},
		"display_name":          {"Corey"},
		"email":                 {"corey@example.com"},
		"password":              {tests.AdminPassword},
		"password_confirmation": {tests.AdminPassword},
	}
}

func TestAFreshInstallationSendsEveryoneToSetup(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/setup")
	client.Get("/login").AssertRedirect("/setup")
	client.Get("/setup").AssertOK().AssertInertia("Setup").AssertProp("configExists", false)
}

func TestSetupNeedsTheSetupToken(t *testing.T) {
	client := tests.New(t)
	form := installForm()
	form.Set("token", "a guess")

	client.Post("/setup", form).AssertInvalid("token")

	if services.From(client.Context()).Authelia.ConfigExists() {
		t.Error("setup wrote a configuration without the setup token")
	}
}

func TestSetupRejectsAnAutheliaURLOutsideTheDomain(t *testing.T) {
	client := tests.New(t)
	form := installForm()
	form.Set("url", "https://auth.example.org")

	client.Post("/setup", form).AssertInvalid("url")
}

func TestSetupWritesTheConfigurationAndTheFirstAdministrator(t *testing.T) {
	client := tests.New(t)
	store := services.From(client.Context()).Authelia

	client.Post("/setup", installForm()).AssertRedirect("/")

	config, err := os.ReadFile(filepath.Join(store.Dir, "configuration.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"domain: 'example.com'", "authelia_url: 'https://auth.example.com'", "path: '/config/users_database.yml'"} {
		if !strings.Contains(string(config), want) {
			t.Errorf("configuration.yml lacks %q", want)
		}
	}

	user, err := store.User("corey")
	if err != nil {
		t.Fatal(err)
	}
	if !store.IsAdmin(user) || !authelia.CheckPassword(tests.AdminPassword, user.Password) {
		t.Errorf("corey isn't an administrator with the chosen password: %+v", user)
	}

	client.Get("/").AssertOK().AssertInertia("Dashboard")
}

func TestSetupOnlyCreatesTheAdministratorWhenAConfigurationExists(t *testing.T) {
	client := tests.New(t)
	store := services.From(client.Context()).Authelia
	existing := []byte("# written by hand\n")
	if err := os.WriteFile(filepath.Join(store.Dir, "configuration.yml"), existing, 0o600); err != nil {
		t.Fatal(err)
	}

	client.Get("/setup").AssertInertia("Setup").AssertProp("configExists", true)

	form := installForm()
	form.Del("domain")
	form.Del("url")
	form.Del("policy")
	client.Post("/setup", form).AssertRedirect("/")

	config, err := os.ReadFile(filepath.Join(store.Dir, "configuration.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(config) != string(existing) {
		t.Errorf("setup replaced an existing configuration.yml with:\n%s", config)
	}
}

func TestSetupClosesOnceAnAdministratorExists(t *testing.T) {
	client, _ := tests.NewInstalled(t)

	client.Get("/setup").AssertRedirect("/login")
	client.Post("/setup", installForm()).AssertRedirect("/login")

	if _, err := services.From(client.Context()).Authelia.User("corey"); err == nil {
		t.Error("setup created a second administrator after it had completed")
	}
}

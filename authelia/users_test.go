package authelia

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const handWrittenUsers = `# Our family's accounts.
users:
  jane:
    # Jane asked for this address.
    displayname: Jane
    email: jane@example.com
    password: $argon2id$v=19$m=65536,t=3,p=4$abc$def
    given_name: Jane
    groups:
      - admins
`

func TestEditingUsersKeepsCommentsAndUnknownFields(t *testing.T) {
	store := NewStore(t.TempDir(), "/config", "admins")
	if err := os.WriteFile(filepath.Join(store.Dir, usersFile), []byte(handWrittenUsers), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := store.CreateUser(User{Username: "john", DisplayName: "John", Email: "john@example.com", Groups: []string{"family"}, Password: "$hash"}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateUser(User{Username: "jane", DisplayName: "Jane Doe", Email: "jane@example.com", Groups: []string{"admins", "family"}}); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(store.Dir, usersFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Our family's accounts.", "# Jane asked for this address.", "given_name: Jane", "$argon2id$v=19$m=65536,t=3,p=4$abc$def"} {
		if !strings.Contains(string(contents), want) {
			t.Errorf("the users file lost %q:\n%s", want, contents)
		}
	}

	jane, err := store.User("jane")
	if err != nil {
		t.Fatal(err)
	}
	if jane.DisplayName != "Jane Doe" || len(jane.Groups) != 2 {
		t.Errorf("jane is %+v", jane)
	}

	if _, err := store.User("john"); err != nil {
		t.Errorf("john wasn't added: %v", err)
	}
}

func TestSetupIsNeededUntilAnEnabledAdminExists(t *testing.T) {
	store := NewStore(t.TempDir(), "/config", "admins")

	assertSetupNeeded := func(want bool) {
		t.Helper()

		needed, err := store.SetupNeeded()
		if err != nil {
			t.Fatal(err)
		}
		if needed != want {
			t.Errorf("SetupNeeded() = %v, want %v", needed, want)
		}
	}

	assertSetupNeeded(true)

	if err := store.WriteConfig(Bootstrap{Domain: "example.com", URL: "https://auth.example.com", Policy: "two_factor"}); err != nil {
		t.Fatal(err)
	}
	assertSetupNeeded(true)

	if err := store.CreateUser(User{Username: "jane", Groups: []string{"admins"}, Disabled: true}); err != nil {
		t.Fatal(err)
	}
	assertSetupNeeded(true)

	if err := store.UpdateUser(User{Username: "jane", Groups: []string{"admins"}}); err != nil {
		t.Fatal(err)
	}
	assertSetupNeeded(false)

	if err := store.WriteConfig(Bootstrap{}); err != ErrConfigExists {
		t.Errorf("WriteConfig over an existing configuration returned %v", err)
	}
}

func TestOIDCWithoutClientsConfiguresNothing(t *testing.T) {
	store := NewStore(t.TempDir(), "/config", "admins")

	rendered, err := store.RenderOIDC(nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rendered), "identity_providers") {
		t.Errorf("oidc.yml configures a provider without clients:\n%s", rendered)
	}
	if _, err := os.Stat(filepath.Join(store.Dir, signingKeyFile)); err == nil {
		t.Error("a signing key was generated before any client needed it")
	}
}

func TestOIDCKeepsItsSecretsBetweenRenders(t *testing.T) {
	store := NewStore(t.TempDir(), "/config", "admins")
	clients := []Client{
		{ID: "web", Name: "Web", Secret: "$hash", Policy: "two_factor", RedirectURIs: []string{"https://web.example.com/cb"}, Scopes: []string{"openid", "offline_access"}, TokenAuthMethod: "client_secret_basic"},
		{ID: "app", Name: "App", Secret: "$ignored", Public: true, Policy: "one_factor", RequirePKCE: true, RedirectURIs: []string{"app://cb"}, Scopes: []string{"openid"}},
	}

	first, err := store.RenderOIDC(clients)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.RenderOIDC(clients)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Error("rendering the same clients twice gave different files")
	}

	for _, want := range []string{"- refresh_token", "token_endpoint_auth_method: none", "pkce_challenge_method: S256"} {
		if !strings.Contains(string(first), want) {
			t.Errorf("oidc.yml lacks %q", want)
		}
	}
	if strings.Contains(string(first), "$ignored") {
		t.Error("a public client kept a secret")
	}
	if strings.Index(string(first), "client_id: app") > strings.Index(string(first), "client_id: web") {
		t.Error("clients aren't ordered by ID")
	}
}

func TestAutheliasOwnTemplateDoesntCountAsAConfiguration(t *testing.T) {
	store := NewStore(t.TempDir(), "/config", "admins")
	template := "###############\n##   Authelia Configuration   ##\n###############\n# storage:\n#   local: {}\nidentity_validation:\n  reset_password:\n    jwt_secret: 'a_very_important_secret'\nsession:\n  secret: 'insecure_session_secret'\n"
	if err := os.WriteFile(filepath.Join(store.Dir, configFile), []byte(template), 0o600); err != nil {
		t.Fatal(err)
	}

	if store.ConfigExists() {
		t.Fatal("the template Authelia's image writes was taken for a configuration")
	}

	if err := store.WriteConfig(Bootstrap{Domain: "example.com", URL: "https://auth.example.com", Policy: "two_factor"}); err != nil {
		t.Fatal(err)
	}
	if !store.ConfigExists() {
		t.Error("the written configuration doesn't count as one")
	}
}

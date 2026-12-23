package authelia

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const handWrittenRules = `# My configuration.
access_control:
  default_policy: deny
  networks:
    - name: lan
      networks: ['192.168.1.0/24']
  rules:
    # Public status page.
    - domain: status.example.com
      policy: bypass
    - domain_regex: '^user-(?P<User>\w+)\.example\.com$'
      policy: one_factor
    - domain: ['app.example.com', 'wiki.example.com']
      policy: two_factor
      subject:
        - ['group:family']
        - ['user:jane']
    - domain: vault.example.com
      policy: two_factor
      subject: ['group:admins', 'group:ops']
session:
  secret: keep-me
`

func accessStore(t *testing.T) *Store {
	t.Helper()

	store := NewStore(t.TempDir(), "/config", "admins")
	if err := os.WriteFile(filepath.Join(store.Dir, configFile), []byte(handWrittenRules), 0o600); err != nil {
		t.Fatal(err)
	}

	return store
}

func TestAccessControlRulesAreReadAsAFormCanShowThem(t *testing.T) {
	access, err := accessStore(t).AccessControl()
	if err != nil {
		t.Fatal(err)
	}

	if access.DefaultPolicy != "deny" || len(access.Rules) != 4 || len(access.Networks) != 1 || access.Networks[0] != "lan" {
		t.Fatalf("read %+v", access)
	}

	status, pattern, apps, vault := access.Rules[0], access.Rules[1], access.Rules[2], access.Rules[3]
	if len(status.Advanced) != 0 || status.Domains[0] != "status.example.com" || status.Policy != "bypass" {
		t.Errorf("the status rule is %+v", status)
	}
	if len(pattern.Advanced) != 1 || pattern.Advanced[0] != "domain_regex" {
		t.Errorf("a rule with domain_regex isn't marked as advanced: %+v", pattern)
	}
	if len(apps.Advanced) != 0 || len(apps.Domains) != 2 || strings.Join(apps.Subjects, " ") != "group:family user:jane" {
		t.Errorf("the apps rule is %+v", apps)
	}
	if len(vault.Advanced) != 1 {
		t.Errorf("subjects that must all match aren't marked as advanced: %+v", vault)
	}
}

func TestSavingAccessControlKeepsWhatAFormCantShow(t *testing.T) {
	store := accessStore(t)

	access, err := store.AccessControl()
	if err != nil {
		t.Fatal(err)
	}

	// Move the vault rule first, change the apps rule, drop the status rule,
	// and add a new one.
	apps := access.Rules[2]
	apps.Policy, apps.Subjects, apps.Networks = "one_factor", []string{"group:family"}, []string{"lan"}
	access.Rules = []Rule{
		access.Rules[3],
		access.Rules[1],
		apps,
		{Original: -1, Domains: []string{"*.example.com"}, Policy: "two_factor", Methods: []string{"GET"}},
	}
	access.DefaultPolicy = "two_factor"

	if _, err := store.SetAccessControl(access); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(store.Dir, configFile))
	if err != nil {
		t.Fatal(err)
	}
	config := string(contents)

	for _, want := range []string{"# My configuration.", "secret: keep-me", "name: lan", `domain_regex: '^user-(?P<User>\w+)\.example\.com$'`, "subject: ['group:admins', 'group:ops']", "subject: 'group:family'", "'*.example.com'"} {
		if !strings.Contains(config, want) {
			t.Errorf("configuration.yml lost %q:\n%s", want, config)
		}
	}
	if strings.Contains(config, "status.example.com") {
		t.Error("a deleted rule is still there")
	}
	if strings.Index(config, "vault.example.com") > strings.Index(config, "domain_regex") {
		t.Error("the rules weren't reordered")
	}

	saved, err := store.AccessControl()
	if err != nil {
		t.Fatal(err)
	}
	if saved.DefaultPolicy != "two_factor" || len(saved.Rules) != 4 || saved.Rules[2].Policy != "one_factor" || saved.Rules[2].Networks[0] != "lan" || saved.Rules[3].Methods[0] != "GET" {
		t.Errorf("read back %+v", saved)
	}

	if _, err := store.SetAccessControl(access); err != ErrConfigChanged {
		t.Errorf("saving rules read from an older configuration returned %v", err)
	}
}

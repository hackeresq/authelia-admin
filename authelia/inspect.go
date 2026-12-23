package authelia

import (
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Inspection is what configuration.yml says about the parts of Authelia this
// application manages.
type Inspection struct {
	// Readable is false when configuration.yml is missing or isn't plain
	// YAML, such as a file that uses Authelia's template filter.
	Readable bool
	// LDAP reports that users live in an LDAP server, not in a users file.
	LDAP bool
	// UsersPath is the users file as Authelia's container sees it, or "".
	UsersPath string
	// Watch reports whether Authelia reloads the users file when it changes.
	Watch bool
	// OwnProvider reports that configuration.yml configures OpenID Connect
	// itself, so its secrets and signing keys stay there.
	OwnProvider bool
	// Clients are the clients that configuration.yml defines.
	Clients []ForeignClient
	// Policies and Lifespans name the custom OpenID Connect authorization
	// policies and token lifespans that configuration.yml defines.
	Policies  []string
	Lifespans []string
	// DatabasePath is Authelia's SQLite database as its container sees it,
	// or "" when it stores its data elsewhere.
	DatabasePath string
	// NotificationsPath is the file Authelia writes its emails to, as its
	// container sees it, or "" when it sends them.
	NotificationsPath string
	// SMTP is how Authelia sends email, or nil when it doesn't.
	SMTP *SMTP
	// PortalURL is where users reach Authelia.
	PortalURL string
}

// SMTP is Authelia's notifier.smtp configuration.
type SMTP struct {
	Address  string `yaml:"address" json:"address"`
	Username string `yaml:"username" json:"username"`
	Password string `yaml:"password" json:"-"`
	Sender   string `yaml:"sender" json:"sender"`
	// DisableRequireTLS lets Authelia send email without encryption.
	DisableRequireTLS bool `yaml:"disable_require_tls" json:"-"`
}

// ForeignClient is a client defined outside this application.
type ForeignClient struct {
	Client
	// Unsupported names the client's settings this application can't manage,
	// which an import would lose.
	Unsupported []string
}

type configDocument struct {
	AuthenticationBackend struct {
		File *struct {
			Path  string `yaml:"path"`
			Watch bool   `yaml:"watch"`
		} `yaml:"file"`
		LDAP *yaml.Node `yaml:"ldap"`
	} `yaml:"authentication_backend"`
	IdentityProviders struct {
		OIDC *struct {
			Clients               []map[string]any `yaml:"clients"`
			AuthorizationPolicies map[string]any   `yaml:"authorization_policies"`
			Lifespans             struct {
				Custom map[string]any `yaml:"custom"`
			} `yaml:"lifespans"`
		} `yaml:"oidc"`
	} `yaml:"identity_providers"`
	Storage struct {
		Local *struct {
			Path string `yaml:"path"`
		} `yaml:"local"`
	} `yaml:"storage"`
	Notifier struct {
		Filesystem *struct {
			Filename string `yaml:"filename"`
		} `yaml:"filesystem"`
		SMTP *SMTP `yaml:"smtp"`
	} `yaml:"notifier"`
	Session struct {
		Cookies []struct {
			AutheliaURL string `yaml:"authelia_url"`
		} `yaml:"cookies"`
	} `yaml:"session"`
}

// Inspect reads configuration.yml without changing it.
func (s *Store) Inspect() Inspection {
	contents, err := s.read(configFile)
	if err != nil || contents == nil || isTemplate(contents) {
		return Inspection{}
	}

	var document configDocument
	if err := yaml.Unmarshal(contents, &document); err != nil {
		return Inspection{}
	}

	inspection := Inspection{Readable: true, LDAP: document.AuthenticationBackend.LDAP != nil}
	if file := document.AuthenticationBackend.File; file != nil {
		inspection.UsersPath, inspection.Watch = file.Path, file.Watch
	}

	if provider := document.IdentityProviders.OIDC; provider != nil {
		inspection.OwnProvider = true
		inspection.Policies = sortedKeys(provider.AuthorizationPolicies)
		inspection.Lifespans = sortedKeys(provider.Lifespans.Custom)
		for _, settings := range provider.Clients {
			inspection.Clients = append(inspection.Clients, foreignClient(settings, inspection.Policies))
		}
	}

	if local := document.Storage.Local; local != nil {
		inspection.DatabasePath = local.Path
	}
	if filesystem := document.Notifier.Filesystem; filesystem != nil {
		inspection.NotificationsPath = filesystem.Filename
	}
	inspection.SMTP = document.Notifier.SMTP
	if len(document.Session.Cookies) > 0 {
		inspection.PortalURL = document.Session.Cookies[0].AutheliaURL
	}

	return inspection
}

// UsersFileError explains why this application can't reach the users file.
type UsersFileError struct {
	Path        string
	InternalDir string
}

func (e *UsersFileError) Error() string {
	return fmt.Sprintf("authelia: the users file %s is outside %s, the directory shared with this application", e.Path, e.InternalDir)
}

// usersPath returns the users file as this application sees it: the file
// configuration.yml names, found through the shared directory.
func (s *Store) usersPath() (string, error) {
	if s.UsersFile != "" {
		return s.UsersFile, nil
	}

	configured := s.Inspect().UsersPath
	if configured == "" {
		return usersFile, nil
	}

	relative, inside := s.shared(configured)
	if !inside {
		return "", &UsersFileError{Path: configured, InternalDir: s.InternalDir}
	}

	return relative, nil
}

// shared turns a path inside Authelia's container into one relative to the
// shared directory, and reports whether the path is inside that directory.
func (s *Store) shared(internal string) (string, bool) {
	return strings.CutPrefix(path.Clean(internal), path.Clean(s.InternalDir)+"/")
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	return keys
}

var defaultScopes = []string{"openid", "groups", "profile", "email"}

func foreignClient(settings map[string]any, policies []string) ForeignClient {
	client := ForeignClient{Client: Client{
		ID:              text(settings["client_id"]),
		Name:            text(settings["client_name"]),
		Secret:          text(settings["client_secret"]),
		Public:          settings["public"] == true,
		Policy:          text(settings["authorization_policy"]),
		RequirePKCE:     settings["require_pkce"] == true,
		RedirectURIs:    texts(settings["redirect_uris"]),
		Scopes:          texts(settings["scopes"]),
		TokenAuthMethod: text(settings["token_endpoint_auth_method"]),
		ConsentMode:     text(settings["consent_mode"]),
		ConsentDuration: text(settings["pre_configured_consent_duration"]),
		Lifespan:        text(settings["lifespan"]),
	}}

	if client.Name == "" {
		client.Name = client.ID
	}
	if len(client.Scopes) == 0 {
		client.Scopes = slices.Clone(defaultScopes)
	}

	unsupported := func(setting string) {
		client.Unsupported = append(client.Unsupported, setting)
	}

	switch client.Policy {
	case "":
		client.Policy = "two_factor"
	case "one_factor", "two_factor":
	default:
		if !slices.Contains(policies, client.Policy) {
			unsupported("authorization_policy " + client.Policy)
			client.Policy = "two_factor"
		}
	}

	switch client.TokenAuthMethod {
	case "", "client_secret_basic", "client_secret_post":
	case "none":
		client.TokenAuthMethod = ""
		if !client.Public {
			unsupported("token_endpoint_auth_method none")
		}
	default:
		unsupported("token_endpoint_auth_method " + client.TokenAuthMethod)
		client.TokenAuthMethod = ""
	}

	rendered := client.normalized()
	for setting, value := range settings {
		switch setting {
		case "client_id", "client_name", "client_secret", "public", "authorization_policy", "require_pkce", "redirect_uris", "scopes",
			"token_endpoint_auth_method", "consent_mode", "pre_configured_consent_duration", "lifespan":
		case "grant_types":
			if !sameSet(texts(value), rendered.GrantTypes) {
				unsupported(setting)
			}
		case "response_types":
			if !sameSet(texts(value), rendered.ResponseTypes) {
				unsupported(setting)
			}
		case "pkce_challenge_method":
			if text(value) != "S256" {
				unsupported(setting + " " + text(value))
			}
		default:
			unsupported(setting)
		}
	}

	sort.Strings(client.Unsupported)

	return client
}

func text(value any) string {
	if value == nil {
		return ""
	}

	return fmt.Sprint(value)
}

func texts(value any) []string {
	items, _ := value.([]any)

	list := make([]string, 0, len(items))
	for _, item := range items {
		list = append(list, text(item))
	}

	return list
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	sort.Strings(a)
	sort.Strings(b)

	return slices.Equal(a, b)
}

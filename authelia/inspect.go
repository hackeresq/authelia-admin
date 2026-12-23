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
			Clients []map[string]any `yaml:"clients"`
		} `yaml:"oidc"`
	} `yaml:"identity_providers"`
}

// Inspect reads configuration.yml without changing it.
func (s *Store) Inspect() Inspection {
	contents, err := s.read(configFile)
	if err != nil || contents == nil {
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
		for _, settings := range provider.Clients {
			inspection.Clients = append(inspection.Clients, foreignClient(settings))
		}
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

	relative, inside := strings.CutPrefix(path.Clean(configured), path.Clean(s.InternalDir)+"/")
	if !inside {
		return "", &UsersFileError{Path: configured, InternalDir: s.InternalDir}
	}

	return relative, nil
}

var defaultScopes = []string{"openid", "groups", "profile", "email"}

func foreignClient(settings map[string]any) ForeignClient {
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
		unsupported("authorization_policy " + client.Policy)
		client.Policy = "two_factor"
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
		case "client_id", "client_name", "client_secret", "public", "authorization_policy", "require_pkce", "redirect_uris", "scopes", "token_endpoint_auth_method":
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

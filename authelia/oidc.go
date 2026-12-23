package authelia

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	hmacSecretFile = stateDir + "/oidc_hmac_secret"
	signingKeyFile = stateDir + "/oidc_signing_key.pem"
)

// Client is an OpenID Connect relying party as Authelia configures it.
type Client struct {
	ID              string   `yaml:"client_id"`
	Name            string   `yaml:"client_name"`
	Secret          string   `yaml:"client_secret,omitempty"`
	Public          bool     `yaml:"public"`
	Policy          string   `yaml:"authorization_policy"`
	RequirePKCE     bool     `yaml:"require_pkce"`
	PKCEMethod      string   `yaml:"pkce_challenge_method,omitempty"`
	RedirectURIs    []string `yaml:"redirect_uris"`
	Scopes          []string `yaml:"scopes"`
	GrantTypes      []string `yaml:"grant_types"`
	ResponseTypes   []string `yaml:"response_types"`
	TokenAuthMethod string   `yaml:"token_endpoint_auth_method,omitempty"`
	// ConsentMode is auto, explicit, implicit, or pre-configured, or "" for
	// Authelia's default.
	ConsentMode     string `yaml:"consent_mode,omitempty"`
	ConsentDuration string `yaml:"pre_configured_consent_duration,omitempty"`
	// Lifespan names a custom lifespan, either one configuration.yml defines
	// or the one generated from TokenLifespans.
	Lifespan string `yaml:"lifespan,omitempty"`

	// AllowedGroups limits the client to members of these groups, through an
	// authorization policy generated for it.
	AllowedGroups []string `yaml:"-"`
	// TokenLifespans gives the client token lifespans of its own.
	TokenLifespans TokenLifespans `yaml:"-"`
}

// TokenLifespans holds how long a client's tokens last, as Authelia durations
// such as "1h". An empty lifespan keeps Authelia's default.
type TokenLifespans struct {
	AccessToken  string `yaml:"access_token,omitempty" json:"access_token"`
	RefreshToken string `yaml:"refresh_token,omitempty" json:"refresh_token"`
	IDToken      string `yaml:"id_token,omitempty" json:"id_token"`
}

func (l TokenLifespans) IsZero() bool {
	return l == TokenLifespans{}
}

type authorizationPolicy struct {
	DefaultPolicy string       `yaml:"default_policy"`
	Rules         []policyRule `yaml:"rules"`
}

type policyRule struct {
	Policy  string `yaml:"policy"`
	Subject string `yaml:"subject"`
}

type oidcDocument struct {
	IdentityProviders struct {
		OIDC struct {
			HMACSecret string                         `yaml:"hmac_secret,omitempty"`
			JWKS       []oidcKey                      `yaml:"jwks,omitempty"`
			Policies   map[string]authorizationPolicy `yaml:"authorization_policies,omitempty"`
			Lifespans  *struct {
				Custom map[string]TokenLifespans `yaml:"custom"`
			} `yaml:"lifespans,omitempty"`
			Clients []Client `yaml:"clients"`
		} `yaml:"oidc"`
	} `yaml:"identity_providers"`
}

type oidcKey struct {
	ID        string `yaml:"key_id"`
	Algorithm string `yaml:"algorithm"`
	Use       string `yaml:"use"`
	Key       string `yaml:"key"`
}

const oidcHeader = "# Managed by authelia-admin. Changes made here by hand are overwritten.\n"

// RenderOIDC returns the oidc.yml that configures the given clients. Authelia
// rejects an OpenID Connect provider without clients, so with none the file
// holds no configuration at all.
func (s *Store) RenderOIDC(clients []Client) ([]byte, error) {
	sso, err := s.SingleSignOn()
	if err != nil {
		return nil, err
	}

	clients = slices.Clone(clients)
	if sso.Enabled {
		clients = append(clients, sso.client(s.AdminGroup))
	}

	if len(clients) == 0 {
		return []byte(oidcHeader + "{}\n"), nil
	}

	slices.SortFunc(clients, func(a, b Client) int { return strings.Compare(a.ID, b.ID) })
	var document oidcDocument
	policies := map[string]authorizationPolicy{}
	lifespans := map[string]TokenLifespans{}

	for i := range clients {
		clients[i] = clients[i].normalized()
		generated := generatedName(clients[i].ID)

		if len(clients[i].AllowedGroups) > 0 {
			policy := authorizationPolicy{DefaultPolicy: "deny"}
			for _, group := range clients[i].AllowedGroups {
				policy.Rules = append(policy.Rules, policyRule{Policy: clients[i].Policy, Subject: "group:" + group})
			}
			policies[generated], clients[i].Policy = policy, generated
		}

		if !clients[i].TokenLifespans.IsZero() {
			lifespans[generated], clients[i].Lifespan = clients[i].TokenLifespans, generated
		}
	}

	document.IdentityProviders.OIDC.Clients = clients
	if len(policies) > 0 {
		document.IdentityProviders.OIDC.Policies = policies
	}
	if len(lifespans) > 0 {
		document.IdentityProviders.OIDC.Lifespans = &struct {
			Custom map[string]TokenLifespans `yaml:"custom"`
		}{Custom: lifespans}
	}

	if !s.ExternalProviderInUse() {
		hmacSecret, signingKey, err := s.oidcSecrets()
		if err != nil {
			return nil, err
		}

		document.IdentityProviders.OIDC.HMACSecret = hmacSecret
		document.IdentityProviders.OIDC.JWKS = []oidcKey{{ID: "main", Algorithm: "RS256", Use: "sig", Key: signingKey}}
	}

	rendered := bytes.NewBufferString(oidcHeader)
	encoder := yaml.NewEncoder(rendered)
	encoder.SetIndent(2)
	if err := encoder.Encode(document); err != nil {
		return nil, fmt.Errorf("encode %s: %w", oidcFile, err)
	}

	return rendered.Bytes(), nil
}

// ExternalProviderInUse reports whether Authelia's own configuration holds the
// OpenID Connect secrets and signing keys. Writing them to oidc.yml as well
// would replace keys that clients already trust, and Authelia refuses to
// start when a secret arrives both from a file and from its environment.
func (s *Store) ExternalProviderInUse() bool {
	return s.ExternalProvider || s.Inspect().OwnProvider
}

// LiveOIDC returns the oidc.yml Authelia loads now, or nil without one.
func (s *Store) LiveOIDC() ([]byte, error) {
	return s.read(oidcFile)
}

// EnsureOIDC writes an oidc.yml without clients unless one exists, because
// Authelia refuses to start when a configuration file it's told to load is
// missing.
func (s *Store) EnsureOIDC() error {
	live, err := s.LiveOIDC()
	if err != nil || live != nil {
		return err
	}

	empty, err := s.RenderOIDC(nil)
	if err != nil {
		return err
	}

	return s.WriteOIDC(empty)
}

// WriteOIDC replaces oidc.yml, or removes it when contents is nil.
func (s *Store) WriteOIDC(contents []byte) error {
	if contents == nil {
		return s.remove(oidcFile)
	}

	return s.write(oidcFile, contents)
}

// generatedName names the policy and lifespan generated for a client. Authelia
// reads dots in configuration keys as nesting, so the name only keeps letters
// and digits of the client's ID, and a digest keeps it unique.
func generatedName(clientID string) string {
	plain := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}

		return '_'
	}, clientID)

	digest := sha256.Sum256([]byte(clientID))

	return "admin_" + plain + "_" + hex.EncodeToString(digest[:3])
}

func (c Client) normalized() Client {
	c.GrantTypes = []string{"authorization_code"}
	if slices.Contains(c.Scopes, "offline_access") {
		c.GrantTypes = append(c.GrantTypes, "refresh_token")
	}
	c.ResponseTypes = []string{"code"}

	c.PKCEMethod = ""
	if c.RequirePKCE {
		c.PKCEMethod = "S256"
	}

	if c.Public {
		c.Secret = ""
		c.TokenAuthMethod = "none"
	}

	if c.ConsentMode != "pre-configured" {
		c.ConsentDuration = ""
	}

	return c
}

// oidcSecrets returns the provider's HMAC secret and signing key, creating
// them the first time a client needs them.
func (s *Store) oidcSecrets() (hmacSecret, signingKey string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.read(hmacSecretFile)
	if err != nil {
		return "", "", fmt.Errorf("read OIDC HMAC secret: %w", err)
	}
	if stored == nil {
		stored = []byte(RandomSecret(48))
		if err := s.write(hmacSecretFile, stored); err != nil {
			return "", "", err
		}
	}

	key, err := s.read(signingKeyFile)
	if err != nil {
		return "", "", fmt.Errorf("read OIDC signing key: %w", err)
	}
	if key == nil {
		if key, err = newSigningKey(); err != nil {
			return "", "", err
		}
		if err := s.write(signingKeyFile, key); err != nil {
			return "", "", err
		}
	}

	return string(stored), string(key), nil
}

func newSigningKey() ([]byte, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("generate OIDC signing key: %w", err)
	}

	encoded, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("encode OIDC signing key: %w", err)
	}

	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded}), nil
}

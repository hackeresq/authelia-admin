package authelia

import (
	"encoding/json"
	"fmt"
)

const (
	ssoFile = stateDir + "/sign_in.json"

	// SignInClientID is the client this application registers for itself, to
	// let administrators sign in through Authelia.
	SignInClientID = "authelia-admin"
)

// SingleSignOn is how administrators sign in to this application through Authelia.
type SingleSignOn struct {
	// Enabled offers signing in through Authelia.
	Enabled bool `json:"enabled"`
	// Required turns the password form off while Authelia is healthy.
	Required bool `json:"required"`
	// RedirectURI is where Authelia sends administrators back to.
	RedirectURI string `json:"redirect_uri"`
	// Secret is the client secret, and SecretHash the digest Authelia gets.
	Secret     string `json:"secret"`
	SecretHash string `json:"secret_hash"`
}

// SingleSignOn reads the sign-in settings. Deleting their file turns signing in
// through Authelia off, which is the way back in after a lockout.
func (s *Store) SingleSignOn() (SingleSignOn, error) {
	contents, err := s.read(ssoFile)
	if err != nil || contents == nil {
		return SingleSignOn{}, err
	}

	var sso SingleSignOn
	if err := json.Unmarshal(contents, &sso); err != nil {
		return SingleSignOn{}, fmt.Errorf("parse %s: %w", ssoFile, err)
	}

	return sso, nil
}

// SaveSingleSignOn stores the sign-in settings, creating the client's secret the
// first time signing in through Authelia is enabled.
func (s *Store) SaveSingleSignOn(sso SingleSignOn) (SingleSignOn, error) {
	if sso.Enabled && sso.Secret == "" {
		sso.Secret = RandomSecret(48)

		hash, err := HashClientSecret(sso.Secret)
		if err != nil {
			return SingleSignOn{}, err
		}
		sso.SecretHash = hash
	}
	if !sso.Enabled {
		sso.Required = false
	}

	contents, err := json.MarshalIndent(sso, "", "  ")
	if err != nil {
		return SingleSignOn{}, err
	}

	return sso, s.write(ssoFile, contents)
}

// client returns the client that lets administrators sign in through
// Authelia: only members of the admin group, and always with two factors.
func (o SingleSignOn) client(adminGroup string) Client {
	return Client{
		ID:              SignInClientID,
		Name:            "Authelia Admin",
		Secret:          o.SecretHash,
		Policy:          "two_factor",
		RequirePKCE:     true,
		RedirectURIs:    []string{o.RedirectURI},
		Scopes:          []string{"openid", "profile", "email", "groups"},
		TokenAuthMethod: "client_secret_post",
		ConsentMode:     "implicit",
		AllowedGroups:   []string{adminGroup},
	}
}

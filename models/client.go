package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/authelia"
)

const (
	PolicyOneFactor = "one_factor"
	PolicyTwoFactor = "two_factor"

	// TokenAuthAny lets a client authenticate with any method Authelia accepts.
	TokenAuthAny   = ""
	TokenAuthBasic = "client_secret_basic"
	TokenAuthPost  = "client_secret_post"
)

var ClientScopes = []string{"openid", "profile", "email", "groups", "offline_access", "address", "phone"}

// Client is an OpenID Connect client that Authelia serves once deployed.
type Client struct {
	model.Model

	ID              int64             `json:"id"`
	ClientID        string            `json:"client_id"`
	Name            string            `json:"name"`
	Public          bool              `json:"public"`
	SecretHash      string            `json:"-"`
	Policy          string            `json:"policy"`
	RequirePKCE     bool              `json:"require_pkce" db:"require_pkce"`
	TokenAuthMethod string            `json:"token_auth_method"`
	RedirectURIs    db.JSON[[]string] `json:"redirect_uris" db:"redirect_uris"`
	Scopes          db.JSON[[]string] `json:"scopes"`
	ConsentMode     string            `json:"consent_mode"`
	ConsentDuration string            `json:"consent_duration"`
	AllowedGroups   db.JSON[[]string] `json:"allowed_groups"`
	// Lifespan names a custom lifespan that configuration.yml defines.
	Lifespan       string                           `json:"lifespan"`
	TokenLifespans db.JSON[authelia.TokenLifespans] `json:"token_lifespans"`
	// Logo is an image shown beside the client here, and LogoType its media
	// type, which is empty for a client without a logo.
	Logo      []byte    `json:"-"`
	LogoType  string    `json:"logo_type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var ConsentModes = []string{"auto", "explicit", "implicit", "pre-configured"}

func (c Client) Config() authelia.Client {
	return authelia.Client{
		ID:              c.ClientID,
		Name:            c.Name,
		Secret:          c.SecretHash,
		Public:          c.Public,
		Policy:          c.Policy,
		RequirePKCE:     c.RequirePKCE,
		RedirectURIs:    c.RedirectURIs.V,
		Scopes:          c.Scopes.V,
		TokenAuthMethod: c.TokenAuthMethod,
		ConsentMode:     c.ConsentMode,
		ConsentDuration: c.ConsentDuration,
		Lifespan:        c.Lifespan,
		AllowedGroups:   c.AllowedGroups.V,
		TokenLifespans:  c.TokenLifespans.V,
	}
}

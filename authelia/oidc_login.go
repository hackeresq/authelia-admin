package authelia

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Portal signs an administrator in through Authelia's OpenID Connect
// endpoints.
type Portal struct {
	// PublicURL is where browsers reach Authelia.
	PublicURL string
	// InternalURL is where this application reaches Authelia.
	InternalURL string
}

// Identity is who Authelia says signed in.
type Identity struct {
	Username string   `json:"preferred_username"`
	Groups   []string `json:"groups"`
}

// AuthorizationURL returns where to send the browser to sign in. The
// verifier stays in the session and proves the callback belongs to it.
func (p Portal) AuthorizationURL(sso SingleSignOn, state, verifier string) string {
	challenge := sha256.Sum256([]byte(verifier))

	query := url.Values{
		"client_id":             {SignInClientID},
		"redirect_uri":          {sso.RedirectURI},
		"response_type":         {"code"},
		"scope":                 {"openid profile email groups"},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}

	return p.PublicURL + "/api/oidc/authorization?" + query.Encode()
}

// Identify exchanges the code from the callback for the administrator's
// identity.
func (p Portal) Identify(ctx context.Context, sso SingleSignOn, code, verifier string) (Identity, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {sso.RedirectURI},
		"code_verifier": {verifier},
		"client_id":     {SignInClientID},
		"client_secret": {sso.Secret},
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.InternalURL+"/api/oidc/token", strings.NewReader(form.Encode()))
	if err != nil {
		return Identity{}, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var issued struct {
		AccessToken string `json:"access_token"`
	}
	if err := p.call(request, &issued); err != nil {
		return Identity{}, fmt.Errorf("exchange the code: %w", err)
	}

	request, err = http.NewRequestWithContext(ctx, http.MethodGet, p.InternalURL+"/api/oidc/userinfo", nil)
	if err != nil {
		return Identity{}, err
	}
	request.Header.Set("Authorization", "Bearer "+issued.AccessToken)

	var identity Identity
	if err := p.call(request, &identity); err != nil {
		return Identity{}, fmt.Errorf("read the user info: %w", err)
	}
	if identity.Username == "" {
		return Identity{}, fmt.Errorf("Authelia's user info names no user")
	}

	return identity, nil
}

// call sends a request to Authelia over the internal network. Authelia works
// out its issuer from the address the request was made to and refuses plain
// HTTP, so the request says which public address it stands in for, as a
// reverse proxy would.
func (p Portal) call(request *http.Request, into any) error {
	public, err := url.Parse(p.PublicURL)
	if err != nil {
		return err
	}
	request.Header.Set("X-Forwarded-Proto", public.Scheme)
	request.Header.Set("X-Forwarded-Host", public.Host)
	request.Header.Set("Accept", "application/json")

	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		var failure struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &failure)

		return fmt.Errorf("Authelia answered %s %s %s", response.Status, failure.Error, failure.Description)
	}

	return json.Unmarshal(body, into)
}

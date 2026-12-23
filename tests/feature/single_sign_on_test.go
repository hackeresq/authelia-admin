package feature_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/authelia"
	"app/services"
	"app/tests"
)

type health bool

func (h health) Healthy(context.Context) bool { return bool(h) }

// fakeAuthelia answers the token and user info requests of a sign-in, and
// says who signed in.
func fakeAuthelia(t *testing.T, client *laraveltest.Client, username string) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Forwarded-Proto") != "https" || r.Header.Get("X-Forwarded-Host") != "auth.example.com" {
			t.Errorf("%s didn't say which public address it stands in for: %v", r.URL.Path, r.Header)
		}

		switch r.URL.Path {
		case "/api/oidc/token":
			r.ParseForm()
			if r.Form.Get("code") != "the-code" || r.Form.Get("code_verifier") == "" || r.Form.Get("client_id") != authelia.SignInClientID {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error":"invalid_grant"}`))

				return
			}
			w.Write([]byte(`{"access_token":"the-token"}`))
		case "/api/oidc/userinfo":
			if r.Header.Get("Authorization") != "Bearer the-token" {
				w.WriteHeader(http.StatusUnauthorized)

				return
			}
			w.Write([]byte(`{"preferred_username":"` + username + `","groups":["admins"]}`))
		}
	}))
	t.Cleanup(server.Close)

	services.From(client.Context()).InternalURL = server.URL
}

// enableSingleSignOn turns signing in through Authelia on, as an administrator would.
func enableSingleSignOn(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	services.From(client.Context()).Restarter = &fakeRestarter{}
	client.Put("/settings/sign-in", url.Values{"enabled": {"1"}}).AssertRedirect("/settings/sign-in")
}

// signInThroughAuthelia follows the redirect to Authelia and comes back with a code.
func signInThroughAuthelia(t *testing.T, browser *laraveltest.Client) string {
	t.Helper()

	location := browser.WithoutRedirects().Get("/auth/authelia").Header.Get("Location")
	authorize, err := url.Parse(location)
	if err != nil || !strings.HasPrefix(location, "https://auth.example.com/api/oidc/authorization?") {
		t.Fatalf("the sign-in redirected to %q", location)
	}

	query := authorize.Query()
	if query.Get("client_id") != authelia.SignInClientID || query.Get("code_challenge_method") != "S256" || query.Get("redirect_uri") == "" {
		t.Errorf("the authorization request is %v", query)
	}

	return query.Get("state")
}

func TestTurningOnSingleSignOnRegistersThisApplicationAsAClient(t *testing.T) {
	client := actingAsAdmin(t)

	client.Get("/settings/sign-in").AssertInertia("Settings/SignIn").
		AssertProp("portal", "https://auth.example.com").
		AssertProp("enabled", false)

	enableSingleSignOn(t, client)

	live := liveOIDC(t, client.Context())
	for _, want := range []string{"client_id: authelia-admin", "/auth/authelia/callback", "subject: group:admins", "default_policy: deny", "policy: two_factor"} {
		if !strings.Contains(live, want) {
			t.Errorf("oidc.yml lacks %q", want)
		}
	}

	client.NewBrowser().WithIP(tests.LANAddress).Get("/login").AssertProp("throughAuthelia", true).AssertProp("passwordAllowed", true)

	client.Put("/settings/sign-in", url.Values{"enabled": {"false"}}).AssertProp("enabled", false)
	if strings.Contains(liveOIDC(t, client.Context()), "client_id: authelia-admin") {
		t.Error("turning single sign-on off left its client in oidc.yml")
	}
}

func TestAdministratorsCanSignInThroughAuthelia(t *testing.T) {
	client := actingAsAdmin(t)
	enableSingleSignOn(t, client)
	fakeAuthelia(t, client, tests.AdminUsername)

	browser := client.NewBrowser().WithIP(tests.LANAddress)
	state := signInThroughAuthelia(t, browser)

	browser.WithoutRedirects().Get("/auth/authelia/callback?code=the-code&state=" + state).AssertRedirect("/")
	browser.Get("/").AssertInertia("Dashboard").AssertProp("auth.user.username", tests.AdminUsername)

	browser.Get("/auth/authelia/callback?code=the-code&state=" + state).AssertRedirect("/")
}

func TestASignInThatDoesntMatchTheSessionIsRefused(t *testing.T) {
	client := actingAsAdmin(t)
	enableSingleSignOn(t, client)
	fakeAuthelia(t, client, tests.AdminUsername)

	browser := client.NewBrowser().WithIP(tests.LANAddress)
	signInThroughAuthelia(t, browser)
	browser.Get("/auth/authelia/callback?code=the-code&state=forged").AssertRedirect("/login").AssertGuest()

	state := signInThroughAuthelia(t, browser)
	browser.Get("/auth/authelia/callback?code=another-code&state=" + state).AssertRedirect("/login").AssertGuest()
}

func TestUsersWhoArentAdministratorsCantSignInThroughAuthelia(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")
	enableSingleSignOn(t, client)
	fakeAuthelia(t, client, "zoe")

	browser := client.NewBrowser().WithIP(tests.LANAddress)
	state := signInThroughAuthelia(t, browser)

	browser.Get("/auth/authelia/callback?code=the-code&state="+state).
		AssertRedirect("/login").
		AssertFlash("error", "zoe isn't an administrator.").
		AssertGuest()
}

func TestThePasswordFormOnlyGoesAwayAfterSigningInThroughAuthelia(t *testing.T) {
	client := actingAsAdmin(t)
	enableSingleSignOn(t, client)
	fakeAuthelia(t, client, tests.AdminUsername)

	client.Put("/settings/sign-in", url.Values{"enabled": {"1"}, "required": {"1"}}).AssertInvalid("required")

	browser := client.NewBrowser().WithIP(tests.LANAddress)
	state := signInThroughAuthelia(t, browser)
	browser.WithoutRedirects().Get("/auth/authelia/callback?code=the-code&state=" + state)
	browser.Put("/settings/sign-in", url.Values{"enabled": {"1"}, "required": {"1"}}).AssertRedirect("/settings/sign-in")

	services.From(client.Context()).Health = health(true)
	guest := client.NewBrowser().WithIP(tests.LANAddress)
	guest.Get("/login").AssertProp("passwordAllowed", false)
	guest.Post("/login", credentials(tests.AdminUsername, tests.AdminPassword)).AssertInvalid("username").AssertGuest()

	services.From(client.Context()).Health = health(false)
	guest.Get("/login").AssertProp("passwordAllowed", true)
	guest.Post("/login", credentials(tests.AdminUsername, tests.AdminPassword)).AssertRedirect("/").AssertAuthenticated()
}

func TestTheSignInClientsIDIsReserved(t *testing.T) {
	client := actingAsAdmin(t)

	form := clientForm()
	form.Set("client_id", authelia.SignInClientID)
	client.Post("/clients", form).AssertInvalid("client_id")
}

// Package ssologins signs administrators in through Authelia itself, which
// asks for their second factor.
package ssologins

import (
	"crypto/subtle"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/authelia"
	"app/models"
	"app/services"
)

// SessionKey marks a session that was started through Authelia.
const SessionKey = "signed_in_through_authelia"

const pendingKey = "pending_authelia_sign_in"

type pending struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
}

type Callback struct {
	Code  string `json:"code"`
	State string `json:"state"`
	Error string `json:"error"`
}

func Create(r *web.Request) *web.Response {
	portal, sso, err := portal(r)
	if err != nil {
		return web.Fail(err)
	}
	if portal == nil {
		return web.RedirectRoute("login")
	}

	login := pending{State: authelia.RandomSecret(24), Verifier: authelia.RandomSecret(48)}
	r.Session().Put(pendingKey, login)

	return inertia.Location(portal.AuthorizationURL(sso, login.State, login.Verifier))
}

func Store(r *web.Request) *web.Response {
	portal, sso, err := portal(r)
	if err != nil {
		return web.Fail(err)
	}
	if portal == nil {
		return web.RedirectRoute("login")
	}

	callback, err := r.Query[Callback]()
	if err != nil {
		return web.Fail(err)
	}

	login, ok := r.Session().Pull[pending](pendingKey)
	if !ok || callback.Code == "" || subtle.ConstantTimeCompare([]byte(login.State), []byte(callback.State)) != 1 {
		return refuse(r, "Signing in through Authelia was cancelled or took too long. Try again.")
	}

	identity, err := portal.Identify(r, sso, callback.Code, login.Verifier)
	if err != nil {
		r.Report(err)

		return refuse(r, "Authelia couldn't complete the sign-in. If this keeps happening, stop Authelia to sign in with your password.")
	}

	admin, err := models.Admins{}.Find(r, identity.Username)
	if err != nil {
		return web.Fail(err)
	}
	if admin == nil {
		return refuse(r, identity.Username+" isn't an administrator.")
	}

	if err := auth.Login(r, admin, false); err != nil {
		return web.Fail(err)
	}
	r.Session().Put(SessionKey, true)

	return auth.RedirectIntendedRoute("dashboard")
}

func refuse(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "error", message)

	return web.RedirectRoute("login")
}

// portal returns Authelia's portal and this application's client at it, or
// nil when signing in through Authelia is turned off.
func portal(r *web.Request) (*authelia.Portal, authelia.SingleSignOn, error) {
	svc := services.From(r)

	sso, err := svc.Authelia.SingleSignOn()
	if err != nil || !sso.Enabled || svc.Authelia.Portal() == "" {
		return nil, sso, err
	}

	return &authelia.Portal{PublicURL: svc.Authelia.Portal(), InternalURL: svc.InternalURL}, sso, nil
}

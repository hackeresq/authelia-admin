// Package signinsettings chooses how administrators sign in here.
package signinsettings

import (
	"errors"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/handlers/ssologins"
	"app/services"
)

type SignIn struct {
	Enabled  bool `json:"enabled"`
	Required bool `json:"required"`
}

func (f *SignIn) Rules() validation.Rules {
	return validation.For(f)
}

func Edit(r *web.Request) *web.Response {
	store := services.From(r).Authelia

	sso, err := store.SingleSignOn()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/SignIn", inertia.Props{
		"portal":          store.Portal(),
		"enabled":         sso.Enabled,
		"required":        sso.Required,
		"redirectURI":     redirectURI(r),
		"throughAuthelia": r.Session().ValueOr(ssologins.SessionKey, false),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SignIn]()
	if err != nil {
		return web.Fail(err)
	}

	store := services.From(r).Authelia
	if form.Enabled && store.Portal() == "" {
		return web.Invalid("enabled", "Authelia's address isn't known. Set AUTHELIA_PORTAL_URL to where users reach Authelia.")
	}
	if form.Required && !r.Session().ValueOr(ssologins.SessionKey, false) {
		return web.Invalid("required", "Sign in through Authelia once first, so you know it works before the password form goes away.")
	}

	err = actions.SetSingleSignOn(r, form.Enabled, form.Enabled && form.Required, redirectURI(r))
	switch {
	case err == nil:
		inertia.Flash(r, "success", "Sign-in settings saved.")
	case errors.Is(err, authelia.ErrManualRestart):
		inertia.Flash(r, "warning", "Sign-in settings saved. Restart Authelia yourself to apply them.")
	default:
		r.Report(err)
		inertia.Flash(r, "error", "Authelia didn't accept the change: "+err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Changed how administrators", "sign in"); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("settings.sign-in")
}

func redirectURI(r *web.Request) string {
	return strings.TrimRight(config.From(r).App.URL, "/") + "/auth/authelia/callback"
}

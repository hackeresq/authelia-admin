// Package secondfactors removes the second factors a user has registered,
// so they can register new ones after losing a device.
package secondfactors

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/services"
)

func Destroy(r *web.Request) *web.Response {
	svc := services.From(r)

	user, err := svc.Authelia.User(r.PathValue("user"))
	if errors.Is(err, authelia.ErrUserNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if svc.Commander == nil {
		return web.Abort(http.StatusNotFound)
	}

	var removed string
	switch r.PathValue("factor") {
	case "totp":
		removed = "one-time password"
		_, err = svc.Commander.Run(r, "storage", "user", "totp", "delete", user.Username)
	case "passkeys":
		removed = "passkeys"
		_, err = svc.Commander.Run(r, "storage", "user", "webauthn", "delete", user.Username, "--all")
	default:
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		r.Report(err)
		inertia.Flash(r, "error", err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Removed the "+removed+" of", user.Username); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Removed the "+removed+" of "+user.Username+". They can register again the next time they sign in.")

	return web.Back()
}

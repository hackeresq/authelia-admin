// Package activity shows who signed in to Authelia and who is banned from it.
package activity

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/authelia"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	svc := services.From(r)
	props := inertia.Props{"available": true, "canBan": svc.Commander != nil}

	signIns, err := svc.Authelia.SignIns(r, 100)
	if errors.Is(err, authelia.ErrNoDatabase) {
		return inertia.Render("Activity", inertia.Props{"available": false, "canBan": svc.Commander != nil})
	}
	if err != nil {
		return web.Fail(err)
	}

	bans, err := svc.Authelia.Bans(r, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}

	props["signIns"], props["bans"] = signIns, bans

	return inertia.Render("Activity", props)
}

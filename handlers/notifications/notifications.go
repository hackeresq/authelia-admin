// Package notifications shows the emails Authelia wrote to a file.
package notifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	store := services.From(r).Authelia
	contents, written, available := store.Notifications()

	props := inertia.Props{
		"available": available,
		"contents":  contents,
		"sendsMail": store.Inspect().SMTP != nil,
	}
	if !written.IsZero() {
		props["writtenAt"] = written
	}

	return inertia.Render("Notifications", props)
}

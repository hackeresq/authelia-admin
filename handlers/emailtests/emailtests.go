// Package emailtests sends a test email through a mail server before
// Authelia depends on it.
package emailtests

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/emailsettings"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[emailsettings.Delivery]()
	if err != nil {
		return web.Fail(err)
	}

	mailer := form.Mailer(services.From(r).Authelia.Inspect().Mailer())
	if mailer == nil {
		return web.Invalid("method", "Choose a mail server to send a test email.")
	}

	admin := models.CurrentAdmin(r)
	body := "This is a test from Authelia Admin.\n\nIf you can read it, Authelia can send email through " + mailer.Host + " with these settings."

	if err := mailer.Send(r, admin.Email, "Authelia Admin test email", body); err != nil {
		inertia.Flash(r, "error", "The test email wasn't sent: "+err.Error())

		return web.Back()
	}

	inertia.Flash(r, "success", "A test email is on its way to "+admin.Email+".")

	return web.Back()
}

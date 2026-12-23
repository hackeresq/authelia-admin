// Package emailsettings chooses how Authelia delivers its email.
package emailsettings

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/services"
)

// Delivery is the form that describes how Authelia delivers email.
type Delivery struct {
	// Method is file or smtp.
	Method     string  `json:"method"`
	Host       string  `json:"host"`
	Port       int     `json:"port"`
	Security   string  `json:"security"`
	Username   string  `json:"username"`
	Password   *string `json:"password"`
	Sender     string  `json:"sender"`
	SenderName string  `json:"sender_name"`
}

func (f *Delivery) Rules() validation.Rules {
	fields := []validation.FieldRules{rule.Field(&f.Method, rule.Required, rule.In("file", "smtp"))}
	if f.Method == "smtp" {
		fields = append(fields,
			rule.Field(&f.Host, rule.Required, rule.Max(253), rule.Regex(`^[A-Za-z0-9.-]+$`)),
			rule.Field(&f.Port, rule.Required, rule.Between(1, 65535)),
			rule.Field(&f.Security, rule.Required, rule.In("starttls", "tls", "none")),
			rule.Field(&f.Username, rule.Max(255)),
			rule.Field(&f.Sender, rule.Required, rule.Email),
			rule.Field(&f.SenderName, rule.Max(100)),
		)
	}

	return validation.For(f, fields...)
}

// Mailer returns the mail server the form describes, or nil for delivery to
// a file. A password the form leaves empty stays the one saved for that server.
func (f Delivery) Mailer(saved *authelia.Mailer) *authelia.Mailer {
	if f.Method != "smtp" {
		return nil
	}

	mailer := &authelia.Mailer{
		Host:       f.Host,
		Port:       f.Port,
		Security:   f.Security,
		Username:   f.Username,
		Sender:     f.Sender,
		SenderName: f.SenderName,
	}

	switch {
	case f.Password != nil:
		mailer.Password = *f.Password
	case saved != nil && saved.Host == f.Host && saved.Username == f.Username:
		mailer.Password = saved.Password
	}

	return mailer
}

func Edit(r *web.Request) *web.Response {
	inspection := services.From(r).Authelia.Inspect()
	mailer := inspection.Mailer()

	return inertia.Render("Settings/Email", inertia.Props{
		"editable":    inspection.Readable,
		"mailer":      mailer,
		"hasPassword": mailer != nil && mailer.Password != "",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Delivery]()
	if err != nil {
		return web.Fail(err)
	}

	mailer := form.Mailer(services.From(r).Authelia.Inspect().Mailer())

	err = actions.SetMailer(r, mailer)
	switch {
	case err == nil:
		inertia.Flash(r, "success", "Authelia restarted with the new email settings.")
	case errors.Is(err, authelia.ErrManualRestart):
		inertia.Flash(r, "warning", "The email settings are written. Restart Authelia yourself to apply them.")
	case errors.Is(err, authelia.ErrConfigUnreadable):
		inertia.Flash(r, "error", "configuration.yml isn't plain YAML, so it can't be edited here.")

		return web.Back()
	default:
		r.Report(err)
		inertia.Flash(r, "error", "Authelia didn't accept these settings: "+err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Changed how Authelia delivers", "email"); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("settings.email")
}

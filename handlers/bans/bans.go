package bans

import (
	"context"
	"net/http"
	"net/netip"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

type NewBan struct {
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	Duration string `json:"duration"`
	Reason   string `json:"reason"`
}

func (f *NewBan) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("user", "ip")),
		rule.Field(&f.Subject, rule.Required, rule.Max(100), rule.Func(f.subject)),
		rule.Field(&f.Duration, rule.Required, rule.In("1 hour", "1 day", "1 week", "permanent")),
		rule.Field(&f.Reason, rule.Max(100)),
	)
}

func (f *NewBan) subject(ctx context.Context, field validation.Field) error {
	if f.Kind == "ip" {
		if _, err := netip.ParseAddr(field.String()); err != nil {
			return field.Fail("Enter an IP address, like 203.0.113.7.")
		}

		return nil
	}

	if _, err := services.From(ctx).Authelia.User(field.String()); err != nil {
		return field.Fail("No user has this username.")
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	commander := services.From(r).Commander
	if commander == nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[NewBan]()
	if err != nil {
		return web.Fail(err)
	}

	arguments := []string{"storage", "bans", form.Kind, "add", form.Subject}
	if form.Duration == "permanent" {
		arguments = append(arguments, "--permanent")
	} else {
		arguments = append(arguments, "--duration", form.Duration)
	}
	if form.Reason != "" {
		arguments = append(arguments, "--reason", form.Reason)
	}

	if _, err := commander.Run(r, arguments...); err != nil {
		r.Report(err)
		inertia.Flash(r, "error", err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Banned", form.Subject); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Banned "+form.Subject+".")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	commander := services.From(r).Commander
	if commander == nil {
		return web.Abort(http.StatusNotFound)
	}

	id, err := r.PathInt("ban")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := commander.Run(r, "storage", "bans", r.PathValue("kind"), "revoke", "--id", strconv.FormatInt(id, 10)); err != nil {
		r.Report(err)
		inertia.Flash(r, "error", err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Lifted a ban on a", r.PathValue("kind")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "The ban is lifted.")

	return web.Back()
}

// Package setup holds the wizard that prepares a fresh Authelia installation.
package setup

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/authelia"
	"app/models"
	"app/services"
)

// Required sends every visitor to the wizard until setup is complete.
type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if reason := services.From(r).Authelia.Incompatibility(); reason != "" {
		return incompatible(reason)
	}

	needed, err := services.From(r).Authelia.SetupNeeded()
	if err != nil {
		return web.Fail(err)
	}
	if needed {
		return web.RedirectRoute("setup")
	}

	return next(r)
}

// Pending lets visitors reach the wizard only while setup is incomplete.
type Pending struct{}

func (Pending) Handle(r *web.Request, next web.Next) *web.Response {
	if reason := services.From(r).Authelia.Incompatibility(); reason != "" {
		return incompatible(reason)
	}

	needed, err := services.From(r).Authelia.SetupNeeded()
	if err != nil {
		return web.Fail(err)
	}
	if !needed {
		return web.RedirectRoute("login")
	}

	return next(r)
}

// incompatible explains why this Authelia installation can't be managed,
// instead of failing on every page that reads its users.
func incompatible(reason string) *web.Response {
	return inertia.Render("Incompatible", inertia.Props{"reason": reason}).WithStatus(http.StatusServiceUnavailable)
}

type Install struct {
	Token       string `json:"token"`
	Domain      string `json:"domain" transform:"lowercase"`
	URL         string `json:"url"`
	Policy      string `json:"policy"`
	Username    string `json:"username" transform:"lowercase"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

func (f *Install) Rules(r *web.Request) (validation.Rules, error) {
	fields := []validation.FieldRules{
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Username, rule.Required, rule.Max(64), rule.Regex(`^[a-z0-9._-]+$`)),
		rule.Field(&f.DisplayName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Confirmed),
	}

	if !services.From(r).Authelia.ConfigExists() {
		fields = append(fields,
			rule.Field(&f.Domain, rule.Required, rule.Max(253), rule.Regex(`^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$`)),
			rule.Field(&f.URL, rule.Required, rule.URLSchemes("https")),
			rule.Field(&f.Policy, rule.Required, rule.In(models.PolicyOneFactor, models.PolicyTwoFactor)),
		)
	}

	return validation.For(f, fields...), nil
}

func Create(r *web.Request) *web.Response {
	svc := services.From(r)
	svc.SetupToken.Announce(r)

	return inertia.Render("Setup", inertia.Props{
		"configExists": svc.Authelia.ConfigExists(),
		"adminGroup":   svc.Authelia.AdminGroup,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Install]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	if !svc.SetupToken.Matches(form.Token) {
		return web.Invalid("token", "This setup token doesn't match the one in the container's logs.")
	}

	writeConfig := !svc.Authelia.ConfigExists()
	if writeConfig && !servedUnder(form.URL, form.Domain) {
		return web.Invalid("url", "The Authelia URL must be on "+form.Domain+" or one of its subdomains.")
	}

	if _, err := svc.Authelia.User(form.Username); err == nil {
		return web.Invalid("username", "This username already exists in Authelia's users file.")
	} else if !errors.Is(err, authelia.ErrUserNotFound) {
		return web.Fail(err)
	}

	hash, err := authelia.HashPassword(form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := authelia.User{
		Username:    form.Username,
		DisplayName: form.DisplayName,
		Email:       form.Email,
		Groups:      []string{svc.Authelia.AdminGroup},
		Password:    hash,
	}
	if err := svc.Authelia.CreateUser(user); err != nil {
		return web.Fail(err)
	}

	if writeConfig {
		bootstrap := authelia.Bootstrap{Domain: form.Domain, URL: form.URL, Policy: form.Policy}
		if err := svc.Authelia.WriteConfig(bootstrap); err != nil {
			return web.Fail(err)
		}
	}

	if err := svc.Authelia.EnsureOIDC(); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Setup is complete. Welcome!")
	if writeConfig {
		if err := svc.Restarter.Restart(r); err != nil {
			slog.WarnContext(r, "Authelia did not restart after setup.", "error", err)
			inertia.Flash(r, "warning", "The configuration is written, but Authelia isn't running with it yet: "+err.Error())
		}
	}

	admin := models.Admin{Username: user.Username, DisplayName: user.DisplayName, Email: user.Email, Password: hash}
	if err := auth.Login(r, &admin, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func servedUnder(rawURL, domain string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(parsed.Hostname())

	return host == domain || strings.HasSuffix(host, "."+domain)
}

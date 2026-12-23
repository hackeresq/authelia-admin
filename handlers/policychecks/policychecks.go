// Package policychecks asks Authelia which rule a request would match.
package policychecks

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

type Check struct {
	URL      string `json:"url"`
	Username string `json:"username"`
	Method   string `json:"method"`
	IP       string `json:"ip"`
}

func (f *Check) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(2000)),
		rule.Field(&f.Username, rule.Max(64)),
		rule.Field(&f.Method, rule.In("GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS")),
		rule.Field(&f.IP, rule.IP),
	)
}

func Store(r *web.Request) *web.Response {
	svc := services.From(r)
	if svc.Commander == nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Check]()
	if err != nil {
		return web.Fail(err)
	}

	arguments := []string{"access-control", "check-policy", "--url=" + form.URL}
	if form.Username != "" {
		user, err := svc.Authelia.User(form.Username)
		if err != nil {
			return web.Invalid("username", "No user has this username. Leave it empty to check as a visitor who isn't signed in.")
		}

		arguments = append(arguments, "--username="+user.Username)
		if len(user.Groups) > 0 {
			arguments = append(arguments, "--groups="+strings.Join(user.Groups, ","))
		}
	}
	if form.Method != "" {
		arguments = append(arguments, "--method="+form.Method)
	}
	if form.IP != "" {
		arguments = append(arguments, "--ip="+form.IP)
	}

	output, err := svc.Commander.Run(r, arguments...)
	if err != nil && output == "" {
		r.Report(err)
		inertia.Flash(r, "error", err.Error())

		return web.Back()
	}

	inertia.Flash(r, "policyCheck", output)

	return web.Back()
}

// Package accesscontrol edits the rules that decide what Authelia asks of a
// visitor to each site it protects.
package accesscontrol

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/services"
)

var policies = []string{"deny", "bypass", "one_factor", "two_factor"}

// Rules is the form that holds every rule, in the order Authelia tries them.
type Rules struct {
	Version       string    `json:"version"`
	DefaultPolicy string    `json:"default_policy"`
	Items         []RuleSet `json:"rules"`
}

func (f *Rules) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.DefaultPolicy, rule.Required, rule.In(policies...)),
		rule.Field(&f.Items, rule.Max(500)),
	)
}

type RuleSet struct {
	Original  int      `json:"original"`
	Domains   []string `json:"domains"`
	Policy    string   `json:"policy"`
	Subjects  []string `json:"subjects"`
	Networks  []string `json:"networks"`
	Resources []string `json:"resources"`
	Methods   []string `json:"methods"`
}

func (f *RuleSet) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Policy, rule.Required, rule.In(policies...)),
		rule.Field(&f.Domains, rule.Max(50), rule.Each(rule.Required, rule.Max(253), rule.Regex(`^[A-Za-z0-9.*{}_-]+$`), rule.Distinct)),
		rule.Field(&f.Subjects, rule.Max(50), rule.Each(
			rule.Required,
			rule.Message(rule.Regex(`^(user|group|oauth2:client):.+$`), "A subject looks like user:jane or group:family."),
			rule.Distinct,
		)),
		rule.Field(&f.Networks, rule.Max(50), rule.Each(rule.Required, rule.Max(100), rule.Distinct)),
		rule.Field(&f.Resources, rule.Max(50), rule.Each(rule.Required, rule.Max(500), rule.Func(pattern))),
		rule.Field(&f.Methods, rule.Each(rule.In("GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "TRACE", "CONNECT", "OPTIONS"), rule.Distinct)),
	)
}

func pattern(_ context.Context, field validation.Field) error {
	if _, err := regexp.Compile(field.String()); err != nil {
		return field.Fail("Each resource must be a regular expression, like ^/api/.*$.")
	}

	return nil
}

func Edit(r *web.Request) *web.Response {
	svc := services.From(r)

	access, err := svc.Authelia.AccessControl()
	if errors.Is(err, authelia.ErrConfigUnreadable) {
		return inertia.Render("AccessControl", inertia.Props{"editable": false})
	}
	if err != nil {
		return web.Fail(err)
	}

	groups, err := svc.Authelia.Groups()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("AccessControl", inertia.Props{
		"editable": true,
		"access":   access,
		"groups":   groups,
		"canCheck": svc.Commander != nil,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Rules]()
	if err != nil {
		return web.Fail(err)
	}

	store := services.From(r).Authelia

	current, err := store.AccessControl()
	if err != nil {
		return web.Fail(err)
	}

	access := authelia.AccessControl{Version: form.Version, DefaultPolicy: form.DefaultPolicy}
	for i, set := range form.Items {
		advanced := set.Original >= 0 && set.Original < len(current.Rules) && len(current.Rules[set.Original].Advanced) > 0
		if !advanced && len(set.Domains) == 0 {
			return web.Invalid(fmt.Sprintf("rules.%d.domains", i), "Add at least one domain this rule applies to.")
		}

		access.Rules = append(access.Rules, authelia.Rule{
			Original:  set.Original,
			Domains:   set.Domains,
			Policy:    set.Policy,
			Subjects:  set.Subjects,
			Networks:  set.Networks,
			Resources: set.Resources,
			Methods:   set.Methods,
		})
	}

	err = actions.SetAccessControl(r, access)

	var rejected *actions.RejectedError
	switch {
	case err == nil:
		inertia.Flash(r, "success", "Authelia restarted with the new rules.")
	case errors.Is(err, authelia.ErrManualRestart):
		inertia.Flash(r, "warning", "The rules are written. Restart Authelia yourself to apply them.")
	case errors.Is(err, authelia.ErrConfigChanged):
		inertia.Flash(r, "error", "configuration.yml changed while you were editing. Reload this page and make your changes again.")

		return web.Back()
	case errors.As(err, &rejected):
		inertia.Flash(r, "rejected", rejected.Problems)

		return web.Back()
	default:
		r.Report(err)
		inertia.Flash(r, "error", "Authelia didn't accept these rules: "+err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Changed the access control", "rules"); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("access-control")
}

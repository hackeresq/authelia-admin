package clients

import (
	"context"
	"net/url"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/models"
	"app/services"
)

type NewClient struct {
	ClientID string `json:"client_id"`
	ClientSettings
}

func (f *NewClient) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, append(f.ClientSettings.fields(r),
		rule.Field(&f.ClientID,
			rule.Required,
			rule.Max(100),
			rule.Regex(`^[A-Za-z0-9._~-]+$`),
			rule.NotIn(authelia.SignInClientID),
			model.Unique[models.Client](),
		),
	)...), nil
}

type ClientSettings struct {
	Name            string   `json:"name"`
	Public          bool     `json:"public"`
	Policy          string   `json:"policy"`
	RequirePKCE     bool     `json:"require_pkce"`
	TokenAuthMethod string   `json:"token_auth_method"`
	RedirectURIs    []string `json:"redirect_uris"`
	Scopes          []string `json:"scopes"`
	ConsentMode     string   `json:"consent_mode"`
	ConsentDuration string   `json:"consent_duration"`
	AllowedGroups   []string `json:"allowed_groups"`
	Lifespan        string   `json:"lifespan"`
	AccessToken     string   `json:"access_token_lifespan"`
	RefreshToken    string   `json:"refresh_token_lifespan"`
	IDToken         string   `json:"id_token_lifespan"`
}

func (f *ClientSettings) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, f.fields(r)...), nil
}

// duration matches what Authelia reads as a length of time, like 1h or 90 minutes.
var duration = rule.Message(
	rule.Regex(`^\d+ ?(seconds?|minutes?|hours?|days?|weeks?|months?|years?|[smhdwMy])$`),
	"The :attribute must be a duration like 1h, 90 minutes, or 2 weeks.",
)

func (f *ClientSettings) fields(r *web.Request) []validation.FieldRules {
	inspection := services.From(r).Authelia.Inspect()
	policies := append([]string{models.PolicyOneFactor, models.PolicyTwoFactor}, inspection.Policies...)

	return []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Policy, rule.Required, rule.In(policies...)),
		rule.Field(&f.ConsentMode, rule.In(models.ConsentModes...)),
		rule.Field(&f.ConsentDuration, duration),
		rule.Field(&f.AllowedGroups, rule.Max(50), rule.Each(rule.Required, rule.Max(64), rule.Distinct)),
		rule.Field(&f.Lifespan, rule.In(inspection.Lifespans...)),
		rule.Field(&f.AccessToken, duration),
		rule.Field(&f.RefreshToken, duration),
		rule.Field(&f.IDToken, duration),
		rule.Field(&f.TokenAuthMethod, rule.In(models.TokenAuthBasic, models.TokenAuthPost)),
		rule.Field(&f.RedirectURIs,
			rule.Required,
			rule.Max(20),
			rule.Each(rule.Required, rule.Max(2000), rule.Func(absoluteURI), rule.Distinct),
		),
		rule.Field(&f.Scopes,
			rule.Required,
			rule.Contains("openid"),
			rule.Each(rule.In(models.ClientScopes...), rule.Distinct),
		),
	}
}

func absoluteURI(_ context.Context, field validation.Field) error {
	uri, err := url.Parse(field.String())
	if err != nil || uri.Scheme == "" || (uri.Host == "" && uri.Opaque == "" && uri.Path == "") || uri.Fragment != "" {
		return field.Fail("Each redirect URI must be an absolute URI without a fragment, like https://app.example.com/callback.")
	}

	return nil
}

// conflict returns the field and message of a combination of settings that
// Authelia can't express, or "" when the settings fit together.
func (f ClientSettings) conflict() (field, message string) {
	custom := f.Policy != models.PolicyOneFactor && f.Policy != models.PolicyTwoFactor

	switch {
	case custom && len(f.AllowedGroups) > 0:
		return "allowed_groups", "A custom policy already decides who may sign in. Choose one or two factors to limit the client to groups."
	case f.Lifespan != "" && !f.tokenLifespans().IsZero():
		return "lifespan", "Choose a named lifespan or set lifespans for this client, not both."
	}

	return "", ""
}

func (f ClientSettings) tokenLifespans() authelia.TokenLifespans {
	return authelia.TokenLifespans{AccessToken: f.AccessToken, RefreshToken: f.RefreshToken, IDToken: f.IDToken}
}

func (f ClientSettings) allowedGroups() []string {
	if f.AllowedGroups == nil {
		return []string{}
	}

	return f.AllowedGroups
}

func (f ClientSettings) values() db.Values {
	return db.Values{
		"consent_mode":      f.ConsentMode,
		"consent_duration":  f.ConsentDuration,
		"allowed_groups":    db.NewJSON(f.allowedGroups()),
		"lifespan":          f.Lifespan,
		"token_lifespans":   db.NewJSON(f.tokenLifespans()),
		"name":              f.Name,
		"public":            f.Public,
		"policy":            f.Policy,
		"require_pkce":      f.RequirePKCE || f.Public,
		"token_auth_method": f.TokenAuthMethod,
		"redirect_uris":     db.NewJSON(f.RedirectURIs),
		"scopes":            db.NewJSON(f.Scopes),
	}
}

func Index(r *web.Request) *web.Response {
	clients, err := model.Query[models.Client]().OrderBy("client_id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	notices, err := actions.Checkup(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Clients/Index", inertia.Props{
		"clients": clients,
		"notices": notices,
	})
}

func Create(r *web.Request) *web.Response {
	options, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Clients/Create", options)
}

// formOptions returns the choices a client's form offers.
func formOptions(r *web.Request) (inertia.Props, error) {
	store := services.From(r).Authelia
	inspection := store.Inspect()

	groups, err := store.Groups()
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"iconLookup": services.From(r).IconLookup,
		"scopes":     models.ClientScopes,
		"policies":   append([]string{}, inspection.Policies...),
		"lifespans":  append([]string{}, inspection.Lifespans...),
		"groups":     groups,
	}, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewClient]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.conflict(); field != "" {
		return web.Invalid(field, message)
	}

	client := models.Client{
		ClientID:        form.ClientID,
		Name:            form.Name,
		Public:          form.Public,
		Policy:          form.Policy,
		RequirePKCE:     form.RequirePKCE || form.Public,
		TokenAuthMethod: form.TokenAuthMethod,
		RedirectURIs:    db.NewJSON(form.RedirectURIs),
		Scopes:          db.NewJSON(form.Scopes),
		ConsentMode:     form.ConsentMode,
		ConsentDuration: form.ConsentDuration,
		AllowedGroups:   db.NewJSON(form.allowedGroups()),
		Lifespan:        form.Lifespan,
		TokenLifespans:  db.NewJSON(form.tokenLifespans()),
	}

	if !client.Public {
		secret := authelia.RandomSecret(48)
		if client.SecretHash, err = authelia.HashClientSecret(secret); err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "clientSecret", secret)
	}

	if err := model.Create(r, &client); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("client_id", "This client ID is already taken.")
		}

		return web.Fail(err)
	}

	if err := actions.Record(r, "Created client", client.ClientID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Client "+client.ClientID+" created. Deploy your changes to make it live.")

	return web.RedirectRoute("clients.edit", &client)
}

func Edit(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}

	options, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	options["client"] = client

	return inertia.Render("Clients/Edit", options)
}

func Update(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ClientSettings]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.conflict(); field != "" {
		return web.Invalid(field, message)
	}

	values := form.values()
	if !form.Public && client.SecretHash == "" {
		secret := authelia.RandomSecret(48)
		hash, err := authelia.HashClientSecret(secret)
		if err != nil {
			return web.Fail(err)
		}

		values["secret_hash"] = hash
		inertia.Flash(r, "clientSecret", secret)
	}
	if form.Public {
		values["secret_hash"] = ""
	}

	if err := model.Update(r, &client, values); err != nil {
		return web.Fail(err)
	}

	if err := actions.Record(r, "Updated client", client.ClientID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Client "+client.ClientID+" updated. Deploy your changes to make them live.")

	return web.RedirectRoute("clients.edit", &client)
}

func Destroy(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &client); err != nil {
		return web.Fail(err)
	}

	if err := actions.Record(r, "Deleted client", client.ClientID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Client "+client.ClientID+" deleted. Deploy your changes to remove it from Authelia.")

	return web.RedirectRoute("clients.index")
}

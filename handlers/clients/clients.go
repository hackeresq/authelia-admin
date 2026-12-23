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
)

type NewClient struct {
	ClientID string `json:"client_id"`
	ClientSettings
}

func (f *NewClient) Rules() validation.Rules {
	return validation.For(f, append(f.ClientSettings.fields(),
		rule.Field(&f.ClientID,
			rule.Required,
			rule.Max(100),
			rule.Regex(`^[A-Za-z0-9._~-]+$`),
			model.Unique[models.Client](),
		),
	)...)
}

type ClientSettings struct {
	Name            string   `json:"name"`
	Public          bool     `json:"public"`
	Policy          string   `json:"policy"`
	RequirePKCE     bool     `json:"require_pkce"`
	TokenAuthMethod string   `json:"token_auth_method"`
	RedirectURIs    []string `json:"redirect_uris"`
	Scopes          []string `json:"scopes"`
}

func (f *ClientSettings) Rules() validation.Rules {
	return validation.For(f, f.fields()...)
}

func (f *ClientSettings) fields() []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Policy, rule.Required, rule.In(models.PolicyOneFactor, models.PolicyTwoFactor)),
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

func (f ClientSettings) values() db.Values {
	return db.Values{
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
	return inertia.Render("Clients/Create", inertia.Props{"scopes": models.ClientScopes})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewClient]()
	if err != nil {
		return web.Fail(err)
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

	return inertia.Render("Clients/Edit", inertia.Props{
		"client": client,
		"scopes": models.ClientScopes,
	})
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

// Package clientsecrets replaces a confidential client's secret.
package clientsecrets

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}

	if client.Public {
		return web.Invalid("public", "A public client has no secret.")
	}

	secret := authelia.RandomSecret(48)
	hash, err := authelia.HashClientSecret(secret)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &client, db.Values{"secret_hash": hash}); err != nil {
		return web.Fail(err)
	}

	if err := actions.Record(r, "Regenerated secret of client", client.ClientID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "clientSecret", secret)
	inertia.Flash(r, "success", "New secret generated. Deploy your changes to make it live.")

	return web.RedirectRoute("clients.edit", &client)
}

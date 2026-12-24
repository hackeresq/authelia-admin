// Package clientlogos gives a client a logo, uploaded or taken from the
// selfh.st icon collection. Authelia doesn't use it: it only makes clients
// easier to tell apart here.
package clientlogos

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewLogo struct {
	// Logo is an uploaded image, and Icon the reference of an icon in the
	// collection. A request sends one of them.
	Logo *web.Upload `json:"logo"`
	Icon string      `json:"icon"`
}

func (f *NewLogo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Logo, rule.Image, rule.Max(actions.MaxLogoBytes>>10)),
		rule.Field(&f.Icon, rule.Max(100), rule.Regex(`^[a-z0-9-]+$`)),
	)
}

func Show(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(client.Logo) == 0 {
		return web.Abort(http.StatusNotFound)
	}

	// The address changes with the logo, so browsers may keep it.
	return web.Text(string(client.Logo)).
		WithHeader("Content-Type", client.LogoType).
		WithHeader("Cache-Control", "private, max-age=31536000, immutable").
		WithHeader("Content-Security-Policy", "default-src 'none'; sandbox")
}

func Store(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewLogo]()
	if err != nil {
		return web.Fail(err)
	}

	var image []byte
	var contentType string

	switch {
	case form.Logo != nil:
		file, err := form.Logo.Open()
		if err != nil {
			return web.Fail(err)
		}
		defer file.Close()

		if image, err = io.ReadAll(file); err != nil {
			return web.Fail(err)
		}
		contentType = form.Logo.ContentType()
	case form.Icon != "":
		image, err = actions.FetchIcon(r, form.Icon)
		switch {
		case errors.Is(err, actions.ErrIconNotFound):
			return web.Invalid("icon", "The selfh.st collection has no icon by this name.")
		case errors.Is(err, actions.ErrIconLookupOff):
			return web.Invalid("icon", "Looking up icons is turned off. Upload an image instead.")
		case err != nil:
			r.Report(err)

			return web.Invalid("icon", "The icon couldn't be downloaded. Check that this machine can reach GitHub, or upload an image instead.")
		}
		contentType = "image/png"
	default:
		return web.Invalid("logo", "Choose an image to upload, or pick an icon.")
	}

	if err := model.Update(r, &client, db.Values{"logo": image, "logo_type": contentType}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Logo saved.")

	return web.RedirectRoute("clients.edit", &client)
}

func Destroy(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.Client](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &client, db.Values{"logo": nil, "logo_type": ""}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Logo removed.")

	return web.RedirectRoute("clients.edit", &client)
}

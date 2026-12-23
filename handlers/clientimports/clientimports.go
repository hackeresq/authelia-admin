// Package clientimports starts managing the clients that Authelia's own
// configuration defines.
package clientimports

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	imported, err := actions.ImportClients(r)
	if err != nil {
		return web.Fail(err)
	}

	if imported > 0 {
		if err := actions.Record(r, "Imported clients from", "configuration.yml"); err != nil {
			return web.Fail(err)
		}
	}

	noun := "clients"
	if imported == 1 {
		noun = "client"
	}
	inertia.Flash(r, "success", fmt.Sprintf("Imported %d %s. Deploy your changes so Authelia takes them from oidc.yml.", imported, noun))

	return web.RedirectRoute("clients.index")
}

// Package deployments applies pending client changes to Authelia.
package deployments

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
)

func Store(r *web.Request) *web.Response {
	err := actions.Deploy(r)

	var unimported *actions.UnimportedClientsError
	switch {
	case errors.As(err, &unimported):
		inertia.Flash(r, "error", "Nothing was deployed. configuration.yml defines clients that aren't managed here ("+
			strings.Join(unimported.ClientIDs, ", ")+"), and deploying would stop them working. Import them on the Clients page first, or delete them from configuration.yml if you no longer want them.")

		return web.Back()
	case err == nil:
		inertia.Flash(r, "success", "Authelia restarted with your changes.")
	case errors.Is(err, authelia.ErrManualRestart):
		inertia.Flash(r, "warning", "The configuration is written. Restart Authelia yourself to apply it.")
	default:
		r.Report(err)
		inertia.Flash(r, "error", "The deploy failed: "+err.Error())

		return web.Back()
	}

	if err := actions.Record(r, "Deployed clients", "Authelia"); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

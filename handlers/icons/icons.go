// Package icons searches the selfh.st icon collection for a client's logo.
package icons

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

type Search struct {
	Query string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	icons, err := actions.SearchIcons(r, search.Query, 8)
	if errors.Is(err, actions.ErrIconLookupOff) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		r.Report(err)

		return web.JSON(map[string]any{"icons": []actions.Icon{}, "unreachable": true})
	}

	return web.JSON(map[string]any{"icons": icons})
}

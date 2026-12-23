package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/clientimports"
	"app/handlers/clients"
	"app/handlers/clientsecrets"
	"app/handlers/dashboard"
	"app/handlers/deployments"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(setup.Pending{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Create).Name("setup")
		route.Post("/setup", setup.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("setup"))
	})

	route.Middleware(setup.Required{}).Group(func(route *routing.Router) {
		route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
			route.Get("/login", sessions.Create).Name("login")
			route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))
		})

		route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
			route.Get("/", dashboard.Show).Name("dashboard")
			route.Post("/logout", sessions.Destroy).Name("logout")

			route.Resource("users", routing.Resource{
				Index:   users.Index,
				Create:  users.Create,
				Store:   users.Store,
				Edit:    users.Edit,
				Update:  users.Update,
				Destroy: users.Destroy,
			})

			route.Resource("clients", routing.Resource{
				Index:   clients.Index,
				Create:  clients.Create,
				Store:   clients.Store,
				Edit:    clients.Edit,
				Update:  clients.Update,
				Destroy: clients.Destroy,
			})
			route.Post("/clients/{client}/secret", clientsecrets.Store).Name("clients.secret.store")
			route.Post("/client-imports", clientimports.Store).Name("client-imports.store")

			route.Post("/deployments", deployments.Store).Name("deployments.store")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

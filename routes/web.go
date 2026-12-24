package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accesscontrol"
	"app/handlers/activity"
	"app/handlers/bans"
	"app/handlers/clientimports"
	"app/handlers/clientlogos"
	"app/handlers/clients"
	"app/handlers/clientsecrets"
	"app/handlers/dashboard"
	"app/handlers/deployments"
	"app/handlers/emailsettings"
	"app/handlers/emailtests"
	"app/handlers/icons"
	"app/handlers/notifications"
	"app/handlers/policychecks"
	"app/handlers/secondfactors"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/signinsettings"
	"app/handlers/ssologins"
	"app/handlers/users"
)

// restartTimeout is how long a route that restarts Authelia may take. It
// waits for Authelia to become healthy, and after a failure restores the
// previous configuration and waits once more.
const restartTimeout = 5 * time.Minute

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(setup.Pending{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Create).Name("setup")
		route.Post("/setup", setup.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("setup")).
			Timeout(restartTimeout)
	})

	route.Middleware(setup.Required{}).Group(func(route *routing.Router) {
		route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
			route.Get("/login", sessions.Create).Name("login")
			route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))

			route.Get("/auth/authelia", ssologins.Create).Name("login.authelia")
			route.Get("/auth/authelia/callback", ssologins.Store)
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
			route.Get("/clients/{client}/logo", clientlogos.Show).Name("clients.logo")
			route.Post("/clients/{client}/logo", clientlogos.Store).Name("clients.logo.store")
			route.Delete("/clients/{client}/logo", clientlogos.Destroy).Name("clients.logo.destroy")
			route.Get("/icons", icons.Index).Name("icons.index")

			route.Delete("/users/{user}/second-factors/{factor}", secondfactors.Destroy).Name("users.second-factors.destroy")

			route.Get("/notifications", notifications.Show).Name("notifications")
			route.Get("/activity", activity.Index).Name("activity")
			route.Post("/bans", bans.Store).Name("bans.store")
			route.Delete("/bans/{kind}/{ban}", bans.Destroy).Where("kind", routing.In("user", "ip")).Name("bans.destroy")

			route.Get("/access-control", accesscontrol.Edit).Name("access-control")
			route.Put("/access-control", accesscontrol.Update).Timeout(restartTimeout).Name("access-control.update")
			route.Post("/access-control/checks", policychecks.Store).Name("access-control.checks.store")

			route.Get("/settings/sign-in", signinsettings.Edit).Name("settings.sign-in")
			route.Put("/settings/sign-in", signinsettings.Update).Timeout(restartTimeout).Name("settings.sign-in.update")
			route.Get("/settings/email", emailsettings.Edit).Name("settings.email")
			route.Put("/settings/email", emailsettings.Update).Timeout(restartTimeout).Name("settings.email.update")
			route.Post("/settings/email/test", emailtests.Store).
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("email-test")).
				Name("settings.email.test")

			route.Post("/deployments", deployments.Store).Timeout(restartTimeout).Name("deployments.store")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

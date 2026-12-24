package bootstrap

import (
	"context"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/database/migrations"
	"app/exposure"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// A reverse proxy on the same machine or network is trusted without
			// configuration. Its forwarded headers say whether a visitor came
			// from the internet, which the exposure guard needs to know.
			m.Proxies = exposure.PrivateNetworks()
			if proxies := os.Getenv("TRUSTED_PROXIES"); proxies != "" {
				m.Proxies = strings.Split(proxies, ",")
			}

			m.Global.Prepend(exposure.Guard{
				Networks:    exposure.ParseNetworks(os.Getenv("ALLOWED_NETWORKS")),
				AllowPublic: strings.EqualFold(os.Getenv("ALLOW_PUBLIC_ACCESS"), "true"),
			})

			m.Web.Append(auth.Session[models.Admin]{Username: "username"})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,
		Users: []laravel.UserProvider{laravel.Users[models.Admin](models.Admins{})},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":       config.From(r).App.Name,
		"appVersion": version(),
		"auth.user":  models.CurrentAdmin(r),
	}

	if models.CurrentAdmin(r) != nil {
		props["pendingChanges"] = inertia.Lazy(func(ctx context.Context) (bool, error) {
			return actions.HasPendingChanges(ctx)
		})
	}

	return props, nil
}

// version returns the release this build was made as, which the image sets,
// or "dev" for a build that isn't a release.
func version() string {
	if version := os.Getenv("APP_VERSION"); version != "" {
		return version
	}

	return "dev"
}

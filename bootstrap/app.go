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
			if proxies := os.Getenv("TRUSTED_PROXIES"); proxies != "" {
				m.Proxies = strings.Split(proxies, ",")
			}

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
		"name":      config.From(r).App.Name,
		"auth.user": models.CurrentAdmin(r),
	}

	if models.CurrentAdmin(r) != nil {
		props["pendingChanges"] = inertia.Lazy(func(ctx context.Context) (bool, error) {
			return actions.HasPendingChanges(ctx)
		})
	}

	return props, nil
}

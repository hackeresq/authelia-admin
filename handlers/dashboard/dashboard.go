package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	svc := services.From(r)

	users, err := svc.Authelia.Users()
	if err != nil {
		return web.Fail(err)
	}

	clients, err := model.Query[models.Client]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activity, err := model.Query[models.AuditEntry]().Latest().OrderByDesc("id").Limit(15).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	notices, err := actions.Checkup(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"notices":     notices,
		"userCount":   len(users),
		"clientCount": clients,
		"healthy":     svc.Health.Healthy(r),
		"version":     actions.CheckVersion(r),
		"activity":    activity,
	})
}

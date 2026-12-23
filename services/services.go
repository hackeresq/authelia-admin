package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/authelia"
)

type Services struct {
	Authelia   *authelia.Store
	Health     authelia.Healther
	Restarter  authelia.Restarter
	SetupToken *SetupToken
}

func New(env *config.Env, app *laravel.App) Services {
	health := authelia.HealthEndpoint{URL: env.String("AUTHELIA_URL", "http://authelia:9091")}

	var restarter authelia.Restarter = authelia.ManualRestart{}
	if host := env.String("DOCKER_HOST"); host != "" {
		restarter = authelia.Docker{
			Host:      host,
			Container: env.String("AUTHELIA_CONTAINER", "authelia"),
			Health:    health,
			Timeout:   time.Duration(env.Int("AUTHELIA_RESTART_TIMEOUT", 60)) * time.Second,
		}
	}

	return Services{
		Authelia: authelia.NewStore(
			env.String("AUTHELIA_CONFIG_DIR", "/authelia"),
			env.String("AUTHELIA_INTERNAL_CONFIG_DIR", "/config"),
			env.String("ADMIN_GROUP", "admins"),
		),
		Health:     health,
		Restarter:  restarter,
		SetupToken: &SetupToken{value: env.String("SETUP_TOKEN")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

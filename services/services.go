package services

import (
	"context"
	"log/slog"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/authelia"
)

type Services struct {
	Authelia *authelia.Store
	// InternalURL is where this application reaches Authelia.
	InternalURL string
	Health      authelia.Healther
	Restarter   authelia.Restarter
	// Container inspects Authelia's container, or is nil without Docker.
	Container authelia.ConfigLister
	// Commander runs Authelia's command line, or is nil without Docker.
	Commander  authelia.Commander
	SetupToken *SetupToken
	// UpdateCheck asks GitHub for Authelia's latest release.
	UpdateCheck bool
	// IconLookup lets clients take their logo from the selfh.st collection.
	IconLookup bool
}

func New(env *config.Env, app *laravel.App) Services {
	internalURL := strings.TrimRight(env.String("AUTHELIA_URL", "http://authelia:9091"), "/")
	health := authelia.HealthEndpoint{URL: internalURL}

	var (
		restarter authelia.Restarter = authelia.ManualRestart{}
		container authelia.ConfigLister
		commander authelia.Commander
	)
	if host := env.String("DOCKER_HOST"); host != "" {
		docker := authelia.Docker{
			Host:      host,
			Container: env.String("AUTHELIA_CONTAINER", "authelia"),
			Health:    health,
			Timeout:   time.Duration(env.Int("AUTHELIA_RESTART_TIMEOUT", 60)) * time.Second,
		}
		restarter, container, commander = docker, docker, docker
	}

	store := authelia.NewStore(
		env.String("AUTHELIA_CONFIG_DIR", "/authelia"),
		env.String("AUTHELIA_INTERNAL_CONFIG_DIR", "/config"),
		env.String("ADMIN_GROUP", "admins"),
	)
	store.UsersFile = env.String("AUTHELIA_USERS_FILE")
	store.ExternalProvider = env.Bool("OIDC_EXTERNAL_PROVIDER")
	store.PortalURL = env.String("AUTHELIA_PORTAL_URL")

	// Authelia refuses to start while a configuration file it's told to load
	// is missing, so an existing installation gets its oidc.yml before anyone
	// adds the file to Authelia's list...
	if store.ConfigExists() {
		if err := store.EnsureOIDC(); err != nil {
			slog.Warn("Couldn't write an empty oidc.yml.", "error", err)
		}
	}

	return Services{
		Authelia:    store,
		InternalURL: internalURL,
		Health:      health,
		Restarter:   restarter,
		Container:   container,
		Commander:   commander,
		UpdateCheck: env.Bool("UPDATE_CHECK", true),
		IconLookup:  env.Bool("ICON_LOOKUP", true),
		SetupToken:  &SetupToken{value: env.String("SETUP_TOKEN")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

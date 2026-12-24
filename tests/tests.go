package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/authelia"
	"app/bootstrap"
	"app/services"
)

// LANAddress is where test requests come from, since requests from public
// addresses are refused.
const LANAddress = "192.168.1.20"

const (
	AdminUsername = "admin"
	AdminPassword = "correct horse battery staple"
	SetupToken    = "test-setup-token"
)

// New builds a client for an application whose Authelia directory is empty,
// as on a fresh installation.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                      "testing",
			"APP_DEBUG":                    "true",
			"CACHE_STORE":                  "memory",
			"DATABASE_URL":                 "sqlite:storage/database.sqlite",
			"INERTIA_SSR":                  "false",
			"OTEL_SDK_DISABLED":            "true",
			"QUEUE_CONNECTION":             "sync",
			"SESSION_DRIVER":               "memory",
			"AUTHELIA_CONFIG_DIR":          t.TempDir(),
			"AUTHELIA_INTERNAL_CONFIG_DIR": "/config",
			"ADMIN_GROUP":                  "admins",
			"AUTHELIA_USERS_FILE":          "",
			"AUTHELIA_PORTAL_URL":          "",
			"UPDATE_CHECK":                 "false",
			"ICON_LOOKUP":                  "true",
			"OIDC_EXTERNAL_PROVIDER":       "false",
			"DOCKER_HOST":                  "",
			"SETUP_TOKEN":                  SetupToken,
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...).WithIP(LANAddress)
}

// NewInstalled builds a client for an application whose setup is complete,
// and returns the administrator it created.
func NewInstalled(t testing.TB, with ...laraveltest.Option) (*laraveltest.Client, authelia.User) {
	client := New(t, with...)
	store := services.From(client.Context()).Authelia

	if err := store.WriteConfig(authelia.Bootstrap{Domain: "example.com", URL: "https://auth.example.com", Policy: "two_factor"}); err != nil {
		t.Fatal(err)
	}

	if err := store.EnsureOIDC(); err != nil {
		t.Fatal(err)
	}

	admin := CreateUser(t, client, AdminUsername, "admins")

	return client, admin
}

// CreateUser adds a user to the users file whose password is AdminPassword.
func CreateUser(t testing.TB, client *laraveltest.Client, username string, groups ...string) authelia.User {
	hash, err := authelia.HashPassword(AdminPassword)
	if err != nil {
		t.Fatal(err)
	}

	user := authelia.User{
		Username:    username,
		DisplayName: "Test " + username,
		Email:       username + "@example.com",
		Groups:      groups,
		Password:    hash,
	}
	if err := services.From(client.Context()).Authelia.CreateUser(user); err != nil {
		t.Fatal(err)
	}

	return user
}

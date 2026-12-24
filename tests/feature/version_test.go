package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/services"
	"app/tests"
)

// versionCommander answers authelia --version.
type versionCommander struct{ version string }

func (c versionCommander) Run(context.Context, ...string) (string, error) {
	return "authelia version " + c.version, nil
}

// checkingForUpdates builds an installation that runs the given Authelia
// version and looks up the latest release.
func checkingForUpdates(t *testing.T, running string) *laraveltest.Client {
	t.Helper()

	client, admin := tests.NewInstalled(t, laraveltest.Env(map[string]string{"UPDATE_CHECK": "true"}))
	services.From(client.Context()).Commander = versionCommander{version: running}

	return client.ActingAs(&models.Admin{Username: admin.Username, Password: admin.Password})
}

func TestTheDashboardSaysWhenAnUpdateIsAvailable(t *testing.T) {
	client := checkingForUpdates(t, "v4.39.9")
	github := httpclienttest.New(client).
		Respond("api.github.com/repos/authelia/authelia/releases/latest", httpclienttest.JSON(map[string]string{"tag_name": "v4.39.28"}))

	client.Get("/").
		AssertProp("version.running", "4.39.9").
		AssertProp("version.latest", "4.39.28").
		AssertProp("version.update_available", true).
		AssertProp("version.release_url", "https://github.com/authelia/authelia/releases/tag/v4.39.28")

	client.Get("/")
	github.AssertSentCount(1)
}

func TestTheDashboardSaysWhenAutheliaIsUpToDate(t *testing.T) {
	client := checkingForUpdates(t, "v4.40.0")
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]string{"tag_name": "v4.39.28"}))

	client.Get("/").AssertProp("version.running", "4.40.0").AssertProp("version.update_available", false)
}

func TestTheDashboardLoadsWhenGitHubCantBeReached(t *testing.T) {
	client := checkingForUpdates(t, "v4.39.28")
	github := httpclienttest.New(client).Respond("*", httpclienttest.Status(503))

	client.Get("/").AssertOK().AssertProp("version.latest", "").AssertProp("version.update_available", false)

	client.Get("/")
	github.AssertSentCount(1)
}

func TestTheUpdateCheckCanBeTurnedOff(t *testing.T) {
	client := actingAsAdmin(t)
	github := httpclienttest.New(client)

	client.Get("/").AssertOK().AssertProp("version.running", "").AssertProp("version.latest", "")
	github.AssertNothingSent()
}

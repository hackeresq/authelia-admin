package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/models"
	"app/services"
	"app/tests"
)

func credentials(username, password string) url.Values {
	return url.Values{"username": {username}, "password": {password}}
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client, _ := tests.NewInstalled(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/users").AssertRedirect("/login")
	client.Get("/clients").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Login")
}

func TestAdministratorsCanLogInAndOut(t *testing.T) {
	client, _ := tests.NewInstalled(t)

	client.Post("/login", credentials(tests.AdminUsername, tests.AdminPassword)).
		AssertRedirect("/").
		AssertAuthenticated()

	client.Get("/").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.username", tests.AdminUsername)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/").AssertRedirect("/login")
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client, _ := tests.NewInstalled(t)

	client.Post("/login", credentials(tests.AdminUsername, "not the password")).
		AssertInvalid("username").
		AssertGuest()
}

func TestUsersOutsideTheAdminGroupCannotLogIn(t *testing.T) {
	client, _ := tests.NewInstalled(t)
	tests.CreateUser(t, client, "guest", "family")

	client.Post("/login", credentials("guest", tests.AdminPassword)).
		AssertInvalid("username").
		AssertGuest()
}

func TestAnAdministratorWhoLeavesTheAdminGroupIsLoggedOut(t *testing.T) {
	client, _ := tests.NewInstalled(t)
	second := tests.CreateUser(t, client, "second", "admins")

	client.Post("/login", credentials("second", tests.AdminPassword)).AssertRedirect("/")
	client.Get("/").AssertOK()

	second.Groups = []string{}
	if err := services.From(client.Context()).Authelia.UpdateUser(second); err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertRedirect("/login")
}

func actingAsAdmin(t *testing.T) *laraveltest.Client {
	t.Helper()

	client, admin := tests.NewInstalled(t)

	return client.ActingAs(&models.Admin{Username: admin.Username, DisplayName: admin.DisplayName, Email: admin.Email, Password: admin.Password})
}

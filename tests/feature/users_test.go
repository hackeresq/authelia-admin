package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/authelia"
	"app/services"
	"app/tests"
)

func TestTheUsersPageListsTheUsersFile(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")

	client.Get("/users").
		AssertOK().
		AssertInertia("Users/Index").
		AssertPropCount("users", 2).
		AssertProp("users.1.username", "zoe").
		AssertProp("users.1.groups", []string{"family"}).
		AssertPropMissing("users.1.password")
}

func TestAdministratorsCanCreateAUser(t *testing.T) {
	client := actingAsAdmin(t)

	client.Post("/users", url.Values{
		"username":              {"Zoe"},
		"display_name":          {"Zoe"},
		"email":                 {"zoe@example.com"},
		"groups[]":              {"family", "media"},
		"password":              {"a long enough password"},
		"password_confirmation": {"a long enough password"},
	}).AssertRedirect("/users")

	user, err := services.From(client.Context()).Authelia.User("zoe")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "zoe@example.com" || !slices.Equal(user.Groups, []string{"family", "media"}) || user.Disabled {
		t.Errorf("stored user is %+v", user)
	}
	if !authelia.CheckPassword("a long enough password", user.Password) {
		t.Error("the stored hash doesn't match the chosen password")
	}

	client.AssertDatabaseHas("audit_entries", db.Values{"actor": tests.AdminUsername, "action": "Created user", "subject": "zoe"})
}

func TestCreatingAUserValidatesItsFields(t *testing.T) {
	client := actingAsAdmin(t)

	client.Post("/users", url.Values{
		"username":              {"not a username"},
		"display_name":          {""},
		"email":                 {"nope"},
		"password":              {"short"},
		"password_confirmation": {"different"},
	}).AssertInvalid("username", "display_name", "email", "password")

	client.Post("/users", url.Values{
		"username":              {tests.AdminUsername},
		"display_name":          {"Another admin"},
		"email":                 {"admin2@example.com"},
		"password":              {"a long enough password"},
		"password_confirmation": {"a long enough password"},
	}).AssertInvalidMessage("username", "already taken")
}

func TestAdministratorsCanUpdateAUser(t *testing.T) {
	client := actingAsAdmin(t)
	before := tests.CreateUser(t, client, "zoe", "family")

	client.Put("/users/zoe", url.Values{
		"display_name": {"Zoe Renamed"},
		"email":        {"renamed@example.com"},
		"groups[]":     {"media"},
		"disabled":     {"1"},
		"password":     {""},
	}).AssertRedirect("/users")

	user, err := services.From(client.Context()).Authelia.User("zoe")
	if err != nil {
		t.Fatal(err)
	}
	if user.DisplayName != "Zoe Renamed" || user.Email != "renamed@example.com" || !slices.Equal(user.Groups, []string{"media"}) || !user.Disabled {
		t.Errorf("stored user is %+v", user)
	}
	if user.Password != before.Password {
		t.Error("an empty password field replaced the stored password")
	}
}

func TestAdministratorsCanSetAUsersPassword(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")

	client.Put("/users/zoe", url.Values{
		"display_name":          {"Zoe"},
		"email":                 {"zoe@example.com"},
		"groups[]":              {"family"},
		"password":              {"a brand new password"},
		"password_confirmation": {"a brand new password"},
	}).AssertRedirect("/users")

	user, err := services.From(client.Context()).Authelia.User("zoe")
	if err != nil {
		t.Fatal(err)
	}
	if !authelia.CheckPassword("a brand new password", user.Password) {
		t.Error("the stored hash doesn't match the new password")
	}
}

func TestAdministratorsCannotLockThemselvesOut(t *testing.T) {
	client := actingAsAdmin(t)
	self := url.Values{"display_name": {"Admin"}, "email": {"admin@example.com"}}

	disabled := url.Values{"disabled": {"1"}, "groups[]": {"admins"}}
	client.Put("/users/"+tests.AdminUsername, merge(self, disabled)).AssertInvalid("disabled")

	demoted := url.Values{"groups[]": {"family"}}
	client.Put("/users/"+tests.AdminUsername, merge(self, demoted)).AssertInvalid("groups")

	client.Delete("/users/" + tests.AdminUsername).AssertRedirect("/users")

	store := services.From(client.Context()).Authelia
	user, err := store.User(tests.AdminUsername)
	if err != nil {
		t.Fatal(err)
	}
	if !store.IsAdmin(user) {
		t.Errorf("the administrator lost access: %+v", user)
	}
}

func TestAdministratorsCanDeleteAUser(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")

	client.Delete("/users/zoe").AssertRedirect("/users")

	if _, err := services.From(client.Context()).Authelia.User("zoe"); err == nil {
		t.Error("zoe is still in the users file")
	}

	client.Delete("/users/zoe").AssertNotFound()
	client.Get("/users/zoe/edit").AssertNotFound()
}

func merge(forms ...url.Values) url.Values {
	merged := url.Values{}
	for _, form := range forms {
		for key, values := range form {
			merged[key] = values
		}
	}

	return merged
}

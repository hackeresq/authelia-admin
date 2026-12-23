package feature_test

import (
	"testing"

	"app/tests"
)

func TestRequestsFromTheInternetAreRefused(t *testing.T) {
	client, _ := tests.NewInstalled(t)

	client.WithIP("8.8.8.8").Get("/login").AssertForbidden().AssertSee("isn't available from the internet")
	client.WithIP("8.8.8.8").Post("/login", credentials(tests.AdminUsername, tests.AdminPassword)).AssertForbidden()
	client.WithHeader("X-Forwarded-For", "8.8.8.8").Get("/login").AssertForbidden()

	client.Get("/login").AssertOK()
	client.WithIP("8.8.8.8").Get("/up").AssertOK()
}

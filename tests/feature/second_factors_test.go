package feature_test

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	_ "modernc.org/sqlite"

	"app/services"
	"app/tests"
)

type fakeCommander struct {
	runs [][]string
	err  error
}

func (f *fakeCommander) Run(_ context.Context, arguments ...string) (string, error) {
	f.runs = append(f.runs, arguments)

	return "", f.err
}

func (f *fakeCommander) ran(t *testing.T, want ...string) {
	t.Helper()

	if !slices.ContainsFunc(f.runs, func(run []string) bool { return slices.Equal(run, want) }) {
		t.Errorf("authelia %s didn't run; ran %v", strings.Join(want, " "), f.runs)
	}
}

// withCommander gives the application access to Authelia's command line.
func withCommander(client *laraveltest.Client) *fakeCommander {
	commander := &fakeCommander{}
	services.From(client.Context()).Commander = commander

	return commander
}

// autheliaDatabase creates the tables of Authelia's database that this
// application reads, and runs the given statements on them.
func autheliaDatabase(t *testing.T, client *laraveltest.Client, statements ...string) {
	t.Helper()

	store := services.From(client.Context()).Authelia
	config := "authentication_backend:\n  file:\n    path: /config/users_database.yml\n    watch: true\nstorage:\n  local:\n    path: /config/db.sqlite3\nnotifier:\n  filesystem:\n    filename: /config/notification.txt\n"
	if err := os.WriteFile(filepath.Join(store.Dir, "configuration.yml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	database, err := sql.Open("sqlite", filepath.Join(store.Dir, "db.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	schema := []string{
		`CREATE TABLE totp_configurations (id INTEGER PRIMARY KEY, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, last_used_at DATETIME, username VARCHAR(100))`,
		`CREATE TABLE webauthn_credentials (id INTEGER PRIMARY KEY, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, last_used_at DATETIME, username VARCHAR(100), description VARCHAR(64))`,
		`CREATE TABLE authentication_logs (id INTEGER PRIMARY KEY, time DATETIME DEFAULT CURRENT_TIMESTAMP, successful BOOLEAN, banned BOOLEAN DEFAULT FALSE, username VARCHAR(100), auth_type VARCHAR(8) DEFAULT '1FA', remote_ip VARCHAR(39))`,
		`CREATE TABLE banned_user (id INTEGER PRIMARY KEY, time TIMESTAMP DEFAULT CURRENT_TIMESTAMP, expires TIMESTAMP, expired TIMESTAMP, revoked BOOLEAN DEFAULT FALSE, username VARCHAR(100), source VARCHAR(10), reason VARCHAR(100))`,
		`CREATE TABLE banned_ip (id INTEGER PRIMARY KEY, time TIMESTAMP DEFAULT CURRENT_TIMESTAMP, expires TIMESTAMP, expired TIMESTAMP, revoked BOOLEAN DEFAULT FALSE, ip VARCHAR(39), source VARCHAR(10), reason VARCHAR(100))`,
	}
	for _, statement := range append(schema, statements...) {
		if _, err := database.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAUsersPageShowsTheirSecondFactors(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")
	autheliaDatabase(t, client,
		`INSERT INTO totp_configurations (username) VALUES ('zoe')`,
		`INSERT INTO webauthn_credentials (username, description) VALUES ('zoe', 'YubiKey'), ('someone-else', 'Phone')`,
	)

	client.Get("/users/zoe/edit").
		AssertInertia("Users/Edit").
		AssertProp("canResetSecondFactors", false).
		AssertProp("secondFactors.totp.last_used_at", nil).
		AssertPropCount("secondFactors.passkeys", 1).
		AssertProp("secondFactors.passkeys.0.description", "YubiKey")
}

func TestSecondFactorsAreHiddenWhenTheDatabaseIsOutOfReach(t *testing.T) {
	client := actingAsAdmin(t)

	client.Get("/users/" + tests.AdminUsername + "/edit").AssertOK().AssertPropMissing("secondFactors")
}

func TestAdministratorsCanRemoveAUsersSecondFactors(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")
	commander := withCommander(client)

	client.From("/users/zoe/edit").Delete("/users/zoe/second-factors/totp").AssertRedirect("/users/zoe/edit")
	commander.ran(t, "storage", "user", "totp", "delete", "zoe")

	client.Delete("/users/zoe/second-factors/passkeys")
	commander.ran(t, "storage", "user", "webauthn", "delete", "zoe", "--all")

	client.Delete("/users/zoe/second-factors/password").AssertNotFound()
	client.Delete("/users/nobody/second-factors/totp").AssertNotFound()
}

func TestRemovingSecondFactorsNeedsAccessToAutheliasContainer(t *testing.T) {
	client := actingAsAdmin(t)

	client.Delete("/users/" + tests.AdminUsername + "/second-factors/totp").AssertNotFound()
}

func TestAFailedCommandIsShownToTheAdministrator(t *testing.T) {
	client := actingAsAdmin(t)
	commander := withCommander(client)
	commander.err = errors.New("authelia storage user totp delete admin failed: no TOTP configuration")

	client.From("/users").Delete("/users/"+tests.AdminUsername+"/second-factors/totp").
		AssertRedirect("/users").
		AssertFlash("error", "authelia storage user totp delete admin failed: no TOTP configuration")
}

func TestTheActivityPageListsSignInsAndCurrentBans(t *testing.T) {
	client := actingAsAdmin(t)
	autheliaDatabase(t, client,
		`INSERT INTO authentication_logs (successful, username, remote_ip) VALUES (TRUE, 'zoe', '203.0.113.7'), (FALSE, 'mallory', '203.0.113.9')`,
		`INSERT INTO banned_user (username, source, expires) VALUES ('mallory', 'regulation', '2999-01-01 00:00:00'), ('old', 'cli', '2001-01-01 00:00:00')`,
		`INSERT INTO banned_user (username, source, revoked) VALUES ('forgiven', 'cli', TRUE)`,
		`INSERT INTO banned_ip (ip, source) VALUES ('203.0.113.9', 'cli')`,
	)

	client.Get("/activity").
		AssertInertia("Activity").
		AssertProp("available", true).
		AssertPropCount("signIns", 2).
		AssertProp("signIns.0.username", "mallory").
		AssertProp("signIns.0.successful", false).
		AssertPropCount("bans", 2)
}

func TestTheActivityPageSaysWhenTheDatabaseIsOutOfReach(t *testing.T) {
	client := actingAsAdmin(t)

	client.Get("/activity").AssertOK().AssertProp("available", false)
}

func TestAdministratorsCanBanAndUnban(t *testing.T) {
	client := actingAsAdmin(t)
	tests.CreateUser(t, client, "zoe", "family")
	commander := withCommander(client)

	client.Post("/bans", url.Values{"kind": {"user"}, "subject": {"zoe"}, "duration": {"1 week"}, "reason": {"Left the family"}})
	commander.ran(t, "storage", "bans", "user", "add", "zoe", "--duration", "1 week", "--reason", "Left the family")

	client.Post("/bans", url.Values{"kind": {"ip"}, "subject": {"203.0.113.9"}, "duration": {"permanent"}})
	commander.ran(t, "storage", "bans", "ip", "add", "203.0.113.9", "--permanent")

	client.Delete("/bans/user/7")
	commander.ran(t, "storage", "bans", "user", "revoke", "--id", "7")

	client.Post("/bans", url.Values{"kind": {"user"}, "subject": {"nobody"}, "duration": {"1 day"}}).AssertInvalid("subject")
	client.Post("/bans", url.Values{"kind": {"ip"}, "subject": {"--permanent"}, "duration": {"1 day"}}).AssertInvalid("subject")
	client.Post("/bans", url.Values{"kind": {"user"}, "subject": {"zoe"}, "duration": {"forever; rm"}}).AssertInvalid("duration")
	client.Delete("/bans/group/7").AssertNotFound()
}

func TestTheNotificationsPageShowsAutheliasLastEmail(t *testing.T) {
	client := actingAsAdmin(t)
	autheliaDatabase(t, client)
	store := services.From(client.Context()).Authelia

	client.Get("/notifications").AssertInertia("Notifications").AssertProp("available", true).AssertProp("contents", "")

	email := "Subject: Reset your password\nhttps://auth.example.com/reset-password/step2?token=abc\n"
	if err := os.WriteFile(filepath.Join(store.Dir, "notification.txt"), []byte(email), 0o600); err != nil {
		t.Fatal(err)
	}

	client.Get("/notifications").AssertProp("contents", email)
}

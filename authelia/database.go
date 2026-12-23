package authelia

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

// ErrNoDatabase reports that Authelia's database can't be read from here:
// Authelia stores its data in another database server, or its SQLite file is
// outside the shared directory.
var ErrNoDatabase = errors.New("authelia: Authelia's database isn't a SQLite file in the shared directory")

// TOTP is a user's registered one-time password generator.
type TOTP struct {
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// Passkey is a user's registered WebAuthn credential.
type Passkey struct {
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
}

// SecondFactors are the second factors a user has registered.
type SecondFactors struct {
	TOTP     *TOTP     `json:"totp"`
	Passkeys []Passkey `json:"passkeys"`
}

// SignIn is one attempt to authenticate with Authelia.
type SignIn struct {
	ID         int64     `json:"id"`
	Time       time.Time `json:"time"`
	Successful bool      `json:"successful"`
	Banned     bool      `json:"banned"`
	Username   string    `json:"username"`
	Type       string    `json:"type"`
	RemoteIP   string    `json:"remote_ip"`
}

// Ban keeps a user or an IP address from signing in.
type Ban struct {
	ID int64 `json:"id"`
	// Kind is "user" or "ip".
	Kind    string     `json:"kind"`
	Subject string     `json:"subject"`
	Time    time.Time  `json:"time"`
	Expires *time.Time `json:"expires"`
	Source  string     `json:"source"`
	Reason  string     `json:"reason"`
}

// SecondFactors reads the second factors username has registered.
func (s *Store) SecondFactors(ctx context.Context, username string) (SecondFactors, error) {
	factors := SecondFactors{Passkeys: []Passkey{}}

	database, err := s.database()
	if err != nil {
		return factors, err
	}
	defer database.Close()

	var created string
	var used sql.NullString
	err = database.QueryRowContext(ctx, `SELECT created_at, last_used_at FROM totp_configurations WHERE username = ?`, username).Scan(&created, &used)
	if err == nil {
		factors.TOTP = &TOTP{CreatedAt: moment(created), LastUsedAt: optionalMoment(used)}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return factors, fmt.Errorf("read TOTP configuration: %w", err)
	}

	rows, err := database.QueryContext(ctx, `SELECT description, created_at, last_used_at FROM webauthn_credentials WHERE username = ? ORDER BY created_at`, username)
	if err != nil {
		return factors, fmt.Errorf("read WebAuthn credentials: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var passkey Passkey
		if err := rows.Scan(&passkey.Description, &created, &used); err != nil {
			return factors, err
		}
		passkey.CreatedAt, passkey.LastUsedAt = moment(created), optionalMoment(used)
		factors.Passkeys = append(factors.Passkeys, passkey)
	}

	return factors, rows.Err()
}

// SignIns reads the most recent authentication attempts, newest first.
func (s *Store) SignIns(ctx context.Context, limit int) ([]SignIn, error) {
	database, err := s.database()
	if err != nil {
		return nil, err
	}
	defer database.Close()

	rows, err := database.QueryContext(ctx, `SELECT id, time, successful, banned, username, auth_type, COALESCE(remote_ip, '') FROM authentication_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("read authentication logs: %w", err)
	}
	defer rows.Close()

	signIns := []SignIn{}
	for rows.Next() {
		var signIn SignIn
		var at string
		if err := rows.Scan(&signIn.ID, &at, &signIn.Successful, &signIn.Banned, &signIn.Username, &signIn.Type, &signIn.RemoteIP); err != nil {
			return nil, err
		}
		signIn.Time = moment(at)
		signIns = append(signIns, signIn)
	}

	return signIns, rows.Err()
}

// Bans reads the bans in effect now.
func (s *Store) Bans(ctx context.Context, now time.Time) ([]Ban, error) {
	database, err := s.database()
	if err != nil {
		return nil, err
	}
	defer database.Close()

	bans := []Ban{}
	for kind, query := range map[string]string{
		"user": `SELECT id, username, time, expires, source, COALESCE(reason, '') FROM banned_user WHERE revoked = FALSE AND expired IS NULL ORDER BY id DESC`,
		"ip":   `SELECT id, ip, time, expires, source, COALESCE(reason, '') FROM banned_ip WHERE revoked = FALSE AND expired IS NULL ORDER BY id DESC`,
	} {
		rows, err := database.QueryContext(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("read bans: %w", err)
		}

		for rows.Next() {
			ban := Ban{Kind: kind}
			var at string
			var expires sql.NullString
			if err := rows.Scan(&ban.ID, &ban.Subject, &at, &expires, &ban.Source, &ban.Reason); err != nil {
				rows.Close()

				return nil, err
			}

			ban.Time, ban.Expires = moment(at), optionalMoment(expires)
			if ban.Expires == nil || ban.Expires.After(now) {
				bans = append(bans, ban)
			}
		}
		rows.Close()
	}

	return bans, nil
}

// database opens Authelia's SQLite database for reading only. Changes go
// through Authelia's own command line instead.
func (s *Store) database() (*sql.DB, error) {
	relative, inside := s.shared(s.Inspect().DatabasePath)
	if !inside {
		return nil, ErrNoDatabase
	}

	file := s.path(relative)
	if _, err := os.Stat(file); err != nil {
		return nil, ErrNoDatabase
	}

	query := url.Values{"mode": {"ro"}, "_pragma": {"busy_timeout(2000)"}}

	return sql.Open("sqlite", "file:"+file+"?"+query.Encode())
}

var momentLayouts = []string{
	"2006-01-02 15:04:05.999999999-07:00",
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05",
	time.RFC3339Nano,
}

// moment parses a timestamp as SQLite hands it back, which depends on
// whether Authelia or the database's own default wrote it.
func moment(value string) time.Time {
	for _, layout := range momentLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC()
		}
	}

	return time.Time{}
}

func optionalMoment(value sql.NullString) *time.Time {
	if !value.Valid || value.String == "" {
		return nil
	}

	parsed := moment(value.String)

	return &parsed
}

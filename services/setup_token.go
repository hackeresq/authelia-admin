package services

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"sync"

	"app/authelia"
)

// SetupToken guards the setup wizard, so only someone who can read this
// container's logs or environment may create the first administrator.
type SetupToken struct {
	mu    sync.Mutex
	value string
}

// Announce writes the token to the log, generating it on first use.
func (t *SetupToken) Announce(ctx context.Context) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.value == "" {
		t.value = authelia.RandomSecret(18)
	}

	slog.WarnContext(ctx, "Authelia Admin setup token: "+t.value)
}

func (t *SetupToken) Matches(candidate string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.value != "" && subtle.ConstantTimeCompare([]byte(t.value), []byte(candidate)) == 1
}

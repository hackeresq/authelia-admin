package actions

import (
	"context"
	"errors"
	"slices"
	"strings"

	"app/authelia"
	"app/services"
)

// RejectedError holds what Authelia said about a configuration it refused.
type RejectedError struct {
	Problems []string
}

func (e *RejectedError) Error() string {
	return "Authelia rejected the configuration: " + strings.Join(e.Problems, "; ")
}

// SetAccessControl replaces Authelia's access control rules and restarts it.
// Where Authelia's command line is in reach, it checks the rules first, so a
// mistake is reported without Authelia going down. Otherwise a restart that
// fails restores the previous rules.
func SetAccessControl(ctx context.Context, access authelia.AccessControl) error {
	store := services.From(ctx).Authelia

	if err := validateAccessControl(ctx, access); err != nil {
		return err
	}

	previous, err := store.SetAccessControl(access)
	if err != nil {
		return err
	}

	return restartOrRestore(ctx, func() error { return store.RestoreConfig(previous) })
}

func validateAccessControl(ctx context.Context, access authelia.AccessControl) error {
	svc := services.From(ctx)
	if svc.Commander == nil {
		return nil
	}

	draft, discard, err := svc.Authelia.DraftAccessControl(access)
	if err != nil {
		return err
	}
	defer discard()

	files := []string{draft, svc.Authelia.OIDCPath()}
	if svc.Container != nil {
		if loaded, err := svc.Container.ConfigFiles(ctx); err == nil && slices.Contains(loaded, svc.Authelia.ConfigPath()) {
			files = loaded
			files[slices.Index(files, svc.Authelia.ConfigPath())] = draft
		}
	}

	_, err = svc.Commander.Run(ctx, "validate-config", "--config", strings.Join(files, ","))

	var failed *authelia.CommandError
	if !errors.As(err, &failed) {
		// Authelia's container may be down, which is no reason to refuse:
		// the restart still catches a configuration Authelia won't accept.
		return nil
	}

	rejected := &RejectedError{}
	for _, line := range strings.Split(failed.Output, "\n") {
		if problem, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok && !slices.Contains(rejected.Problems, problem) {
			rejected.Problems = append(rejected.Problems, problem)
		}
	}
	if len(rejected.Problems) == 0 {
		rejected.Problems = []string{failed.Error()}
	}

	return rejected
}

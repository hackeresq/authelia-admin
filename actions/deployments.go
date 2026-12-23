package actions

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"go.laravel.com/model"

	"app/authelia"
	"app/models"
	"app/services"
)

// HasPendingChanges reports whether the clients differ from the ones Authelia
// last loaded.
func HasPendingChanges(ctx context.Context) (bool, error) {
	store := services.From(ctx).Authelia

	desired, err := desiredOIDC(ctx)
	if err != nil {
		return false, err
	}

	live, err := store.LiveOIDC()
	if err != nil {
		return false, err
	}

	return !bytes.Equal(desired, live), nil
}

// Deploy writes the clients to Authelia's configuration and restarts it. If
// Authelia doesn't come back healthy, Deploy restores the configuration that
// last worked and restarts it once more.
func Deploy(ctx context.Context) error {
	svc := services.From(ctx)

	desired, err := desiredOIDC(ctx)
	if err != nil {
		return err
	}

	previous, err := svc.Authelia.LiveOIDC()
	if err != nil {
		return err
	}

	if err := svc.Authelia.WriteOIDC(desired); err != nil {
		return err
	}

	return restartOrRestore(ctx, func() error { return svc.Authelia.WriteOIDC(previous) })
}

// restartOrRestore restarts Authelia with files that were just written. If
// Authelia doesn't come back healthy, it calls restore to put the previous
// files back and restarts Authelia once more.
func restartOrRestore(ctx context.Context, restore func() error) error {
	restarter := services.From(ctx).Restarter

	err := restarter.Restart(ctx)
	if err == nil || errors.Is(err, authelia.ErrManualRestart) {
		return err
	}

	if restoreErr := restore(); restoreErr != nil {
		return fmt.Errorf("%w; restoring the previous configuration failed too: %w", err, restoreErr)
	}

	// The restart that brings Authelia back must finish even if the request
	// that started it has timed out or was cancelled...
	if restartErr := restarter.Restart(context.WithoutCancel(ctx)); restartErr != nil {
		return fmt.Errorf("%w; the previous configuration was restored, but %w", err, restartErr)
	}

	return fmt.Errorf("%w; the previous configuration was restored", err)
}

// SetMailer changes how Authelia sends its email and restarts it, restoring
// the previous configuration if Authelia doesn't accept the new one.
func SetMailer(ctx context.Context, mailer *authelia.Mailer) error {
	store := services.From(ctx).Authelia

	previous, err := store.SetMailer(mailer)
	if err != nil {
		return err
	}

	return restartOrRestore(ctx, func() error { return store.RestoreConfig(previous) })
}

// SetSingleSignOn changes whether administrators sign in through Authelia.
// Turning it on or off changes the clients Authelia serves, so it deploys.
func SetSingleSignOn(ctx context.Context, enabled, required bool, redirectURI string) error {
	store := services.From(ctx).Authelia

	previous, err := store.SingleSignOn()
	if err != nil {
		return err
	}

	changed := previous
	changed.Enabled, changed.Required, changed.RedirectURI = enabled, required, redirectURI
	if _, err := store.SaveSingleSignOn(changed); err != nil {
		return err
	}

	if previous.Enabled == enabled && previous.RedirectURI == redirectURI {
		return nil
	}

	err = Deploy(ctx)
	if err != nil && !errors.Is(err, authelia.ErrManualRestart) {
		if _, restoreErr := store.SaveSingleSignOn(previous); restoreErr != nil {
			return fmt.Errorf("%w; restoring the sign-in settings failed too: %w", err, restoreErr)
		}
	}

	return err
}

func desiredOIDC(ctx context.Context) ([]byte, error) {
	clients, err := model.Query[models.Client]().Get(ctx)
	if err != nil {
		return nil, err
	}

	configs := make([]authelia.Client, len(clients))
	for i, client := range clients {
		configs[i] = client.Config()
	}

	return services.From(ctx).Authelia.RenderOIDC(configs)
}

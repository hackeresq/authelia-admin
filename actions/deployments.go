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

	err = svc.Restarter.Restart(ctx)
	if err == nil || errors.Is(err, authelia.ErrManualRestart) {
		return err
	}

	if restoreErr := svc.Authelia.WriteOIDC(previous); restoreErr != nil {
		return fmt.Errorf("%w; restoring the previous configuration failed too: %w", err, restoreErr)
	}
	if restartErr := svc.Restarter.Restart(ctx); restartErr != nil {
		return fmt.Errorf("%w; the previous configuration was restored, but %w", err, restartErr)
	}

	return fmt.Errorf("%w; the previous configuration was restored", err)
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

package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// Record adds an entry to the audit log for the signed-in administrator.
func Record(ctx context.Context, action, subject string) error {
	entry := models.AuditEntry{
		Actor:     auth.ID(ctx),
		Action:    action,
		Subject:   subject,
		CreatedAt: date.Now(ctx),
	}

	return model.Create(ctx, &entry)
}

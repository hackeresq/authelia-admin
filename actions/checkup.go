package actions

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/authelia"
	"app/models"
	"app/services"
)

// Notice tells an administrator about something in Authelia's setup that
// keeps this application from working as they'd expect.
type Notice struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	// Import offers to import the clients that configuration.yml defines.
	Import bool `json:"import"`
}

// Checkup compares Authelia's own configuration with what this application
// needs from it.
func Checkup(ctx context.Context) ([]Notice, error) {
	svc := services.From(ctx)
	inspection := svc.Authelia.Inspect()
	notices := []Notice{}

	if !inspection.Readable {
		notices = append(notices, Notice{
			Title:  "configuration.yml couldn't be read",
			Detail: "It may use Authelia's template filter. Users and clients still work, but this page can't check that Authelia watches its users file or whether it defines clients of its own. If it configures OpenID Connect itself, set OIDC_EXTERNAL_PROVIDER=true.",
		})
	}

	if inspection.Readable && !inspection.LDAP && !inspection.Watch {
		notices = append(notices, Notice{
			Title:  "User changes need a restart of Authelia",
			Detail: "Authelia only reads its users file when it starts. Set authentication_backend.file.watch to true in configuration.yml, and changes made here apply right away.",
		})
	}

	foreign, err := UnimportedClients(ctx)
	if err != nil {
		return nil, err
	}
	if len(foreign) > 0 {
		notices = append(notices, Notice{
			Title:  "configuration.yml defines clients that aren't managed here",
			Detail: unimportedDetail(foreign),
			Import: true,
		})
	}

	if svc.Container != nil {
		files, err := svc.Container.ConfigFiles(ctx)
		if err != nil {
			slog.WarnContext(ctx, "Authelia's container couldn't be inspected.", "error", err)
		} else if notice, found := loadingNotice(svc.Authelia, files); found {
			notices = append(notices, notice)
		}
	}

	return notices, nil
}

// UnimportedClients returns the clients configuration.yml defines that this
// application doesn't manage yet.
func UnimportedClients(ctx context.Context) ([]authelia.ForeignClient, error) {
	foreign := services.From(ctx).Authelia.Inspect().Clients
	if len(foreign) == 0 {
		return nil, nil
	}

	managed, err := model.Query[models.Client]().Pluck[string](ctx, "client_id")
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(foreign, func(client authelia.ForeignClient) bool {
		return client.ID == "" || slices.Contains(managed, client.ID)
	}), nil
}

// ImportClients starts managing the clients configuration.yml defines, and
// returns how many it imported.
func ImportClients(ctx context.Context) (int, error) {
	foreign, err := UnimportedClients(ctx)
	if err != nil {
		return 0, err
	}

	for _, client := range foreign {
		imported := models.Client{
			ClientID:        client.ID,
			Name:            client.Name,
			Public:          client.Public,
			SecretHash:      client.Secret,
			Policy:          client.Policy,
			RequirePKCE:     client.RequirePKCE,
			TokenAuthMethod: client.TokenAuthMethod,
			RedirectURIs:    db.NewJSON(client.RedirectURIs),
			Scopes:          db.NewJSON(client.Scopes),
			ConsentMode:     client.ConsentMode,
			ConsentDuration: client.ConsentDuration,
			AllowedGroups:   db.NewJSON([]string{}),
			Lifespan:        client.Lifespan,
		}
		if err := model.Create(ctx, &imported); err != nil {
			return 0, err
		}
	}

	return len(foreign), nil
}

func unimportedDetail(foreign []authelia.ForeignClient) string {
	ids := make([]string, len(foreign))
	var losses []string
	for i, client := range foreign {
		ids[i] = client.ID
		if len(client.Unsupported) > 0 {
			losses = append(losses, client.ID+" ("+strings.Join(client.Unsupported, ", ")+")")
		}
	}

	detail := "Authelia takes its clients from the last file that lists any, so once oidc.yml holds a client, these stop working: " +
		strings.Join(ids, ", ") + ". Import them to manage them here, with their secrets unchanged."
	if len(losses) > 0 {
		detail += " Some of their settings can't be managed here and won't carry over: " + strings.Join(losses, "; ") + "."
	}

	return detail
}

func loadingNotice(store *authelia.Store, files []string) (Notice, bool) {
	oidc := slices.Index(files, store.OIDCPath())
	config := slices.Index(files, store.ConfigPath())
	wanted := "X_AUTHELIA_CONFIG=" + store.ConfigPath() + "," + store.OIDCPath()

	switch {
	case oidc < 0:
		return Notice{
			Title:  "Authelia doesn't load oidc.yml",
			Detail: "Clients deployed here won't reach Authelia. Its container loads " + strings.Join(files, ", ") + ". Set " + wanted + " on the Authelia container and recreate it.",
		}, true
	case config > oidc:
		return Notice{
			Title:  "Authelia loads oidc.yml before configuration.yml",
			Detail: "Clients in configuration.yml would replace the ones deployed here. Put oidc.yml last: " + wanted + ".",
		}, true
	}

	return Notice{}, false
}

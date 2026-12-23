package models

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"

	"app/authelia"
	"app/services"
)

// Admin is an Authelia user who belongs to the admin group.
type Admin struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Password    string `json:"-"`
}

var _ auth.Authenticatable = Admin{}

func (a Admin) AuthIdentifier() string {
	return a.Username
}

func (a Admin) AuthPassword() string {
	return a.Password
}

func (a Admin) AuthRememberToken() string {
	return ""
}

func CurrentAdmin(ctx context.Context) *Admin {
	return auth.User[Admin](ctx)
}

// Admins finds administrators in Authelia's users file, so a user who is
// disabled or leaves the admin group there is logged out on their next request.
type Admins struct{}

var _ auth.Users[Admin] = Admins{}

func (Admins) Find(ctx context.Context, username string) (*Admin, error) {
	store := services.From(ctx).Authelia

	user, err := store.User(username)
	if errors.Is(err, authelia.ErrUserNotFound) || (err == nil && !store.IsAdmin(user)) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &Admin{Username: user.Username, DisplayName: user.DisplayName, Email: user.Email, Password: user.Password}, nil
}

func (a Admins) FindForLogin(ctx context.Context, login string) (*Admin, error) {
	users, err := services.From(ctx).Authelia.Users()
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if strings.EqualFold(user.Username, login) {
			return a.Find(ctx, user.Username)
		}
	}

	return nil, nil
}

func (Admins) FindByEmail(context.Context, string) (*Admin, error) {
	return nil, nil
}

func (Admins) UpdatePassword(context.Context, *Admin, string) error {
	return errors.New("models: administrators change their password through the users file")
}

func (Admins) UpdateRememberToken(context.Context, *Admin, string) error {
	return nil
}

package users

import (
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/authelia"
	"app/models"
	"app/services"
)

type NewUser struct {
	Username    string   `json:"username" transform:"lowercase"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Groups      []string `json:"groups"`
	Disabled    bool     `json:"disabled"`
	Password    string   `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(64), rule.Regex(`^[a-z0-9._-]+$`)),
		rule.Field(&f.DisplayName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Groups, rule.Max(50), groupRules),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Confirmed),
	)
}

type UserChanges struct {
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Groups      []string `json:"groups"`
	Disabled    bool     `json:"disabled"`
	Password    *string  `json:"password"`
}

func (f *UserChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DisplayName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Groups, rule.Max(50), groupRules),
		rule.Field(&f.Password, rule.Min(8), rule.Confirmed),
	)
}

var groupRules = rule.Each(rule.Required, rule.Max(64), rule.Regex(`^[A-Za-z0-9._ -]+$`), rule.Distinct)

func Index(r *web.Request) *web.Response {
	store := services.From(r).Authelia

	users, err := store.Users()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{
		"users":      users,
		"adminGroup": store.AdminGroup,
	})
}

func Create(r *web.Request) *web.Response {
	store := services.From(r).Authelia

	groups, err := store.Groups()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{
		"groups":     groups,
		"adminGroup": store.AdminGroup,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hash, err := authelia.HashPassword(form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := authelia.User{
		Username:    form.Username,
		DisplayName: form.DisplayName,
		Email:       form.Email,
		Groups:      form.Groups,
		Disabled:    form.Disabled,
		Password:    hash,
	}

	err = services.From(r).Authelia.CreateUser(user)
	if errors.Is(err, authelia.ErrUserExists) {
		return web.Invalid("username", "This username is already taken.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Record(r, "Created user", user.Username); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "User "+user.Username+" created.")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	store := services.From(r).Authelia

	user, err := store.User(r.PathValue("user"))
	if err != nil {
		return notFoundOrFail(err)
	}

	groups, err := store.Groups()
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"user":                  user,
		"groups":                groups,
		"adminGroup":            store.AdminGroup,
		"isSelf":                user.Username == models.CurrentAdmin(r).Username,
		"canResetSecondFactors": services.From(r).Commander != nil,
	}
	if factors, err := store.SecondFactors(r, user.Username); err == nil {
		props["secondFactors"] = factors
	} else if !errors.Is(err, authelia.ErrNoDatabase) {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", props)
}

func Update(r *web.Request) *web.Response {
	store := services.From(r).Authelia

	user, err := store.User(r.PathValue("user"))
	if err != nil {
		return notFoundOrFail(err)
	}

	form, err := r.Validate[UserChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if user.Username == models.CurrentAdmin(r).Username {
		if form.Disabled {
			return web.Invalid("disabled", "You can't disable your own account.")
		}
		if !slices.Contains(form.Groups, store.AdminGroup) {
			return web.Invalid("groups", "You can't remove yourself from the "+store.AdminGroup+" group.")
		}
	}

	user.DisplayName, user.Email, user.Groups, user.Disabled = form.DisplayName, form.Email, form.Groups, form.Disabled
	if err := store.UpdateUser(user); err != nil {
		return notFoundOrFail(err)
	}

	if form.Password != nil {
		hash, err := authelia.HashPassword(*form.Password)
		if err != nil {
			return web.Fail(err)
		}
		if err := store.SetPassword(user.Username, hash); err != nil {
			return notFoundOrFail(err)
		}
	}

	if err := actions.Record(r, "Updated user", user.Username); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "User "+user.Username+" updated.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	username := r.PathValue("user")
	if username == models.CurrentAdmin(r).Username {
		inertia.Flash(r, "error", "You can't delete your own account.")

		return web.RedirectRoute("users.index")
	}

	if err := services.From(r).Authelia.DeleteUser(username); err != nil {
		return notFoundOrFail(err)
	}

	if err := actions.Record(r, "Deleted user", username); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "User "+username+" deleted.")

	return web.RedirectRoute("users.index")
}

func notFoundOrFail(err error) *web.Response {
	if errors.Is(err, authelia.ErrUserNotFound) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}

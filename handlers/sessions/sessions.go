package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/authelia"
	"app/models"
)

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

// unknownUserHash is checked when no administrator matches, so a login takes
// as long whether or not the username exists...
const unknownUserHash = "$argon2id$v=19$m=65536,t=3,p=4$5LFt9pixgcR09qxsxC/59w$KMOVN2l2OlIHC8dHubi8LvvpEMIiMV8OMcEBGTxKy30"

func Create(r *web.Request) *web.Response {
	return inertia.Render("Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	admin, err := models.Admins{}.FindForLogin(r, form.Username)
	if err != nil {
		return web.Fail(err)
	}

	hash := unknownUserHash
	if admin != nil {
		hash = admin.Password
	}
	if !authelia.CheckPassword(form.Password, hash) || admin == nil {
		return web.Invalid("username", "These credentials don't match an Authelia administrator.")
	}

	if err := auth.Login(r, admin, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

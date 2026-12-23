package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/authelia"
	"app/models"
	"app/services"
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
	sso, passwordAllowed, err := signInMethods(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Login", inertia.Props{
		"throughAuthelia": sso,
		"passwordAllowed": passwordAllowed,
	})
}

// signInMethods reports whether administrators may sign in through Authelia
// and with their password. The password stays available whenever Authelia
// is down, so a broken Authelia can still be repaired from here.
func signInMethods(r *web.Request) (throughAuthelia, password bool, err error) {
	svc := services.From(r)

	sso, err := svc.Authelia.SingleSignOn()
	if err != nil {
		return false, false, err
	}

	throughAuthelia = sso.Enabled && svc.Authelia.Portal() != ""
	password = !throughAuthelia || !sso.Required || !svc.Health.Healthy(r)

	return throughAuthelia, password, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	if _, passwordAllowed, err := signInMethods(r); err != nil {
		return web.Fail(err)
	} else if !passwordAllowed {
		return web.Invalid("username", "Sign in through Authelia. Passwords only work here while Authelia is down.")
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

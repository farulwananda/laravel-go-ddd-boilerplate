package client

import (
	"errors"
	"strings"

	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/modules/auth/application"
	"app/modules/auth/domain"
	"app/modules/auth/google"
	"app/shared/api"
)

func register(r *web.Request) *web.Response {
	form, err := r.Validate[registerForm]()
	if err != nil {
		return web.Fail(err)
	}

	pair, err := application.Register(r, form.Name, form.Email, form.Password, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(r, "Pendaftaran berhasil.", newTokenPairResource(r, pair))
}

func login(r *web.Request) *web.Response {
	form, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Guessing one account's password from many addresses. The key drops accents, as MySQL does when it compares emails.
	if _, err := rate.Attempt(r, "login:"+strings.ToLower(str.ASCII(form.Email)), rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	pair, err := application.Login(r, form.Email, form.Password, form.DeviceName)
	if errors.Is(err, application.ErrInvalidCredentials) {
		return web.Invalid("email", "Email atau kata sandi salah.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.Respond(r, 200, "Berhasil masuk.", newTokenPairResource(r, pair))
}

func loginWithGoogle(r *web.Request) *web.Response {
	form, err := r.Validate[googleLoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	pair, err := application.LoginWithGoogle(r, form.IDToken, form.DeviceName)
	switch {
	case errors.Is(err, google.ErrInvalidToken):
		return web.Invalid("id_token", "Login Google gagal atau sudah kedaluwarsa. Coba masuk dengan Google lagi.")
	case errors.Is(err, google.ErrEmailMissing):
		return web.Invalid("id_token", "Akun Google ini tidak punya alamat email yang terverifikasi. Gunakan akun Google lain.")
	case err != nil:
		return web.Fail(err)
	}

	return api.Respond(r, 200, "Berhasil masuk.", newTokenPairResource(r, pair))
}

func me(r *web.Request) *web.Response {
	return api.OK(r, newUserResource(*r.User[domain.User]()))
}

func refresh(r *web.Request) *web.Response {
	token, err := domain.FindToken(r, r.BearerToken(), domain.AbilityRefresh)
	if err != nil {
		return web.Fail(err)
	}

	pair, err := application.RefreshTokenPair(r, *r.User[domain.User](), token)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(r, newTokenPairResource(r, pair))
}

func logout(r *web.Request) *web.Response {
	if err := application.Logout(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return api.Message(r, "Berhasil keluar.")
}

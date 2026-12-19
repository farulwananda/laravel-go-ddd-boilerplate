package client

import (
	"context"
	"errors"
	"net/url"
	"path"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/modules/auth/application"
	"app/modules/auth/domain"
	"app/shared/api"
)

// forgotPassword always answers the same way, so the endpoint does not reveal which emails are registered. A second
// request within a minute sends nothing.
func forgotPassword(r *web.Request) *web.Response {
	form, err := r.Validate[forgotPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	frontendURL := application.SettingsFrom(r).FrontendURL
	err = laravelauth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *domain.User, link string) error {
		return mail.To(user).Queue(ctx, application.ResetPasswordMail{Name: user.Name, URL: frontendResetURL(frontendURL, link)})
	})
	if err != nil {
		return web.Fail(err)
	}

	return api.Message(r, "Jika email terdaftar, link untuk mengatur ulang kata sandi sudah dikirim.")
}

func resetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[resetPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = application.ResetPassword(r, form.Email, form.Token, form.Password)
	if _, invalid := errors.AsType[*web.InputError](err); invalid {
		return web.Invalid("email", "Link atur ulang kata sandi tidak valid atau sudah kedaluwarsa. Minta link baru.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.Message(r, "Kata sandi berhasil diubah. Silakan masuk dengan kata sandi baru.")
}

// frontendResetURL points the reset link at the frontend's reset page: Laravel's link names this API's
// password.reset route, whose last path segment is the token and whose query holds the email.
func frontendResetURL(frontendURL, link string) string {
	parsed, err := url.Parse(link)
	if err != nil {
		return frontendURL + "/reset-password"
	}
	query := url.Values{"token": {path.Base(parsed.Path)}, "email": {parsed.Query().Get("email")}}

	return frontendURL + "/reset-password?" + query.Encode()
}

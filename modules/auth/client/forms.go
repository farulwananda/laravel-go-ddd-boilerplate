package client

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/modules/auth/domain"
	"app/shared/rules"
)

type registerForm struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	DeviceName           string `json:"device_name"`
}

func (f *registerForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.Name, "nama", rules.Required, rules.MaxLength(255)),
		rules.Field(&f.Email, "email", rules.Required, rules.Email, rules.MaxLength(255),
			model.Unique[domain.User]("email").Message(rules.MessageUnique)),
		rules.Field(&f.Password, "kata sandi", rules.Required, rules.MinLength(8), rules.PasswordBytes,
			rules.Confirmed.Message("Konfirmasi kata sandi tidak sama.")),
		rules.Field(&f.DeviceName, "nama perangkat", rules.Required, rules.MaxLength(255)),
	)
}

type loginForm struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.Email, "email", rules.Required, rules.Email),
		rules.Field(&f.Password, "kata sandi", rules.Required),
		rules.Field(&f.DeviceName, "nama perangkat", rules.Required, rules.MaxLength(255)),
	)
}

type googleLoginForm struct {
	AccessToken string `json:"access_token"`
	DeviceName  string `json:"device_name"`
}

func (f *googleLoginForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.AccessToken, "token Google", rules.Required),
		rules.Field(&f.DeviceName, "nama perangkat", rules.Required, rules.MaxLength(255)),
	)
}

type forgotPasswordForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *forgotPasswordForm) Rules() validation.Rules {
	return validation.For(f, rules.Field(&f.Email, "email", rules.Required, rules.Email))
}

type resetPasswordForm struct {
	Token                string `json:"token"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *resetPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rules.Field(&f.Token, "kode atur ulang kata sandi", rules.Required),
		rules.Field(&f.Email, "email", rules.Required, rules.Email),
		rules.Field(&f.Password, "kata sandi", rules.Required, rules.MinLength(8), rules.PasswordBytes,
			rules.Confirmed.Message("Konfirmasi kata sandi tidak sama.")),
	)
}

package application

import "go.laravel.com/mail"

// ResetPasswordMail sends a password reset link that opens the frontend's reset page.
type ResetPasswordMail struct {
	Name string
	URL  string
}

func (m ResetPasswordMail) Build() mail.Message {
	return mail.Message{
		Subject: "Atur ulang kata sandi kamu",
		View:    "mails.reset-password",
		Data:    m,
	}
}

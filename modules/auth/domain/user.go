package domain

import (
	"strconv"
	"time"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/shared/publicid"
)

// User is a customer, or a staff member when it holds a role.
type User struct {
	model.Model
	publicid.Key
	ID              int64
	Name            string
	Email           string
	EmailVerifiedAt *time.Time
	Password        *string `json:"-"`
	GoogleID        *string `json:"-"`
	RememberToken   *string `json:"-"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

var _ laravelauth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

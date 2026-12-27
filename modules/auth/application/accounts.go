package application

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/modules/auth/domain"
	"app/modules/auth/google"
)

// ErrInvalidCredentials means the email and password match no account.
var ErrInvalidCredentials = errors.New("invalid credentials")

// Register creates a customer and signs them in.
func Register(ctx context.Context, name, email, password, deviceName string) (TokenPair, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return TokenPair{}, err
	}

	user := domain.User{Name: name, Email: strings.ToLower(email), Password: &hashed}
	if err := model.Create(ctx, &user); err != nil {
		return TokenPair{}, err
	}

	return IssueTokenPair(ctx, user, deviceName, "")
}

// Login signs in the owner of email and password, or returns ErrInvalidCredentials. A Google-only account has no
// password and cannot sign in this way.
func Login(ctx context.Context, email, password, deviceName string) (TokenPair, error) {
	user, err := model.Query[domain.User]().WhereEq("email", strings.ToLower(email)).First(ctx)
	if db.IsNotFound(err) {
		return TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, err
	}
	if user.Password == nil || !hash.Check(password, *user.Password) {
		return TokenPair{}, ErrInvalidCredentials
	}

	return IssueTokenPair(ctx, user, deviceName, "")
}

// LoginWithGoogle signs in the owner of a Google ID token, creating or linking the account by email.
//
// Whoever registered an account may not own its email until that is verified, so linking such an account takes away its
// password and every token issued so far.
func LoginWithGoogle(ctx context.Context, googleIDToken, deviceName string) (TokenPair, error) {
	profile, err := google.ProfileFromIDToken(ctx, googleIDToken, SettingsFrom(ctx).GoogleClientID)
	if err != nil {
		return TokenPair{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (TokenPair, error) {
		user, err := linkGoogleAccount(ctx, profile)
		if err != nil {
			return TokenPair{}, err
		}

		return IssueTokenPair(ctx, user, deviceName, "")
	})
}

func linkGoogleAccount(ctx context.Context, profile google.Profile) (domain.User, error) {
	email := strings.ToLower(profile.Email)

	user, err := model.Query[domain.User]().WhereEq("google_id", profile.ID).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		user, err = model.Query[domain.User]().WhereEq("email", email).LockForUpdate().First(ctx)
	}
	if db.IsNotFound(err) {
		user, err = domain.User{Name: profile.Name, Email: email}, nil
	}
	if err != nil {
		return domain.User{}, err
	}

	if user.ID != 0 && user.EmailVerifiedAt == nil {
		user.Password = nil
		if err := domain.RevokeAllTokens(ctx, user.ID); err != nil {
			return domain.User{}, err
		}
	}

	user.GoogleID = &profile.ID
	if user.EmailVerifiedAt == nil {
		now := date.Now(ctx).UTC()
		user.EmailVerifiedAt = &now
	}
	save := model.Save[domain.User]
	if user.ID == 0 {
		save = model.Create[domain.User]
	}
	if err := save(ctx, &user); err != nil {
		return domain.User{}, err
	}

	return user, nil
}

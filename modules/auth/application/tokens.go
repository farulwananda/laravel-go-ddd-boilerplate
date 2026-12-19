package application

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/str"

	"app/modules/auth/domain"
)

// TokenPair is what a sign-in returns: a short-lived access token and a long-lived refresh token.
type TokenPair struct {
	User                  domain.User
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

// IssueTokenPair issues an access and a refresh token that share a family, so logout can revoke both. Pass the
// family of a refreshed session to keep it, or "" for a new sign-in.
func IssueTokenPair(ctx context.Context, user domain.User, deviceName, family string) (TokenPair, error) {
	if family == "" {
		family = str.UUID()
	}
	settings := SettingsFrom(ctx)
	now := date.Now(ctx).UTC()
	pair := TokenPair{User: user, AccessTokenExpiresAt: now.Add(settings.AccessTokenTTL), RefreshTokenExpiresAt: now.Add(settings.RefreshTokenTTL)}

	var err error
	if _, pair.AccessToken, err = domain.IssueToken(ctx, user.ID, deviceName, domain.AbilityAccess, family, pair.AccessTokenExpiresAt); err != nil {
		return TokenPair{}, err
	}
	if _, pair.RefreshToken, err = domain.IssueToken(ctx, user.ID, deviceName, domain.AbilityRefresh, family, pair.RefreshTokenExpiresAt); err != nil {
		return TokenPair{}, err
	}

	return pair, nil
}

// RefreshTokenPair rotates: it ends the refresh token's session (it and its access token) and issues a new pair in
// the same family. A used refresh token stops working.
func RefreshTokenPair(ctx context.Context, user domain.User, refreshToken domain.AccessToken) (TokenPair, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (TokenPair, error) {
		if err := domain.RevokeSession(ctx, refreshToken); err != nil {
			return TokenPair{}, err
		}

		return IssueTokenPair(ctx, user, refreshToken.Name, refreshToken.Family)
	})
}

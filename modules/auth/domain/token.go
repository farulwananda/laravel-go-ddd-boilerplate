package domain

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Ability is what a token may be used for.
type Ability string

const (
	// AbilityAccess calls the API. Short-lived.
	AbilityAccess Ability = "access"
	// AbilityRefresh only exchanges itself for a new token pair. Long-lived, single use.
	AbilityRefresh Ability = "refresh"
)

// AccessToken is one bearer token of a user. Only its SHA-256 hash is stored, so a leaked database leaks no working
// token. The access and refresh token of one sign-in share a family, so logout can revoke both.
type AccessToken struct {
	model.Model
	ID        int64
	UserID    int64
	Name      string
	Ability   Ability
	TokenHash string
	Family    string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IssueToken creates a token and returns it with its plain text, which is shown once and never stored.
func IssueToken(ctx context.Context, userID int64, name string, ability Ability, family string, expiresAt time.Time) (AccessToken, string, error) {
	plain := rand.Text() + rand.Text()
	token := AccessToken{UserID: userID, Name: name, Ability: ability, TokenHash: hashToken(plain), Family: family, ExpiresAt: expiresAt}
	if err := model.Create(ctx, &token); err != nil {
		return AccessToken{}, "", err
	}

	return token, plain, nil
}

// FindToken returns the unexpired token of ability whose plain text is plain, or a *db.NotFoundError.
func FindToken(ctx context.Context, plain string, ability Ability) (AccessToken, error) {
	return model.Query[AccessToken]().
		WhereEq("token_hash", hashToken(plain)).
		WhereEq("ability", ability).
		WhereGt("expires_at", date.Now(ctx).UTC()).
		First(ctx)
}

// RevokeSession deletes token and the other token of its pair.
func RevokeSession(ctx context.Context, token AccessToken) error {
	_, err := model.Query[AccessToken]().
		WhereEq("user_id", token.UserID).
		WhereGroup(func(q *model.Builder[AccessToken]) *model.Builder[AccessToken] {
			return q.WhereEq("id", token.ID).OrWhereEq("family", token.Family)
		}).
		Delete(ctx)

	return err
}

// RevokeAllTokens signs the user out everywhere.
func RevokeAllTokens(ctx context.Context, userID int64) error {
	_, err := model.Query[AccessToken]().WhereEq("user_id", userID).Delete(ctx)

	return err
}

// PruneExpiredTokens deletes tokens that expired more than keep ago.
func PruneExpiredTokens(ctx context.Context, keep time.Duration) (int64, error) {
	return db.Table("access_tokens").WhereLt("expires_at", date.Now(ctx).UTC().Add(-keep)).Delete(ctx)
}

// UserFromToken finds the user of a bearer token of ability; nil when the token is unknown or expired.
func UserFromToken(ctx context.Context, plain string, ability Ability) (*User, error) {
	if plain == "" {
		return nil, nil
	}

	token, err := FindToken(ctx, plain, ability)
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user, err := model.Find[User](ctx, token.UserID)
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func hashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}

func isNotFound(err error) bool {
	_, ok := errors.AsType[*db.NotFoundError](err)

	return ok
}

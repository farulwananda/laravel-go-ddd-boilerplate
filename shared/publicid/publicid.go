// Package publicid gives a model a lowercase ULID public_id that routes and API payloads use instead of the
// numeric key. The numeric id stays the primary key for foreign keys and joins and never leaves the API.
package publicid

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/str"
)

// Pattern matches a ULID in either case; clients may send public ids in upper case.
var Pattern = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]{26}$`)

// Key is embedded in a model to give it the public_id column, filled on create and used as its route key.
type Key struct {
	PublicID string `json:"-"`
}

func New() string {
	return strings.ToLower(str.ULID())
}

func (k *Key) Creating(ctx context.Context) error {
	if k.PublicID == "" {
		k.PublicID = New()
	}

	return nil
}

func (Key) RouteKeyName() string {
	return "public_id"
}

// Normalize lowercases a value shaped like a public id and leaves anything else unchanged.
func Normalize(value string) string {
	if Pattern.MatchString(value) {
		return strings.ToLower(value)
	}

	return value
}

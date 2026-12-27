// Package google reads the Google account behind an ID token that the frontend got from Google Sign-In, verified as
// Google documents it: https://developers.google.com/identity/gsi/web/guides/verify-google-id-token
package google

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// keysURL lists the public keys Google signs ID tokens with, as a JSON Web Key Set.
const keysURL = "https://www.googleapis.com/oauth2/v3/certs"

var issuers = []string{"https://accounts.google.com", "accounts.google.com"}

// ErrInvalidToken means the token does not prove a Google sign-in to this app: it is forged, expired or issued to
// another app.
var ErrInvalidToken = errors.New("google: the ID token is invalid, expired or not issued to this app")

// ErrEmailMissing means the Google account has no verified email address.
var ErrEmailMissing = errors.New("google: the account has no verified email address")

// Profile is the Google account of a token.
type Profile struct {
	ID    string
	Email string
	Name  string
}

type claims struct {
	Issuer        string `json:"iss"`
	Audience      string `json:"aud"`
	ExpiresAt     int64  `json:"exp"`
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}

// ProfileFromIDToken returns the Google account idToken was issued for, if Google issued it to clientID. An empty
// clientID refuses every token. Failing to get Google's keys is an outage and returns as the client's error.
func ProfileFromIDToken(ctx context.Context, idToken, clientID string) (Profile, error) {
	if clientID == "" {
		return Profile{}, ErrInvalidToken
	}

	keys, err := publicKeys(ctx)
	if err != nil {
		return Profile{}, err
	}
	token, ok := verifiedClaims(idToken, keys)
	if !ok || token.Audience != clientID || !slices.Contains(issuers, token.Issuer) ||
		token.ExpiresAt <= date.Now(ctx).Unix() || token.Subject == "" {
		return Profile{}, ErrInvalidToken
	}
	if token.Email == "" || !token.EmailVerified {
		return Profile{}, ErrEmailMissing
	}
	if token.Name == "" {
		token.Name = token.Email
	}

	return Profile{ID: token.Subject, Email: token.Email, Name: token.Name}, nil
}

// publicKeys fetches Google's current signing keys by key id.
func publicKeys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	set, err := httpclient.GetJSON[struct {
		Keys []struct {
			ID       string `json:"kid"`
			Type     string `json:"kty"`
			Modulus  string `json:"n"`
			Exponent string `json:"e"`
		} `json:"keys"`
	}](ctx, keysURL)
	if err != nil {
		return nil, err
	}

	keys := map[string]*rsa.PublicKey{}
	for _, key := range set.Keys {
		if key.Type != "RSA" {
			continue
		}
		modulus, err := base64.RawURLEncoding.DecodeString(key.Modulus)
		if err != nil {
			return nil, err
		}
		exponent, err := base64.RawURLEncoding.DecodeString(key.Exponent)
		if err != nil {
			return nil, err
		}
		keys[key.ID] = &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(new(big.Int).SetBytes(exponent).Int64())}
	}

	return keys, nil
}

// verifiedClaims returns the claims of an ID token (header.claims.signature) that one of keys signed with RS256, the
// only algorithm Google uses.
func verifiedClaims(idToken string, keys map[string]*rsa.PublicKey) (claims, bool) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return claims{}, false
	}

	var header struct {
		Algorithm string `json:"alg"`
		KeyID     string `json:"kid"`
	}
	if !decodePart(parts[0], &header) || header.Algorithm != "RS256" || keys[header.KeyID] == nil {
		return claims{}, false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return claims{}, false
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(keys[header.KeyID], crypto.SHA256, digest[:], signature) != nil {
		return claims{}, false
	}

	var token claims
	ok := decodePart(parts[1], &token)

	return token, ok
}

func decodePart(part string, into any) bool {
	data, err := base64.RawURLEncoding.DecodeString(part)

	return err == nil && json.Unmarshal(data, into) == nil
}

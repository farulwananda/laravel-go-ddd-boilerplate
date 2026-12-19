// Package google reads the Google account behind an access token that the frontend got from Google Sign-In.
package google

import (
	"context"
	"errors"

	"go.laravel.com/httpclient"
)

// userInfoURL is Google's OpenID userinfo endpoint.
const userInfoURL = "https://www.googleapis.com/oauth2/v3/userinfo"

// ErrInvalidToken means Google refused the token: it is wrong or expired.
var ErrInvalidToken = errors.New("google: the access token is invalid or expired")

// ErrEmailMissing means the Google account has no email address.
var ErrEmailMissing = errors.New("google: the account has no email address")

// Profile is the Google account of a token.
type Profile struct {
	ID    string
	Email string
	Name  string
}

// ProfileFromAccessToken asks Google's userinfo endpoint who owns accessToken. Google answering 4xx means the
// token is bad (ErrInvalidToken); a timeout or 5xx is an outage and returns as the client's error.
func ProfileFromAccessToken(ctx context.Context, accessToken string) (Profile, error) {
	res, err := httpclient.Token(accessToken).Get(ctx, userInfoURL)
	if err != nil {
		return Profile{}, err
	}
	if res.ClientError() {
		return Profile{}, ErrInvalidToken
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Profile{}, err
	}

	claims, err := res.JSON[struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}]()
	if err != nil {
		return Profile{}, err
	}
	if claims.Sub == "" {
		return Profile{}, ErrInvalidToken
	}
	if claims.Email == "" {
		return Profile{}, ErrEmailMissing
	}
	if claims.Name == "" {
		claims.Name = claims.Email
	}

	return Profile{ID: claims.Sub, Email: claims.Email, Name: claims.Name}, nil
}

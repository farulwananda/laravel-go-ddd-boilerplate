package api

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// RequireAppKey lets only the app's own clients (frontend, mobile, backoffice) call client and backoffice routes:
// they send the API key in X-Api-Key. It fails closed: with no key configured every request is refused.
type RequireAppKey struct{}

func (RequireAppKey) Handle(r *web.Request, next web.Next) *web.Response {
	sent := strings.TrimSpace(r.Header.Get(HeaderAPIKey))
	valid := strings.TrimSpace(SettingsFrom(r).APIKey)

	if valid == "" || sent == "" || subtle.ConstantTimeCompare([]byte(sent), []byte(valid)) != 1 {
		return web.Fail(&Error{Status: http.StatusUnauthorized, Message: "Aplikasi ini tidak dikenali. Muat ulang halaman lalu coba lagi."})
	}

	return next(r)
}

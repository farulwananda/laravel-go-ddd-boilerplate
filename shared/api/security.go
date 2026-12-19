package api

import (
	"net"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// SecurityHeaders adds the browser hardening headers to every response, keeping any a handler set itself.
type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)

	setDefault(res.Header, "X-Content-Type-Options", "nosniff")
	setDefault(res.Header, "X-Frame-Options", "DENY")
	setDefault(res.Header, "Referrer-Policy", "strict-origin-when-cross-origin")
	setDefault(res.Header, "Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")

	if SettingsFrom(r).HSTS && (config.From(r).App.Env == config.Production || r.IsSecure()) {
		setDefault(res.Header, "Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return res
}

// TrustedHost answers only the configured hosts when the list is set. Requests from inside the container (the
// healthcheck on /up) pass: the remote address is the TCP peer, not a header.
type TrustedHost struct{}

func (TrustedHost) Handle(r *web.Request, next web.Next) *web.Response {
	hosts := SettingsFrom(r).TrustedHosts
	if len(hosts) == 0 || isLoopback(r.RemoteAddr) {
		return next(r)
	}

	host := strings.ToLower(r.Hostname())
	for _, trusted := range hosts {
		if trusted == host || (strings.HasPrefix(trusted, "*.") && strings.HasSuffix(host, trusted[1:])) {
			return next(r)
		}
	}

	return web.Fail(&Error{Status: http.StatusBadRequest, Message: "Alamat yang dibuka tidak dikenali."})
}

// CORSOrigin answers CORS in place of Laravel's HandleCORS and rejects browser requests from origins outside the
// allowed list.
type CORSOrigin struct{}

func (CORSOrigin) Handle(r *web.Request, next web.Next) *web.Response {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	// No Origin header means a same-origin call, a server (such as a DOKU webhook) or a native app, none of
	// which CORS protects against; the app key and bearer token guard those...
	if origin == "" {
		return next(r)
	}

	if !slices.Contains(SettingsFrom(r).AllowedOrigins, origin) {
		return web.Fail(&Error{Status: http.StatusForbidden, Message: "Permintaan dari situs ini tidak diizinkan."})
	}

	if r.Method == http.MethodOptions {
		return withCORS(web.NoContent(), origin)
	}

	return withCORS(next(r), origin)
}

func withCORS(res *web.Response, origin string) *web.Response {
	res.Header.Set("Access-Control-Allow-Origin", origin)
	res.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	res.Header.Set("Access-Control-Allow-Headers", strings.Join(corsAllowedHeaders, ", "))
	res.Header.Set("Access-Control-Expose-Headers", HeaderIdempotentReplayed)
	res.Header.Set("Access-Control-Max-Age", "600")
	res.Header.Add("Vary", "Origin")

	return res
}

func setDefault(header http.Header, key, value string) {
	if header.Get(key) == "" {
		header.Set(key, value)
	}
}

func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}

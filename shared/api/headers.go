package api

// The request headers of this API beyond the HTTP ones; browsers may send only the ones CORS allows.
const (
	// HeaderAPIKey carries the app's key on every client and backoffice route (RequireAppKey).
	HeaderAPIKey = "X-Api-Key"
	// HeaderIdempotencyKey makes a create safe to retry: the same key and payload return the same response.
	HeaderIdempotencyKey = "Idempotency-Key"
	// HeaderIdempotentReplayed is set on a response replayed for a repeated Idempotency-Key.
	HeaderIdempotentReplayed = "Idempotent-Replayed"
)

var corsAllowedHeaders = []string{"Content-Type", "Accept", "Authorization", "X-Requested-With", HeaderAPIKey, HeaderIdempotencyKey}

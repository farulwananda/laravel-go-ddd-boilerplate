package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/web"
)

// Idempotency replays a create sent again with the same Idempotency-Key and body (Stripe-style)
// instead of running it twice: the first response comes back with `Idempotent-Replayed: true`.
// Requests without the header pass through. The same key with another body answers 422; a request still running
// with the key answers 409. 5xx and 422 answers are not stored, so the client may retry them.
type Idempotency struct{}

var idempotencyKey = regexp.MustCompile(`^[A-Za-z0-9_\-]{1,255}$`)

type storedResponse struct {
	Signature string      `json:"signature"`
	Status    int         `json:"status"`
	Header    http.Header `json:"header"`
	Body      []byte      `json:"body"`
}

func (Idempotency) Handle(r *web.Request, next web.Next) *web.Response {
	key := strings.TrimSpace(r.Header.Get(HeaderIdempotencyKey))
	if key == "" || !slices.Contains([]string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}, r.Method) {
		return next(r)
	}
	if !idempotencyKey.MatchString(key) {
		return web.Fail(&Error{Status: http.StatusUnprocessableEntity, Message: "Kode pengaman permintaan tidak valid. Muat ulang halaman lalu coba lagi."})
	}

	body, err := r.PeekBody(int(r.Limits().Body))
	if err != nil {
		return web.Fail(err)
	}

	settings := SettingsFrom(r)
	store := cache.Use(settings.IdempotencyStore)
	cacheKey := "idempotency:" + scope(r) + ":" + hash(key)
	signature := hash(r.Method + " " + r.URL.Path + " " + canonical(body))

	if replay := stored(r, store, cacheKey, signature); replay != nil {
		return replay
	}

	lock := store.Lock(cacheKey+":lock", settings.IdempotencyLock)
	acquired, err := lock.Acquire(r)
	if err != nil {
		return web.Fail(err)
	}
	if !acquired {
		return web.Fail(&Error{Status: http.StatusConflict, Message: "Permintaan yang sama sedang diproses. Tunggu sebentar lalu coba lagi."})
	}
	defer lock.Release(r)

	if replay := stored(r, store, cacheKey, signature); replay != nil {
		return replay
	}

	res := next(r)
	if res.Status < http.StatusInternalServerError && res.Status != http.StatusUnprocessableEntity && res.Body != nil {
		header := res.Header.Clone()
		header.Del("Date")
		header.Del("Set-Cookie")

		entry := storedResponse{Signature: signature, Status: res.Status, Header: header, Body: res.Body}
		if err := store.Put(r, cacheKey, entry, settings.IdempotencyLifetime); err != nil {
			r.Report(err)
		}
	}

	return res
}

// stored returns the stored answer for this key, a 422 when the key was used for another body, or nil when
// nothing is stored.
func stored(r *web.Request, store *cache.Cache, cacheKey, signature string) *web.Response {
	entry, ok, err := store.Get[storedResponse](r, cacheKey)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return nil
	}
	if entry.Signature != signature {
		return web.Fail(&Error{Status: http.StatusUnprocessableEntity, Message: "Kode pengaman permintaan ini sudah dipakai untuk data lain. Muat ulang halaman lalu coba lagi."})
	}

	res := web.Text(string(entry.Body)).WithStatus(entry.Status)
	for name, values := range entry.Header {
		res.Header[name] = values
	}
	res.Header.Set(HeaderIdempotentReplayed, "true")

	return res
}

// canonical is body with JSON object keys sorted, so the same input matches however its keys are ordered (input
// normalization re-encodes the body, and clients may reorder keys). A body that is not JSON is used as it is.
func canonical(body []byte) string {
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return string(body)
	}
	sorted, err := json.Marshal(decoded)
	if err != nil {
		return string(body)
	}

	return string(sorted)
}

func scope(r *web.Request) string {
	if id := auth.ID(r); id != "" {
		return "u:" + id
	}

	return "ip:" + r.IP()
}

func hash(value string) string {
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}

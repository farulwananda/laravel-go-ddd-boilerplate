package api

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/web"
)

// Error is a failure whose message the client may read. Any other error answers the generic text of its
// status, so framework and internal details never leak.
type Error struct {
	Status  int
	Message string
}

// Errorf returns an Error with a formatted message.
func Errorf(status int, format string, args ...any) *Error {
	return &Error{Status: status, Message: fmt.Sprintf(format, args...)}
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Status }

// MessageValidationFailed is the message of a 422 whose field errors are under data.
const MessageValidationFailed = "Ada data yang perlu diperbaiki."

// RespondError renders every error in the envelope, on every path (this app is an API only, so /up and unknown
// URLs answer JSON too). It is the error handler's Respond hook, so headers such as Retry-After are kept.
func RespondError(r *web.Request, res *web.Response, err error) *web.Response {
	status := res.Status
	message := GenericMessage(status)
	var data any

	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		status, message = http.StatusUnprocessableEntity, MessageValidationFailed
		data = invalid.Fields
	} else if public, ok := errors.AsType[*Error](err); ok {
		message = public.Message
	}

	return res.WithBody(web.JSON(envelope(r, status, message, data, nil))).WithStatus(status)
}

// GenericMessage is the text of a status for errors that carry none of their own.
func GenericMessage(status int) string {
	switch {
	case status == http.StatusBadRequest:
		return "Permintaan tidak valid."
	case status == http.StatusUnauthorized:
		return "Silakan masuk terlebih dahulu."
	case status == http.StatusForbidden:
		return "Kamu tidak memiliki akses."
	case status == http.StatusNotFound:
		return "Data tidak ditemukan."
	case status == http.StatusMethodNotAllowed:
		return "Permintaan ini tidak didukung."
	case status == http.StatusRequestEntityTooLarge:
		return "Data yang dikirim terlalu besar."
	case status == http.StatusTooManyRequests:
		return "Terlalu banyak percobaan. Coba lagi nanti."
	case status == http.StatusServiceUnavailable:
		return "Layanan sedang tidak tersedia. Coba lagi beberapa saat lagi."
	case status >= http.StatusInternalServerError:
		return "Terjadi kesalahan pada server."
	default:
		return "Permintaan tidak dapat diproses."
	}
}

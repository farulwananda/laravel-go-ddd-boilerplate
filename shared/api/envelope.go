// Package api is the HTTP side of the shared kernel: the response envelope, error rendering and the shared
// middleware. It knows no module.
package api

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"
)

// MessageOK is the message of a successful response that has nothing more specific to say.
const MessageOK = "Permintaan berhasil diproses."

// Envelope is every response body: {code, success, message, data?, meta?, server_time}. DOKU webhooks are the
// exception: they answer in DOKU's own format.
type Envelope struct {
	Code       int       `json:"code"`
	Success    bool      `json:"success"`
	Message    string    `json:"message"`
	Data       any       `json:"data,omitzero"`
	Meta       *PageMeta `json:"meta,omitzero"`
	ServerTime string    `json:"server_time"`
}

// PageMeta describes one page of a list.
type PageMeta struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
}

// Respond answers status with message and, when data is not nil, data.
func Respond(r *web.Request, status int, message string, data any) *web.Response {
	return web.JSON(envelope(r, status, message, data, nil)).WithStatus(status)
}

// OK answers 200 with data and the generic success message.
func OK(r *web.Request, data any) *web.Response {
	return Respond(r, http.StatusOK, MessageOK, data)
}

// Created answers 201 with the created record.
func Created(r *web.Request, message string, data any) *web.Response {
	return Respond(r, http.StatusCreated, message, data)
}

// Message answers 200 with only a message.
func Message(r *web.Request, message string) *web.Response {
	return Respond(r, http.StatusOK, message, nil)
}

func envelope(r *web.Request, status int, message string, data any, meta *PageMeta) Envelope {
	return Envelope{
		Code:       status,
		Success:    status < http.StatusBadRequest,
		Message:    message,
		Data:       data,
		Meta:       meta,
		ServerTime: date.Now(r).UTC().Format("2006-01-02 15:04:05"),
	}
}

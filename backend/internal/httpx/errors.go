// Package httpx holds HTTP plumbing shared by every handler: JSON I/O, the
// error envelope, validation helpers, middleware and rate limiting.
package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Error is an API error that is safe to show to clients. Anything that is not
// an *Error is reported as a generic 500 and only logged server-side.
type Error struct {
	Status  int               `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	// RetryAfter, when > 0, is sent as the Retry-After header (seconds, rounded up).
	RetryAfter time.Duration `json:"-"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// NewError builds a client-safe error.
func NewError(status int, code, msg string) *Error {
	return &Error{Status: status, Code: code, Message: msg}
}

// Common errors.
var (
	ErrNotFound     = func() *Error { return NewError(http.StatusNotFound, "not_found", "Not found") }
	ErrUnauthorized = func() *Error { return NewError(http.StatusUnauthorized, "unauthorized", "Please sign in") }
)

// Validation returns a 400 validation_failed error.
func Validation(msg string, fields map[string]string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "validation_failed", Message: msg, Fields: fields}
}

// RateLimited returns a 429 error with Retry-After.
func RateLimited(retry time.Duration) *Error {
	return &Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "Too many requests. Please try again shortly.", RetryAfter: retry}
}

type errorEnvelope struct {
	Error *Error `json:"error"`
}

// WriteError writes err as the standard error envelope. Unknown errors become a
// generic 500; their details are logged with the request id, never returned.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		if errors.Is(err, context.Canceled) {
			// Client went away; nothing useful to send.
			slog.Debug("request canceled", "requestId", RequestIDFrom(r.Context()))
			apiErr = NewError(499, "client_closed", "Request canceled")
		} else {
			slog.Error("internal error", "requestId", RequestIDFrom(r.Context()), "method", r.Method, "path", r.URL.Path, "err", err.Error())
			apiErr = NewError(http.StatusInternalServerError, "internal_error", "Something went wrong on our side. Please try again.")
		}
	}
	if apiErr.RetryAfter > 0 {
		secs := int((apiErr.RetryAfter + time.Second - 1) / time.Second)
		if secs < 1 {
			secs = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(secs))
	}
	status := apiErr.Status
	if status == 499 {
		status = http.StatusBadRequest
	}
	WriteJSON(w, status, errorEnvelope{Error: apiErr})
}

// NotFoundHandler answers unknown routes with a JSON 404.
func NotFoundHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, NewError(http.StatusNotFound, "not_found", "No such endpoint"))
	})
}

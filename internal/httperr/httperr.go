// Package httperr defines the error type and handler func signature for HTTP handlers
// that return structured errors instead of writing error responses directly.
package httperr

import "net/http"

// Error carries an internal error, a user-facing message, and an HTTP status code together
// so handlers can return a single value that encodes all three.
type Error struct {
	Error   error
	Message string
	Code    int
	TraceID string
}

// HandlerFunc is an http.HandlerFunc variant that returns an *Error instead of writing error
// responses directly. Handlers return nil on success; a non-nil value is handled by the renderer.
type HandlerFunc func(http.ResponseWriter, *http.Request) *Error

// BadRequest returns a 400 error with a generic "Bad request." message.
func BadRequest(err error) *Error {
	return &Error{
		Error:   err,
		Message: "Bad request.",
		Code:    http.StatusBadRequest,
	}
}

// InternalServerError returns a 500 error with a generic "Something went wrong." message.
// Do not expose detail in the message. Log it via the Error field instead.
func InternalServerError(err error) *Error {
	return &Error{
		Error:   err,
		Message: "Something went wrong.",
		Code:    http.StatusInternalServerError,
	}
}

// NotFound returns a 404 error with a generic  "Not found." message.
// Do not expose deail in message. Log it via the Error field instead.
func NotFound(err error) *Error {
	return &Error{
		Error:   err,
		Message: "Not found.",
		Code:    http.StatusNotFound,
	}
}

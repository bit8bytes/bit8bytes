// Package httperr defines a structured error type for HTTP handlers.
//
// Standard http.HandlerFunc has no return value, so handlers must write error responses
// inline. This scatters status codes and messages across the codebase and makes it easy
// to accidentally expose internal error detail to clients.
//
// This package separates the internal error (for logging) from the user-facing message
// (safe to render). [HandlerFunc] is a handler signature that returns *Error instead of
// writing errors directly. A renderer such as the html package can then handle logging
// and response writing in one place.
//
// Constructor functions default to English messages but accept an optional translated
// string so callers can supply the right language without needing a translation layer
// inside this package.
package httperr

import "net/http"

// Error carries an internal error, a user-facing message, and an HTTP status code together
// so handlers can return a single value that encodes all three.
type Error struct {
	Err     error  // internal error for logging, never exposed to the client
	Message string // user-facing message, safe to render in a response body
	Code    int
}

// HandlerFunc is an http.HandlerFunc variant that returns an *Error instead of writing error
// responses directly. Handlers return nil on success; a non-nil value is handled by the renderer.
type HandlerFunc func(http.ResponseWriter, *http.Request) *Error

// BadRequest returns a 400 error. Defaults to "Bad request." if no message is provided.
func BadRequest(err error, message ...string) *Error {
	msg := "Bad request."
	if len(message) > 0 {
		msg = message[0]
	}
	return &Error{
		Err:     err,
		Message: msg,
		Code:    http.StatusBadRequest,
	}
}

// InternalServerError returns a 500 error. Defaults to "Something went wrong." if no message is provided.
// Do not expose internal detail in message.
func InternalServerError(err error, message ...string) *Error {
	msg := "Something went wrong."
	if len(message) > 0 {
		msg = message[0]
	}
	return &Error{
		Err:     err,
		Message: msg,
		Code:    http.StatusInternalServerError,
	}
}

// NotFound returns a 404 error. Defaults to "Not found." if no message is provided.
func NotFound(err error, message ...string) *Error {
	msg := "Not found."
	if len(message) > 0 {
		msg = message[0]
	}
	return &Error{
		Err:     err,
		Message: msg,
		Code:    http.StatusNotFound,
	}
}

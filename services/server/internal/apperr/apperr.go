// Package apperr menyediakan error aplikasi dengan kode dan status HTTP.
package apperr

import (
	"errors"
	"net/http"
)

// Error adalah error yang aman dikirim ke client.
type Error struct {
	Code    string
	Message string
	Status  int
	Details map[string]any
}

func (e *Error) Error() string { return e.Message }

// New membuat error aplikasi.
func New(status int, code, message string, details map[string]any) *Error {
	return &Error{Code: code, Message: message, Status: status, Details: details}
}

func Validation(message string) *Error {
	return New(http.StatusBadRequest, "VALIDATION", message, nil)
}

func Unauthenticated(message string) *Error {
	return New(http.StatusUnauthorized, "UNAUTHENTICATED", message, nil)
}

func Forbidden(message string) *Error {
	return New(http.StatusForbidden, "FORBIDDEN", message, nil)
}

func NotFound(message string) *Error {
	return New(http.StatusNotFound, "NOT_FOUND", message, nil)
}

func Conflict(message string) *Error {
	return New(http.StatusConflict, "CONFLICT", message, nil)
}

func RateLimited(message string) *Error {
	return New(http.StatusTooManyRequests, "RATE_LIMITED", message, nil)
}

func Internal(message string) *Error {
	return New(http.StatusInternalServerError, "INTERNAL", message, nil)
}

// As mengambil *Error dari err.
func As(err error) (*Error, bool) {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

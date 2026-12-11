// Package apperr holds the domain errors shared by every layer.
// The handler maps them to HTTP status codes in one place (writeError).
package apperr

import (
	"errors"
	"fmt"
)

// Sentinel kinds. Check them with errors.Is.
var (
	ErrNotFound   = errors.New("not found")
	ErrDuplicate  = errors.New("duplicate")
	ErrValidation = errors.New("validation failed")
	ErrConflict   = errors.New("conflict")
)

// Error carries a client-friendly message and wraps one of the kinds above.
type Error struct {
	kind error
	msg  string
}

func (e *Error) Error() string { return e.msg }
func (e *Error) Unwrap() error { return e.kind }

func newErr(kind error, format string, args ...any) error {
	return &Error{kind: kind, msg: fmt.Sprintf(format, args...)}
}

// NotFound -> 404
func NotFound(format string, args ...any) error { return newErr(ErrNotFound, format, args...) }

// Duplicate -> 409
func Duplicate(format string, args ...any) error { return newErr(ErrDuplicate, format, args...) }

// Validation -> 400
func Validation(format string, args ...any) error { return newErr(ErrValidation, format, args...) }

// Conflict -> 409 (business rule blocks the action)
func Conflict(format string, args ...any) error { return newErr(ErrConflict, format, args...) }

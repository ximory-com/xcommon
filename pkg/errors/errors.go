package errors

import (
	"errors"
	"fmt"
)

// Code represents a typed error code.
type Code string

const (
	Unknown         Code = "UNKNOWN"
	InvalidArgument Code = "INVALID_ARGUMENT"
	NotFound        Code = "NOT_FOUND"
	Conflict        Code = "CONFLICT"
	IOFailure       Code = "IO_FAILURE"
	NotImplemented  Code = "NOT_IMPLEMENTED"
)

// E is a structured error with code and message.
type E struct {
	Code Code
	Err  error
	Msg  string
}

func (e *E) Error() string {
	if e.Msg != "" {
		if e.Err != nil { return fmt.Sprintf("%s: %s: %v", e.Code, e.Msg, e.Err) }
		return fmt.Sprintf("%s: %s", e.Code, e.Msg)
	}
	if e.Err != nil { return fmt.Sprintf("%s: %v", e.Code, e.Err) }
	return string(e.Code)
}
func (e *E) Unwrap() error { return e.Err }

// New creates a new error with code and message.
func New(code Code, msg string) *E {
	return &E{Code: code, Msg: msg}
}

// Wrap wraps an existing error with code and message.
func Wrap(code Code, err error, msg string) *E {
	if err == nil { return &E{Code: code, Msg: msg} }
	return &E{Code: code, Err: err, Msg: msg}
}

// Is reports whether err or any wrapped error is target.
func Is(err, target error) bool { return errors.Is(err, target) }

// As finds the first error in err's chain that can be assigned to target.
func As(err error, target any) bool { return errors.As(err, target) }

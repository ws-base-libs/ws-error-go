// Package wserror provides domain-free structured error values: a typed code, a
// message, a source and an optional cause.
package wserror

import "strings"

// CodedError is the non-generic view of a structured error. Use it with
// errors.As when the concrete code type is unknown or irrelevant.
type CodedError interface {
	error
	ErrorCode() string
	ErrorMessage() string
	ErrorSource() string
}

// Error is a structured error value whose code has a caller-defined string type.
// Its methods are safe to call on a nil pointer.
type Error[Code ~string] struct {
	Code    Code
	Message string
	Source  string
	Cause   error
}

var _ CodedError = (*Error[string])(nil)

// New returns an *Error[Code] without a cause, typed as error.
func New[Code ~string](code Code, message, source string) error {
	return &Error[Code]{Code: code, Message: message, Source: source}
}

// Wrap returns an *Error[Code] carrying cause, typed as error. The result is
// non-nil even when cause is nil, so call Wrap only on a failure path.
func Wrap[Code ~string](code Code, message, source string, cause error) error {
	return &Error[Code]{Code: code, Message: message, Source: source, Cause: cause}
}

// Error formats the value as "Source [Code]: Message: Cause". Empty parts are
// omitted together with their separators. It returns "unknown error" if every
// part is empty and "<nil>" for a nil receiver.
func (e *Error[Code]) Error() string {
	if e == nil {
		return "<nil>"
	}

	head := e.Source
	if e.Code != "" {
		if head != "" {
			head += " "
		}
		head += "[" + string(e.Code) + "]"
	}

	var cause string
	if e.Cause != nil {
		cause = e.Cause.Error()
	}

	parts := make([]string, 0, 3)
	for _, part := range []string{head, e.Message, cause} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "unknown error"
	}
	return strings.Join(parts, ": ")
}

// Unwrap returns the cause, or nil.
func (e *Error[Code]) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// ErrorCode returns the code as a plain string.
func (e *Error[Code]) ErrorCode() string {
	if e == nil {
		return ""
	}
	return string(e.Code)
}

// ErrorMessage returns the message.
func (e *Error[Code]) ErrorMessage() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// ErrorSource returns the source.
func (e *Error[Code]) ErrorSource() string {
	if e == nil {
		return ""
	}
	return e.Source
}

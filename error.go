package luaconf

import (
	"fmt"
	"strings"
)

// ErrorKind allows matching different kinds of [ExposeError]'s.
//
//go:generate go tool stringer -type=ErrorKind
type ErrorKind int

const (
	// ErrKindExpectedPointer expected passed value to be a pointer.
	ErrKindExpectedPointer ErrorKind = iota

	// ErrKindExpectedFunction expected passed value to be a function or method.
	ErrKindExpectedFunction
)

func getErrorMsg(kind ErrorKind) string {
	switch kind {
	case ErrKindExpectedPointer:
		return "expected object or value to be a pointer"
	default:
		return "unknown error"
	}
}

// ExposeError contains information about an error on exposing a go object or value to Lua.
type ExposeError struct {
	// Path the path of the exposed value.
	Path string

	// Value is the value passed to the expose function.
	Value any

	// Kind allows to match different types of expose errors.
	Kind ErrorKind
}

func newExposeErr(path string, value any, kind ErrorKind) *ExposeError {
	return &ExposeError{
		Path:  path,
		Value: value,
		Kind:  kind,
	}
}

// Error implements `error`.
func (e *ExposeError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, getErrorMsg(e.Kind))
}

// Errors contains all errors occurred during configuration execution.
//
//nolint:errname // I feel `Errors` is a more API friendly name.
type Errors struct {
	// List of individual errors, expected errors will be [ExposeErr], backend errors will be attached as-is.
	errs []error
}

// Error implements `error`.
func (e *Errors) Error() string {
	var builder strings.Builder

	if len(e.errs) == 0 {
		return "unknown error"
	}

	builder.WriteString(e.errs[0].Error())

	for _, err := range e.errs[1:] {
		builder.WriteRune('\n')
		builder.WriteString(err.Error())
	}

	return builder.String()
}

// Unwrap implements Go's error wrapping.
func (e *Errors) Unwrap() []error {
	return e.errs
}

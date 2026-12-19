package luaconf

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf/backend"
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

	// ErrKindBackendError indicates an unknown backend error.
	ErrKindBackendError

	// ErrKindInvalidTag indicates a struct tag is malformed.
	ErrKindInvalidTag

	// ErrKindInvalidState is returned when backend reached an invalid non-recoverable impossible state.
	ErrKindInvalidState

	// ErrKindInvalidExposedType means an exposed object is not in a compatible type anymore, often caused by Lua
	// code reassigning it.
	ErrKindInvalidExposedType

	// ErrKindNotImplemented indicates a feature is not implemented by the current backend.
	ErrKindNotImplemented

	// ErrKindInvalidValue is returned if trying to assign a not valid value to a table or value node.
	ErrKindInvalidValue

	// ErrKindNoRootNode is returned if trying to assign a value to the root path (the empty path).
	ErrKindNoRootNode

	// ErrKindUnsupportedType indicates a Go or Lua type is not supported to be exposed by the current backend.
	ErrKindUnsupportedType
)

func backendToExposeErr(path string, val any, err error) *ExposeError {
	var kind ErrorKind

	switch {
	case errors.Is(err, backend.ErrInvalidTag):
		kind = ErrKindInvalidTag
	case errors.Is(err, backend.ErrInvalidState):
		kind = ErrKindInvalidState
	case errors.Is(err, backend.ErrInvalidExposedType):
		kind = ErrKindInvalidExposedType
	case errors.Is(err, backend.ErrNotImplemented):
		kind = ErrKindNotImplemented
	case errors.Is(err, backend.ErrInvalidValue):
		kind = ErrKindInvalidValue
	case errors.Is(err, backend.ErrNoRootNode):
		kind = ErrKindNoRootNode
	case errors.Is(err, backend.ErrUnsupportedType):
		kind = ErrKindUnsupportedType
	default:
		kind = ErrKindBackendError
	}

	return newExposeErr(path, val, kind, err)
}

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

	Err error
}

func newExposeErr(path string, value any, kind ErrorKind, err error) *ExposeError {
	return &ExposeError{
		Path:  path,
		Value: value,
		Kind:  kind,
		Err:   err,
	}
}

// Error implements `error`.
func (e *ExposeError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, getErrorMsg(e.Kind))
}

func (e *ExposeError) Unwrap() error {
	return e.Err
}

// Errors contains all errors occurred during configuration execution.
//
//nolint:errname // I feel `Errors` is a more API friendly name.
type Errors struct {
	// List of individual errors, expected errors will be [ExposeErr], backend errors will be attached as-is.
	Errors []error
}

// Error implements `error`.
func (e *Errors) Error() string {
	var builder strings.Builder

	if len(e.Errors) == 0 {
		return "unknown error"
	}

	builder.WriteString(e.Errors[0].Error())

	for _, err := range e.Errors[1:] {
		builder.WriteRune('\n')
		builder.WriteString(err.Error())
	}

	return builder.String()
}

// Unwrap implements Go's error wrapping.
func (e *Errors) Unwrap() []error {
	return e.Errors
}

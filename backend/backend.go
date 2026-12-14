// Package backends implements luaconf backend and contains types for implementing your own.
package backend

import (
	"errors"
	"io"
)

// Struct tag data.
const (
	StructTagName      = "luaconf"
	StructTagOmitZero  = "omitzero"
	StructTagOmitEmpty = "omitempty"
	StructTagSeparator = ","
)

// FieldTagOmit represents if a field is flagged with omitempty or omitzero.
type FieldTagOmit int

// Omit types.
const (
	// Default.
	OmitDisable FieldTagOmit = iota
	OmitZero
	OmitEmpty
)

var (
	// ErrInvalidTag means luaconf struct tag is malformed.
	ErrInvalidTag = errors.New("invalid struct tag")

	// ErrInvalidState indicates a bug in this library or backend or some invariant violated by unsafe code.
	ErrInvalidState = errors.New("backend reached an invalid impossible state cause a bug or use of unsafe code")

	// ErrInvalidExposedType indicates an exposed type is not the type it should be, it may be because it was reassigned from Lua code, by use
	// of unsafe code violating validations or by a backend bug.
	ErrInvalidExposedType = errors.New("exposed type has an invalid type, maybe it was reassigned from lua code?")

	// ErrNotImplemented indicates a feature is not implemented in current backend yet.
	ErrNotImplemented = errors.New("feature not implemented in this backend yet")
)

// ExposeOptions is an internal backend options, you should only interact with it if you are developing a custom [Backend].
type ExposeOptions struct {
	AsClass bool
	Handle  bool
}

type luaExecutor interface {
	DoString(str string) error
}

type exposer interface {
	Expose(path string, value any, opts *ExposeOptions) error
}

type sourcer interface {
	Source(mainFile io.Reader) error
}

// Backend is a Lua backend.
//
// TODO(docs): Improve docs.
type Backend interface {
	luaExecutor
	exposer
	sourcer
}

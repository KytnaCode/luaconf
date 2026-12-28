// Package backend implements luaconf backend and contains types for implementing your own.
package backend

import (
	"errors"
	"io"
	"reflect"
)

var (
	// ErrInvalidTag means luaconf struct tag is malformed.
	ErrInvalidTag = errors.New("invalid struct tag")

	// ErrInvalidState indicates a bug in this library or backend or some invariant violated by unsafe code.
	ErrInvalidState = errors.New("backend reached an invalid impossible state cause a bug or use of unsafe code")

	// ErrInvalidExposedType indicates an exposed type is not the type it should be, it may be because it was reassigned
	// from Lua code, by use of unsafe code violating validations or by a backend bug.
	ErrInvalidExposedType = errors.New("exposed type has an invalid type, maybe it was reassigned from lua code?")

	// ErrNotImplemented indicates a feature is not implemented in current backend yet.
	ErrNotImplemented = errors.New("feature not implemented in this backend yet")

	// ErrInvalidValue is returned if trying to assign a not valid value to a table or value node.
	ErrInvalidValue = errors.New("invalid value")

	// ErrUnsupportedType is returned when a type is not supported to be exposed to Lua.
	ErrUnsupportedType = errors.New("unsupported type")
)

// MethodExposer takes a struct's [ValueInfo] and one of its method's data, it controls which methods are exposed and
// the name they will have.
//
// If the empty string is returned, the method will be not exposed, otherwise it'll have the returned string as name.
// use meth. Name to keep it as is.
type MethodExposer func(info *ValueInfo, meth reflect.Method) string

// ExposeOptions is an internal backend options, you should only interact with it if you are developing a
// custom [Backend].
type ExposeOptions struct {
	AsClass             bool
	Handle              bool
	MethodExposer       MethodExposer
	Static              reflect.Value
	StaticMethodExposer MethodExposer
}

// ValueInfo contains exposed value extra info.
type ValueInfo struct {
	// Depth is how nested the values is, 1 for root objects, 2 for its children and so on.
	Depth int

	// Class indicates if values is or not a class.
	Class bool
}

// ValueMetadata contains value's [ValueInfo] plus other metadata that shouldn't be accessible to user in things like
// custom [MethodExposer] implementations.
type ValueMetadata struct {
	ValueInfo

	MethodExposer       MethodExposer
	StaticMethods       reflect.Value
	StaticMethodExposer MethodExposer
}

// Backend is a Lua backend.
//
// TODO(docs): Improve docs.
type Backend interface {
	DoString(str string) error
	Expose(path string, value any, opts *ExposeOptions) error
	Source(mainFile io.Reader) error
}

// FileSourcer should be implemented for [Backend]s that allow to source configuration from files. [luaconf.Context]
// will use it if exists, otherwise it will use a fallback implement with `Source` method.
//
// Only implement this if your backend support sourcing files efficiently, otherwise let [luaconf.Context] use its
// fallback implementation.
type FileSourcer interface {
	SourceFile(mainFilePath string) error
}

// StringSourcer should be implemented for [Backend]s that allow to source configuration from strings. [luaconf.Context]
// will use it if exists, otherwise it will use a fallback implement with `Source` method.
//
// Only implement this if your backend support sourcing strings efficiently, otherwise let [luaconf.Context] use its
// fallback implementation.
type StringSourcer interface {
	SourceString(mainFileContent string) error
}

// FileExecutor should be implemented for [Backend]s that allow to execute Lua from files. [luaconf.Context] will use
// it if exists, otherwise it will use a fallback implementation with `DoString` method.
//
// Only implement this if your backend support executing files efficiently, otherwise let [luaconf.Context] use its
// fallback implementation.
type FileExecutor interface {
	// DoFile schedules a Lua file for executing on configuration source.
	DoFile(path string) error
}

// ReaderExecutor should be implemented for [Backend]s that allow to execute Lua from an [io.Reader].
// [luaconf.Context] will use it if exists, otherwise it will use a fallback implementation with `DoString` method.
//
// Only implement this if your backend support executing readers efficiently, otherwise let [luaconf.Context] use its
// fallback implementation.
type ReaderExecutor interface {
	// DoReader schedules a Lua reader for executing on configuration source. Reader will not be consumed until
	// configuration is sourced.
	DoReader(reader io.Reader) error
}

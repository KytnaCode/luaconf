// Package backends implements luaconf backend and contains types for implementing your own.
package backend

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"unicode"
)

// Struct tag data.
const (
	StructTagName      = "luaconf"
	StructTagOmitZero  = "omitzero"
	StructTagOmitEmpty = "omitempty"
	StructTagSeparator = ","
)

func snake_case(str string) string {
	str = strings.TrimSpace(str)

	var builder strings.Builder

	for i, c := range str[:len(str)-1] {
		builder.WriteRune(unicode.ToLower(c))

		if unicode.IsUpper(rune(str[i+1])) {
			builder.WriteRune('_')
		}
	}

	builder.WriteByte(str[len(str)-1])

	return builder.String()
}

// MethodExposer takes a struct's [ValueInfo] and one of its method's data, it controls which methods are exposed and the name they will
// have.
//
// If the empty string is returned, the method will be not exposed, otherwise it'll have the returned string as name. use meth. Name to keep
// it as is.
type MethodExposer func(info *ValueInfo, meth reflect.Method) string

var (
	_ MethodExposer = Methods()
	_ MethodExposer = MethodsSkip()
	_ MethodExposer = MethodsAll
	_ MethodExposer = MethodAllEvenUnexportedInternalMethods
)

// Methods is a [MethodExposer] that exposes methods with the given names.
//
// Exposed method names are converted to snake case.
func Methods(names ...string) MethodExposer {
	nameMap := make(map[string]struct{}, len(names))

	for _, name := range names {
		nameMap[name] = struct{}{}
	}

	return func(info *ValueInfo, meth reflect.Method) string {
		_, ok := nameMap[meth.Name]

		if ok {
			return snake_case(meth.Name)
		}

		return ""
	}
}

// MethodsSkip exposes all exported methods but those with the matching names.
//
// Exposed method names are converted to snake case.
func MethodsSkip(names ...string) MethodExposer {
	nameMap := make(map[string]struct{}, len(names))

	for _, name := range names {
		nameMap[name] = struct{}{}
	}

	return func(info *ValueInfo, meth reflect.Method) string {
		if !meth.IsExported() {
			return ""
		}

		_, ok := nameMap[meth.Name]

		if !ok {
			return snake_case(meth.Name)
		}

		return ""
	}
}

// MethodsAll exposes all exported methods with their names converted to snake case.
func MethodsAll(info *ValueInfo, meth reflect.Method) string {
	if meth.IsExported() {
		return snake_case(meth.Name)
	}

	return ""
}

// MethodAllEvenUnexportedInternalMethods exposes all methods, even unexported ones with their names converted to snake case.
//
// Not recommended.
func MethodAllEvenUnexportedInternalMethods(info *ValueInfo, meth reflect.Method) string {
	return snake_case(meth.Name)
}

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
	AsClass       bool
	Handle        bool
	MethodExposer MethodExposer
}

type ValueInfo struct {
	Depth int
}

type ValueMetadata struct {
	ValueInfo

	MethodExposer MethodExposer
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

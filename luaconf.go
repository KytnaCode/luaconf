// Package luaconf allows to easily implement Lua-based configuration in your Go apps.
package luaconf

import (
	"fmt"
	"io"
	"os"
	"reflect"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/internal/caseconv"
)

// Backend is used to execute Lua code and expose data from Go.
type Backend = backend.Backend

// MethodExposer takes a struct's [ValueInfo] and one of its method's data, it controls which methods are exposed and
// the name they will have.
//
// If the empty string is returned, the method will be not exposed, otherwise it'll have the returned string as name.
// use meth. Name to keep it as is.
type MethodExposer = backend.MethodExposer

var (
	_ MethodExposer = Methods(SnakeCase)
	_ MethodExposer = MethodsSkip(SnakeCase)
	_ MethodExposer = MethodsAll(SnakeCase)
	_ MethodExposer = MethodAllEvenUnexportedInternalMethods(SnakeCase)
)

// Methods is a [MethodExposer] that exposes methods with the given names.
//
// Exposed method names are converted to the given case.
func Methods(casing CaseConverter, names ...string) MethodExposer {
	nameMap := make(map[string]struct{}, len(names))

	for _, name := range names {
		nameMap[name] = struct{}{}
	}

	return func(_ *backend.ValueInfo, meth reflect.Method) string {
		_, ok := nameMap[meth.Name]

		if ok {
			return casing(meth.Name)
		}

		return ""
	}
}

// MethodsSkip exposes all exported methods but those with the matching names.
//
// Exposed method names are converted to the given case.
func MethodsSkip(casing CaseConverter, names ...string) MethodExposer {
	nameMap := make(map[string]struct{}, len(names))

	for _, name := range names {
		nameMap[name] = struct{}{}
	}

	return func(_ *backend.ValueInfo, meth reflect.Method) string {
		if !meth.IsExported() {
			return ""
		}

		_, ok := nameMap[meth.Name]

		if !ok {
			return casing(meth.Name)
		}

		return ""
	}
}

// MethodsAll exposes all exported methods with their names converted to the given case.
func MethodsAll(casing CaseConverter) MethodExposer {
	return func(_ *backend.ValueInfo, meth reflect.Method) string {
		if meth.IsExported() {
			return casing(meth.Name)
		}

		return ""
	}
}

// MethodAllEvenUnexportedInternalMethods exposes all methods, even unexported ones with their names converted to
// the given case.
//
// Not recommended.
func MethodAllEvenUnexportedInternalMethods(casing caseconv.CaseConverter) MethodExposer {
	return func(_ *backend.ValueInfo, meth reflect.Method) string {
		return casing(meth.Name)
	}
}

// Value represents a primitive non-slice and non-map value.
type Value interface {
	~float64 | ~float32 | ~int | ~int64 | ~int32 | ~int16 | ~int8 | ~bool | ~string
}

// Context handles Lua environment, allows executing Lua code and exposing Go code.
//
// TODO(docs): Improve docs when API is more complete.
type Context struct {
	backend Backend
	errors  Errors
}

// New creates a new [Context] with the given [Backend].
func New(backend Backend) *Context {
	return &Context{
		backend: backend,
	}
}

// Close underlying backend if needed. Does nothing for backends that don't need to be closed.
func (ctx *Context) Close() error {
	closer, ok := ctx.backend.(io.Closer)
	if !ok {
		return nil
	}

	if err := closer.Close(); err != nil {
		return fmt.Errorf("failed to close backend: %w", err)
	}

	return nil
}

// DoString schedules a string of Lua code to be executed on configuration source.
//
// TODO(docs): Improve docs.
func (ctx *Context) DoString(luaCode string) {
	err := ctx.backend.DoString(luaCode)
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, err)

		return
	}
}

// DoFile schedules a Lua file for executing. DoFile DOES NOT validate nor sanitizes the path, if you are going to
// dynamically build paths or execute arbitrary user files, do validation before call this method.
//
// If underlying backend implements [backend.FileExecutor] its `DoFile`
// method will be used, as a fallback, file will be read and its content will be passed to `DoString`.
//
// TODO(docs): Add examples.
func (ctx *Context) DoFile(path string) {
	fileExecutor, ok := ctx.backend.(backend.FileExecutor)
	if ok {
		err := fileExecutor.DoFile(path)
		if err != nil {
			ctx.errors.Errors = append(ctx.errors.Errors, err)
		}

		return
	}

	content, err := os.ReadFile(path) //nolint:gosec // caller is responsible to validate and sanitize the given path.
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, fmt.Errorf("could not read Lua file '%v': %w", path, err))

		return
	}

	ctx.DoString(string(content))
}

// DoReader schedules Lua code from an [io.Reader] for executing, reader will not be consumed until `Source` call.
// If underlying backend implements [backend.ReaderExecutor] it will use its `DoReader` method, as a fallback
// it will read the contents of the reader until EOF and pass them to `DoString`.
//
// TODO(docs): Add examples.
func (ctx *Context) DoReader(reader io.Reader) {
	readerExecutor, ok := ctx.backend.(backend.ReaderExecutor)
	if ok {
		err := readerExecutor.DoReader(reader)
		if err != nil {
			ctx.errors.Errors = append(ctx.errors.Errors, err)
		}

		return
	}

	content, err := io.ReadAll(reader)
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, fmt.Errorf("could not read Lua from reader: %w", err))

		return
	}

	ctx.DoString(string(content))
}

// ExposeObj exposes a Go struct as a plain Lua table, obj must be a pointer, once [Context.Source] called it will
// contain fields written in Lua configuration.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeObj(path string, obj any, methodExposer MethodExposer) {
	reflectVal := reflect.ValueOf(obj)
	if reflectVal.Kind() != reflect.Pointer {
		ctx.errors.Errors = append(ctx.errors.Errors, newExposeErr(path, obj, ErrKindExpectedPointer, nil))

		return
	}

	err := ctx.backend.Expose(path, obj, &backend.ExposeOptions{
		AsClass:       false,
		Handle:        true,
		MethodExposer: methodExposer,
	})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, obj, err))

		return
	}
}

// ExposeClass exposes a Go struct as a Lua class (using metatables).
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeClass(path string, class, static any, methodExposer MethodExposer) {
	staticMethods := reflect.ValueOf(static)
	if !staticMethods.IsValid() {
		staticMethods = reflect.Zero(reflect.TypeFor[struct{}]())
	}

	err := ctx.backend.Expose(path, class, &backend.ExposeOptions{
		Handle:              true,
		AsClass:             true,
		MethodExposer:       methodExposer,
		Static:              staticMethods,
		StaticMethodExposer: methodExposer,
	})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, class, err))

		return
	}
}

// ExposeClassStatic exposes a Go struct as a Lua class (using metatables) using a different [MethodExposer] for
// static and non-static methods, if your expose rule and naming conventions are the same for both use
// [Context.ExposeClass] instead.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeClassStatic(
	path string,
	class,
	static any,
	methodExposer,
	staticMethodExposer MethodExposer,
) {
	staticMethods := reflect.ValueOf(static)
	if !staticMethods.IsValid() {
		staticMethods = reflect.Zero(reflect.TypeFor[struct{}]())
	}

	err := ctx.backend.Expose(path, class, &backend.ExposeOptions{
		Handle:              true,
		AsClass:             true,
		MethodExposer:       methodExposer,
		Static:              staticMethods,
		StaticMethodExposer: staticMethodExposer,
	})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, class, err))

		return
	}
}

// ExposeVal exposes a Go primitive non-slice and non-map as a Lua value.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeVal[T Value](path string, val *T) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeSlice exposes a Go slice of primitive values to Lua.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeSlice[T Value](path string, val *[]T, methExposer MethodExposer) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true, MethodExposer: methExposer})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeMap exposes a Go map of primitive values to Lua.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeMap[K, V Value](path string, val *map[K]V, methExposer MethodExposer) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true, MethodExposer: methExposer})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeConst exposes a Go value to Lua that will not be read from Go. It don't make Lua value unmodifiable.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeConst(path string, val any) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: false})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeFunc exposes a Go function to Lua.
//
// TODO(docs): Improve docs and add examples.
func (ctx *Context) ExposeFunc(path string, fn any) {
	reflectVal := reflect.ValueOf(fn)
	if reflectVal.Kind() != reflect.Func {
		ctx.errors.Errors = append(ctx.errors.Errors, newExposeErr(path, fn, ErrKindExpectedFunction, nil))

		return
	}

	err := ctx.backend.Expose(path, fn, nil)
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, fn, err))

		return
	}
}

// Source sources a Lua file from [io.Reader].
//
// TODO(docs): Improve docs.
func (ctx *Context) Source(mainFile io.Reader) error {
	err := ctx.backend.Source(mainFile)
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, err)
	}

	if len(ctx.errors.Errors) != 0 {
		return &ctx.errors
	}

	return nil
}

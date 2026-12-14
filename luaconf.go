package luaconf

import (
	"io"
	"reflect"

	"github.com/kytnacode/luaconf/backend"
)

// Backend is used to execute Lua code and expose data from Go.
type Backend = backend.Backend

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

// WithBackend creates a new [Context] with the given [Backend].
func WithBackend(backend Backend) *Context {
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

	return closer.Close()
}

// Do execute Lua code from an [io.reader].
//
// TODO(docs): Add examples.
func (ctx *Context) Do(luaCode io.Reader) {
	err := ctx.backend.Do(luaCode)
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeObj exposes a Go struct as a plain Lua table, obj must be a pointer, once [Context.Source] called it will contain fields written
// in Lua configuration.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeObj(path string, obj any) {
	reflectVal := reflect.ValueOf(obj)
	if reflectVal.Kind() != reflect.Pointer {
		ctx.errors.errs = append(ctx.errors.errs, newExposeErr(path, obj, ErrKindExpectedPointer))

		return
	}

	err := ctx.backend.Expose(path, obj, &backend.ExposeOptions{
		AsClass: false,
		Handle:  true,
	})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeClass exposes a Go struct as a Lua class (using metatables).
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeClass(path string, class any) {
	err := ctx.backend.Expose(path, class, &backend.ExposeOptions{
		AsClass: true,
	})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeVal exposes a Go primitive non-slice and non-map as a Lua value.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeVal[T Value](path string, val *T) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeSlice exposes a Go slice of primitive values to Lua.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeSlice[T Value](path string, val []T) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeMap exposes a Go map of primitive values to Lua.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeMap[K, V Value](path string, val map[K]V) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeConst exposes a Go value to Lua that will not be read from Go. It don't make Lua value unmodifiable.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeConst(path string, val any) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: false})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeFunc exposes a Go function to Lua.
//
// TODO(docs): Improve docs and add examples.
func (ctx *Context) ExposeFunc(path string, fn any) {
	reflectVal := reflect.ValueOf(fn)
	if reflectVal.Kind() != reflect.Func {
		ctx.errors.errs = append(ctx.errors.errs, newExposeErr(path, fn, ErrKindExpectedFunction))

		return
	}

	err := ctx.backend.Expose(path, fn, nil)
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// Source sources a Lua file from [io.Reader].
//
// TODO(docs): Improve docs.
func (ctx *Context) Source(mainFile io.Reader) error {
	err := ctx.backend.Source(mainFile)
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)
	}

	if len(ctx.errors.errs) != 0 {
		return &ctx.errors
	}

	return nil
}

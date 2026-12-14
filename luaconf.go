package luaconf

import (
	"io"
	"reflect"
	"strings"
	"unicode"

	"github.com/kytnacode/luaconf/backend"
)

// Backend is used to execute Lua code and expose data from Go.
type Backend = backend.Backend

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
type MethodExposer = backend.MethodExposer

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

	return func(info *backend.ValueInfo, meth reflect.Method) string {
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

	return func(info *backend.ValueInfo, meth reflect.Method) string {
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
func MethodsAll(info *backend.ValueInfo, meth reflect.Method) string {
	if meth.IsExported() {
		return snake_case(meth.Name)
	}

	return ""
}

// MethodAllEvenUnexportedInternalMethods exposes all methods, even unexported ones with their names converted to snake case.
//
// Not recommended.
func MethodAllEvenUnexportedInternalMethods(info *backend.ValueInfo, meth reflect.Method) string {
	return snake_case(meth.Name)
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

// TODO(docs): Improve docs.
func (ctx *Context) DoString(luaCode string) {
	err := ctx.backend.DoString(luaCode)
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeObj exposes a Go struct as a plain Lua table, obj must be a pointer, once [Context.Source] called it will contain fields written
// in Lua configuration.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeObj(path string, obj any, methodExposer MethodExposer) {
	reflectVal := reflect.ValueOf(obj)
	if reflectVal.Kind() != reflect.Pointer {
		ctx.errors.errs = append(ctx.errors.errs, newExposeErr(path, obj, ErrKindExpectedPointer))

		return
	}

	err := ctx.backend.Expose(path, obj, &backend.ExposeOptions{
		AsClass:       false,
		Handle:        true,
		MethodExposer: methodExposer,
	})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeClass exposes a Go struct as a Lua class (using metatables).
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeClass(path string, class any, methodExposer MethodExposer) {
	err := ctx.backend.Expose(path, class, &backend.ExposeOptions{
		AsClass:       true,
		MethodExposer: methodExposer,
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
func (ctx *Context) ExposeSlice[T Value](path string, val []T, methodExposer MethodExposer) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true})
	if err != nil {
		ctx.errors.errs = append(ctx.errors.errs, err)

		return
	}
}

// ExposeMap exposes a Go map of primitive values to Lua.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeMap[K, V Value](path string, val map[K]V, methodExposer MethodExposer) {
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

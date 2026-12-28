// Package luaconf allows to easily implement Lua-based configuration in your Go apps.
package luaconf

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/internal/caseconv"
)

// BindModule when used as expose path, indicates to bind variable to configuration return value:
//
//		c := luaconf.New(gopher.New())
//	 defer c.Close()
//
//	 var got int
//
//	 c.ExposeVal(luaconf.BindModule, &got)
//
//	 if err := c.Source(strings.NewReader("return 42")); err != nil {
//	 	// Error handling...
//		}
//
//	 // `got` is now `42`.
const BindModule = ""

// Backend is used to execute Lua code and expose data from Go.
type Backend = backend.Backend

// MethodExposer takes a struct's [ValueInfo] and one of its method's data, it controls which methods are exposed and
// the name they will have.
//
// If the empty string is returned, the method will be not exposed, otherwise it'll have the returned string as name.
// use meth.Name to keep it as is.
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

// MethodsSkip is a [MethodExposer] that exposes all exported methods but those with the matching names.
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

// MethodsAll is a [MethodExposer] that exposes all exported methods with their names converted to the given case.
func MethodsAll(casing CaseConverter) MethodExposer {
	return func(_ *backend.ValueInfo, meth reflect.Method) string {
		if meth.IsExported() {
			return casing(meth.Name)
		}

		return ""
	}
}

// MethodAllEvenUnexportedInternalMethods is a [MethodExposer] that exposes all methods, even unexported ones with
// their names converted to the given case.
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
// Example:
//
//	c := luaconf.New(gopher.New()) // Use gopher backend.
//
//	// Schedule Lua code execution.
//	c.DoFile("my_file.lua")
//
//	// Expose objects
//	var myString string
//
//	c.ExposeVal("my.cool.path.string", &myString)
//
//	// Source configuration
//	mainFile := strings.NewReader(`
//	my.cool.path.string = "hello world"
//	`)
//
//	if err := c.Source(mainFile); err != nil {
//	  // See `errors` example...
//	}
type Context struct {
	backend Backend
	errors  Errors
}

// New creates a new [Context] with the given [Backend].
//
// To build a context using the built-in Gopher backend use:
//
//	c := luaconf.New(gopher.New())
func New(backend Backend) *Context {
	return &Context{
		backend: backend,
	}
}

// Close underlying backend if needed. Does nothing for backends that don't need to be closed. It is idempotent only if
// underlying backend is.
//
// Error can be ignored if backend says so.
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

// DoString schedules a string of Lua code to be executed on configuration source. Scheduled Lua is executed after
// exposing Go objects and before configuration is sourced:
//
//	c.DoString("result = 5")
//
//	result := 42
//
//	c.ExposeVal("result", &result)
//
//	mainFile := strings.NewReader("result = result * 2")
//
//	if err := c.Source(mainFile); err != nil {
//	  // error handling...
//	}
//
//	// `DoString` is executed after expose Go objects, so original result value of 42 will be overwritten, but is
//	// executed before configuration, so it will read the overwritten result value.
//	fmt.Println(result) // 10 = 5 * 2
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
// The usage is the same as [Context.DoString], see its documentation for an example.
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
// Usage is the same as [Context.DoString], see its documentation for an example.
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
// contain fields written in Lua configuration. It returns an [ExposeError] with kind [ErrKindNoRootNode] with
// called with an empty path.
//
// Example:
//
//	type MyStruct struct {
//	  MyField string // This field will be exposed as "MyField"
//	  WithTag uint `luaconf:"with_tag"` // This field will be exposed as "with_tag".
//	  unexported int // Unexported fields are never exposed.
//
//	  Greet func(string) string // Functions can be exposed too.
//	}
//
//	// Methods can be exposed by using a MethodExposer in the expose call.
//	// NOTE: ExposeObj only support exposing non-pointer methods, if a pointer method even exists in the struct
//	// an error will be returned. If you need mutate parent struct use ExposeClass.
//	func (s MyStruct) Hello() string {
//	  return "world!"
//	}
//
//	func main() {
//	  c := luaconf.New(gopher.New())
//
//	  var myStruct MyStruct
//
//	  // If your struct has no, or you don't want to expose methods, leave last parameter as `nil`.
//	  c.ExposeObj("my.cool.path", &myStruct, luaconf.MethodsAll(luaconf.SnakeCase))
//	}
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

// ExposeClass exposes a Go struct as a Lua class, class must be a pointer, [Context.Source] will write fields set
// by Lua back to class. It returns an [ExposeError] with kind [ErrKindNoRootNode] with called with an empty path.
//
// Example:
//
//	type MyStruct struct {
//	  MyField string // This field will be exposed as "MyField"
//	  WithTag uint `luaconf:"with_tag"` // This field will be exposed as "with_tag".
//	  unexported int // Unexported fields are never exposed.
//	  Static bool `luaconf:"static,,static"`
//
//	  Greet func(string) string // Functions can be exposed too.
//	}
//
//	// Methods can be exposed by using a MethodExposer in the expose call. ExposeClass can expose pointer methods.
//	func (s *MyStruct) Hello() string {
//	  return "world!"
//	}
//
//	func main() {
//	  c := luaconf.New(gopher.New())
//
//	  var myStruct MyStruct
//
//	  // If your struct has no, or you don't want to expose methods, leave last parameter as `nil`.
//	  c.ExposeObj("my.cool.path", &myStruct, luaconf.MethodsAll(luaconf.SnakeCase))
//	}
//
// For more detailed examples see `classes` example.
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
// [Context.ExposeClass] instead. It returns an [ExposeError] with kind [ErrKindNoRootNode] with called with an
// empty path.
//
// Usage is the same as [Context.ExposeClass] but the possibility of using different exposers, for an example see its
// documentation.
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

// ExposeVal exposes and binds a Go primitive non-slice and non-map as a Lua value, if its value is changed from Lua,
// whether it's from a method like [Context.DoString], or from sourcing configuration, the changes will be written
// back after calling [Context.Source]. It returns an [ExposeError] with kind [ErrKindNoRootNode] with called
// with an empty path.
//
// Example:
//
//	var got string
//
//	c.ExposeVal("result", &got)
//
//	mainFile := strings.NewReader("result = \"hello world!\")
//
//	if err := c.Source(); err != nil {
//	  // handle error...
//	}
//
//	// Changes were written back, `got` is now 'hello world'.
func (ctx *Context) ExposeVal[T Value](path string, val *T) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeSlice exposes and binds a Go slice as a Lua table. If its value is changed from Lua it will be written back as
// described in [Context.ExposeVal] documentation. It returns an [ExposeError] with kind [ErrKindNoRootNode] with
// called with an empty path.
//
// Accepts a [MethodExposer] that is used for slice elements and its descendants. For non-struct elements it's no-op.
// Can safely be set to nil, and it will use default method exposer if [Context] found a struct element.
//
//	var got []string
//
//	c.ExposeSlice("result", &got, nil)
//
//	mainFile := strings.NewReader("result = {\"hello\", \"world!\" })
//
//	if err := c.Source(); err != nil {
//	  // handle error...
//	}
//
//	// Changes were written back, `got` is now ["hello" "world"].
//
// TODO: Remove primitive value constraint.
func (ctx *Context) ExposeSlice[T Value](path string, val *[]T, methExposer MethodExposer) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true, MethodExposer: methExposer})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeMap exposes and binds a Go map as a Lua table. If its value is changed from Lua it will be written back as
// described in [Context.ExposeVal] documentation. It returns an [ExposeError] with kind [ErrKindNoRootNode]
// with called with an empty path.
//
// Accepts a [MethodExposer] that is used for map keys and elements and their descendants. For non-struct
// keys/elements it's no-op. Can safely be set to nil, and it will use default method exposer if [Context] found a
// struct key/element.
//
// TODO(docs): Add examples.
func (ctx *Context) ExposeMap[K, V Value](path string, val *map[K]V, methExposer MethodExposer) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: true, MethodExposer: methExposer})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeConst exposes a Go value to Lua, it will not be written back, to bind Go value to its Lua counterpart use
// [Context.ExposeVal], [Context.ExposeSlice], [Context.ExposeMap], [Context.ExposeObj], [Context.ExposeClass]
// or [Context.ExposeClassStatic] methods.
//
// It returns an [ExposeError] with kind [ErrKindNoRootNode] with called with an empty path.
//
// It DOES NOT make the Lua value read-only.
//
// Example:
//
//	c.ExposeConst("consts.pi", math.Pi)
//
//	// Now π is available from Lua as `consts.pi`.
func (ctx *Context) ExposeConst(path string, val any) {
	err := ctx.backend.Expose(path, val, &backend.ExposeOptions{Handle: false})
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, val, err))

		return
	}
}

// ExposeFunc exposes a Go function to Lua. Functions don't need to be of a particular form, any function
// can be exposed as its parameters and outputs are primitive values, slices, maps, structs made from supported
// types, interfaces, nil or pointers. It returns an [ExposeError] with kind [ErrKindNoRootNode] with called
// with an empty path.
//
// Functions with side effects can be exposed, but may introduce undefined behavior and be annoying to use, I advise
// you to keep exposed functions *pure* (as in functional programming) and for functions with side effects use
// Lua classes with [Context.ExposeClass] and [Context.ExposeClassStatic].
//
// To call a Lua function from Go, pass a pointer to a function variable instead.
// Call the variable after [Context.Source] succeeds and before [Context.Close].
// If fn is neither a function nor a non-nil pointer to a function, an [ExposeError]
// will be queued to be returned from [Context.Source].
//
// Example:
//
//	type Person struct {
//	  Name string `luaconf:"name"`
//	}
//
//	greet := func(p *Person) string {
//	  return fmt.Sprintf("Hi %v!", p.Name)
//	}
//
//	c.ExposeFunc("greet", greet)
//
//	// Now you can call `greet({ name = "Some Name" })` from Lua.
func (ctx *Context) ExposeFunc(path string, fn any) {
	reflectVal := reflect.ValueOf(fn)
	if reflect.Indirect(reflectVal).Kind() != reflect.Func {
		ctx.errors.Errors = append(ctx.errors.Errors, newExposeErr(path, fn, ErrKindExpectedFunction, nil))

		return
	}

	var opts *backend.ExposeOptions

	if reflectVal.Kind() == reflect.Pointer {
		opts = &backend.ExposeOptions{Handle: true}
	}

	err := ctx.backend.Expose(path, fn, opts)
	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, backendToExposeErr(path, fn, err))

		return
	}
}

// Source loads configuration from an [io.Reader]. It first exposes all Go objects to Lua and execute, next execute
// scheduled Lua code in the order they were added, then source Lua from `mainFile` and finally reads any changes
// made from Lua and writes them back to Go.
//
// Example:
//
//	// Expose values with Expose* methods.
//	var got int
//
//	c.ExposeVal("result", &got)
//
//	// Schedule Lua code.
//	c.DoString("result = 5")
//
//	// Source configuration.
//	mainFile := strings.NewReader("result = result * 2")
//
//	if err := c.Source(mainFile); err != nil {
//	  // handle errors...
//	}
//
//	// Changes were written back to `got` variable
//	// Now got = 10 =          5 * 2
//	//                         ^   ^
//	// Set by DoString first --|   |-- And then multiplied from mainFile.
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

// SourceFile behaves the same as [Context.Source] but accepts a file path as argument.
//
// It's up to caller to sanitize given file path.
//
// If underlying backend implements [backend.FileSourcer] this method will use it.
func (ctx *Context) SourceFile(mainFilePath string) error {
	var err error

	if fileSourcer, ok := ctx.backend.(backend.FileSourcer); ok {
		err = fileSourcer.SourceFile(mainFilePath)
	} else {
		f, fileErr := os.Open(mainFilePath) //nolint:gosec // sanitization is up to caller.
		if fileErr != nil {
			ctx.errors.Errors = append(ctx.errors.Errors, fmt.Errorf("could not read config file: %w", err))
		} else {
			defer f.Close() //nolint:errcheck

			err = ctx.backend.Source(f)
		}
	}

	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, err)
	}

	if len(ctx.errors.Errors) != 0 {
		return &ctx.errors
	}

	return nil
}

// SourceString behaves the same as [Context.SourceString] but accepts a code string as argument.
//
// If underlying backend implements [backend.StringSourcer] this method will use it.
func (ctx *Context) SourceString(mainFileContent string) error {
	var err error

	if stringSourcer, ok := ctx.backend.(backend.StringSourcer); ok {
		err = stringSourcer.SourceString(mainFileContent)
	} else {
		err = ctx.backend.Source(strings.NewReader(mainFileContent))
	}

	if err != nil {
		ctx.errors.Errors = append(ctx.errors.Errors, err)
	}

	if len(ctx.errors.Errors) != 0 {
		return &ctx.errors
	}

	return nil
}

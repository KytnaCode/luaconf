package backend

import (
	"errors"
	"fmt"
	"io"
	"reflect"

	"github.com/yuin/gopher-lua"
)

var _ exposer = &GopherBackend{}
var _ sourcer = &GopherBackend{}

// GopherBackend is a pure Go [Backend] based on [Gopher Lua].
//
// TODO(docs): improve docs and add examples.
//
// [Gopher Lua]: https://github.com/yuin/gopher-lua
type GopherBackend struct {
	state      *lua.LState
	exposeTree *ExposeTree    // Exposed Go objects.
	handles    map[string]any // Handles are pointers exposed from Go, they should have their values updated after source lua config.
}

// GopherOption is an option for the [GopherBackend].
type GopherOption func(opts *gopherConfig)

// internal configuration struct, used to define [GopherOption].
type gopherConfig struct {
	stdlib bool // Load standard library.
}

// GopherWithStdlib enables or disable the Lua standard library.
//
// TODO: allow enabling or disabling specific module, specially gopher modules that are not part of Lua specification.
func GopherWithStdlib(active bool) GopherOption {
	return func(opts *gopherConfig) {
		opts.stdlib = active
	}
}

// Gopher creates a [GopherBackend] with the given options.
func Gopher(opts ...GopherOption) *GopherBackend {
	conf := &gopherConfig{
		stdlib: true,
	}

	for _, opt := range opts {
		opt(conf)
	}

	L := lua.NewState(lua.Options{
		SkipOpenLibs: !conf.stdlib,
	})

	return &GopherBackend{
		state:      L,
		exposeTree: NewExposeTree(),
		handles:    make(map[string]any),
	}
}

// Close closes backend. Implements [io.Closer].
func (b *GopherBackend) Close() error {
	if !b.state.IsClosed() {
		b.state.Close()
	}

	return nil
}

// Expose exposes a value at the given path. Implements [Backend].
func (b *GopherBackend) Expose(path string, val any, opts *ExposeOptions) error {
	if opts != nil && opts.Handle {
		b.handles[path] = val
	}

	reflectVal := reflect.ValueOf(val)

	p := PathFromString(path)

	return b.exposeTree.SetPath(p, reflectVal, opts)
}

// Source sources a Lua file from an [io.Reader].
func (b *GopherBackend) Source(mainFile io.Reader) error {
	// Notes:
	// * ExposeTree contains all exposed Go objects
	// * The ExposeTree itself is not really an exposed object, its children are called root nodes even if are not ExposeTree root because they
	//   are the values really convert to Lua globals.
	// * Only root nodes are set as Lua globals, nested paths are implemented using Lua tables.

	var errs error

	// 1. For each root note.
	for segment, node := range b.exposeTree.Nodes {
		val, err := b.exposeNode(PathFromString(segment), node) // 2. Create a Lua value (may be a primitive or a table with its children).
		if err != nil {
			errs = errors.Join(errs, err)

			continue
		}

		b.state.SetGlobal(segment, val) // 3. And expose it to Lua.
	}

	if errs != nil {
		return errs
	}

	fileContent, err := io.ReadAll(mainFile)
	if err != nil {
		return fmt.Errorf("could not read main lua file: %w", err)
	}

	// Source file.
	err = b.state.DoString(string(fileContent))
	errs = errors.Join(errs, err)

	// Retrieve configuration values from Lua and write it to handles.
	for rawPath, handle := range b.handles {
		reflectHandle := reflect.ValueOf(handle)

		path := PathFromString(rawPath)

		if len(path) == 0 {
			return fmt.Errorf("an object or variable was exposed at root path: %w", ErrInvalidState)
		}

		rootVal := b.state.GetGlobal(path[0])

		if len(path) == 1 { // Handle is for a root node.
			err = b.setHandle(reflectHandle, rootVal)
			errs = errors.Join(errs, err)

			continue
		}

		// Handle is for a child node.
		child := b.state.GetField(rootVal, path[1])
		if child == nil {
			return fmt.Errorf("expected value at '%s' to be not nil: %w", path[0:2], ErrInvalidExposedType)
		}

		val, err := b.getVal(path[2:], child)
		errs = errors.Join(errs, err)

		err = b.setHandle(reflectHandle, val)
		errs = errors.Join(errs, err)
	}

	return errs
}

func (b *GopherBackend) getVal(path Path, parent lua.LValue) (lua.LValue, error) {
	if len(path) == 0 {
		return parent, nil
	}

	val := b.state.GetField(parent, path[0])

	return b.getVal(path[1:], val)
}

func (b *GopherBackend) exposeNode(path Path, node ExposeNode) (lua.LValue, error) {
	switch n := node.(type) {
	case *ExposeTableNode:
		if n.Value != nil {
			return nil, fmt.Errorf("struct reflection not yet implemented: %w", ErrNotImplemented) // TODO: convert struct fields into exposed objects.
		}

		table := b.state.NewTable()

		for segment, child := range n.Children {
			c, err := b.exposeNode(path[1:], child)
			if err != nil {
				return nil, err
			}

			table.RawSet(lua.LString(segment), c)
		}

		return table, nil
	case *ExposeFunctionNode:
		luaFn, err := b.luaFuncFromGo(n.Value)
		if err != nil {
			return nil, err
		}

		if len(n.Children) == 0 {
			fn := b.state.NewFunction(luaFn)

			return fn, nil
		}

		values := make(map[string]lua.LValue)

		for segment, child := range n.Children {
			c, err := b.exposeNode(path[1:], child)
			if err != nil {
				return nil, err
			}

			values[segment] = c
		}

		metatable := b.state.NewTable()

		b.state.SetField(metatable, "__call", b.state.NewFunction(func(l *lua.LState) int {
			l.Remove(1)

			return luaFn(l)
		}))

		b.state.SetField(metatable, "__index", b.state.NewFunction(func(l *lua.LState) int {
			ud := l.CheckUserData(1)
			key := l.CheckString(2)

			fields, ok := ud.Value.(map[string]lua.LValue)
			if !ok {
				l.ArgError(1, "invalid function table")
			}

			v, ok := fields[key]
			if ok {
				l.Push(v)

				return 1
			}

			if fn := l.GetField(l.GetField(metatable, "__index"), key); fn != nil {
				l.Push(fn)
			} else {
				l.Push(nil)
			}

			return 1
		}))

		b.state.SetField(metatable, "__newindex", b.state.NewFunction(func(l *lua.LState) int {
			ud := l.CheckUserData(1)
			key := l.CheckString(2)
			val := l.Get(3)

			fields, ok := ud.Value.(map[string]lua.LValue)
			if !ok {
				l.ArgError(1, "invalid function table")
			}

			fields[key] = val

			return 0
		}))

		table := b.state.NewUserData()
		table.Value = values
		table.Metatable = metatable

		return table, nil
	case *ExposeValueNode:
		switch n.Value.Kind() {
		case reflect.Bool:
			return lua.LBool(n.Value.Bool()), nil
		case reflect.String:
			return lua.LString(n.Value.String()), nil
		default:
			if IsNumeric(n.Value.Kind()) {
				return lua.LNumber(n.Value.Convert(reflect.TypeFor[float64]()).Float()), nil
			}

			return nil, fmt.Errorf("value of type '%v' not supported: %w", n.Value.Kind(), ErrUnsupportedType)
		}
	default:
		return nil, fmt.Errorf("unsupported type %T: %w", node, ErrUnsupportedType)
	}

}

func (b *GopherBackend) setHandle(handle reflect.Value, luaVal lua.LValue) error {
	handleE := handle.Elem()

	if !handleE.CanSet() {
		// Ensured by user facing API.
		return fmt.Errorf("handle values must be pointers: %w", ErrInvalidState)
	}

	switch v := luaVal.(type) {
	case lua.LBool:
		handleE.Set(reflect.ValueOf(bool(v)))
	case lua.LString:
		handleE.Set(reflect.ValueOf(string(v)))
	case lua.LNumber:
		handleE.Set(reflect.ValueOf(float64(v)).Convert(handleE.Type()))
	case *lua.LTable:
		return fmt.Errorf("struct handles not implemented yet: %w", ErrNotImplemented)
	default:
		return ErrInvalidState
	}

	return nil
}

func (b *GopherBackend) luaFuncFromGo(fn reflect.Value) (lua.LGFunction, error) {
	if fn.Kind() != reflect.Func {
		return nil, fmt.Errorf("expected a Go function got '%v': %w", fn.Kind(), ErrInvalidState)
	}

	fnTyp := fn.Type()

	if fnTyp.IsVariadic() {
		return nil, fmt.Errorf("variadic functions not implemented yet: %w", ErrNotImplemented) // TODO: implement variadics.
	}

	for in := range fnTyp.Ins() {
		if !IsPrimitive(in.Kind()) {
			return nil, fmt.Errorf("not primitive types are not supported for parameter types yet: %w", ErrUnsupportedType)
		}
	}

	for out := range fnTyp.Outs() {
		if !IsPrimitive(out.Kind()) {
			return nil, fmt.Errorf("not primitive types are not supported for return types yet: %w", ErrUnsupportedType)
		}
	}

	return func(l *lua.LState) int {
		args := make([]reflect.Value, 0, fn.Type().NumIn())

		for i := range fnTyp.NumIn() {
			arg := fnTyp.In(i)

			switch arg.Kind() {
			case reflect.String:
				args = append(args, reflect.ValueOf(l.ToString(i+1)))
			case reflect.Bool:
				args = append(args, reflect.ValueOf(l.ToBool(i+1)))
			default:
				if IsNumeric(arg.Kind()) {
					args = append(args, reflect.ValueOf(float64(l.ToNumber(i+1))).Convert(arg))
				}

				l.Error(lua.LString(fmt.Sprintf("unsupported type '%v'", arg.Kind())), 2)
			}
		}

		out := fn.Call(args)

		for _, outValue := range out {
			var luaOut lua.LValue

			switch outValue.Kind() {
			case reflect.String:
				luaOut = lua.LString(outValue.String())
			case reflect.Bool:
				luaOut = lua.LBool(outValue.Bool())
			default:
				if IsNumeric(outValue.Kind()) {
					luaOut = lua.LNumber(outValue.Convert(reflect.TypeFor[float64]()).Float())

					break
				}

				l.Error(lua.LString(fmt.Sprintf("unsupported type '%v'", outValue.Kind())), 2)
			}

			l.Push(luaOut)
		}

		return fn.Type().NumOut()
	}, nil
}

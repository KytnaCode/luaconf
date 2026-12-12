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

// Expose exposes a value at the given path. Implements [Backend].
func (b *GopherBackend) Expose(path string, val any, opts *ExposeOptions) error {
	if opts.Handle {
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
		val, err := b.exposeNode(node) // 2. Create a Lua value (may be a primitive or a table with its children).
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

		rootTable, ok := rootVal.(*lua.LTable)
		if !ok {
			return fmt.Errorf("expected value at '%s' to be a table: %w", path, ErrInvalidExposedType)
		}

		child := rootTable.RawGetString(path[1])

		val, err := b.getVal(path[1:], child)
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

	parentTable, ok := parent.(*lua.LTable)
	if !ok {
		return nil, fmt.Errorf("expected value at '%s' to be a table: %w", path, ErrInvalidExposedType)
	}

	val := parentTable.RawGetString(path[0])

	return b.getVal(path[1:], val)
}

func (b *GopherBackend) exposeNode(node ExposeNode) (lua.LValue, error) {
	switch n := node.(type) {
	case *ExposeTableNode:
		if n.Value != nil {
			panic("struct reflection not implemented") // TODO: convert struct fields into exposed objects.
		}

		table := b.state.NewTable()

		for _, child := range n.Children {
			c, err := b.exposeNode(child)
			if err != nil {
				return nil, err
			}

			table.Append(c)
		}

		return table, nil
	case *ExposeFunctionNode:
		panic("functions not implemented") // TODO: allow exposing functions.
	case *ExposeValueNode:
		switch n.Value.Kind() {
		case reflect.Int,
			reflect.Int64,
			reflect.Int32,
			reflect.Int16,
			reflect.Int8,
			reflect.Uint,
			reflect.Uint64,
			reflect.Uint32,
			reflect.Uint16,
			reflect.Uint8,
			reflect.Float64,
			reflect.Float32:
			return lua.LNumber(n.Value.Convert(reflect.TypeFor[float64]()).Float()), nil
		case reflect.Bool:
			return lua.LBool(n.Value.Bool()), nil
		case reflect.String:
			return lua.LString(n.Value.String()), nil
		default:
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
		panic("struct handles not implemented")
	default:
		return ErrInvalidState
	}

	return nil
}

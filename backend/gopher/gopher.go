package gopher

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/backend/custom"
	lua "github.com/yuin/gopher-lua"
)

// scheduler preallocated capacity. TODO: choose a sensible default.
const schedulerCap = 0

var (
	// ErrPointerMethodsNotSupported indicates a struct with a non-nil [MethodExposer] has pointer methods.
	ErrPointerMethodsNotSupported = errors.New("pointer receiving methods in non-class tables are not supported")

	// ErrClassNotPathChildren is returned if trying to set by path a value that would be a descendant of a class.
	ErrClassNotPathChildren = errors.New("classes cannot have children set by path")

	// ErrStaticMustBeAStruct is returned when a class's static object is not of type struct.
	ErrStaticMustBeAStruct = errors.New("static object must be a struct")
)

// Backend is a pure Go [Backend] based on [Gopher Lua].
//
// TODO(docs): improve docs and add examples.
//
// [Gopher Lua]: https://github.com/yuin/gopher-lua
type Backend struct {
	state      *lua.LState
	exposeTree *custom.ExposeTree // Exposed Go objects.
	scheduler  *custom.Scheduler
	converter  *converter

	// Handles are pointers exposed from Go, they should have their values updated after source Lua config.
	handles map[string]handle
}

type handle struct {
	handle any
	meta   backend.ValueMetadata
}

// Option is an option for the [Backend].
type Option func(opts *config)

// internal configuration struct, used to define [Option].
type config struct {
	stdlib bool // Load standard library.
}

// WithStdlib enables or disable the Lua standard library.
//
// TODO: allow enabling or disabling specific module, specially gopher modules that are not part of Lua specification.
func WithStdlib(active bool) Option {
	return func(opts *config) {
		opts.stdlib = active
	}
}

// New creates a [Backend] with the given options.
func New(opts ...Option) *Backend {
	conf := &config{
		stdlib: true,
	}

	for _, opt := range opts {
		opt(conf)
	}

	L := lua.NewState(lua.Options{
		SkipOpenLibs: !conf.stdlib,
	})

	return &Backend{
		state:      L,
		exposeTree: custom.NewExposeTree(),
		scheduler:  custom.NewScheduler(schedulerCap),
		handles:    make(map[string]handle),
		converter:  newConverter(L, make(map[reflect.Type]struct{})),
	}
}

// Close closes backend. Implements [io.Closer].
func (b *Backend) Close() error {
	if !b.state.IsClosed() {
		b.state.Close()
	}

	return nil
}

// DoString schedules a string of Lua code to be executed before sourcing configuration.
//
// TODO(docs): Improve docs.
func (b *Backend) DoString(luaCode string) error {
	b.scheduler.ScheduleString(luaCode)

	return nil
}

// DoFile schedules a Lua file to be executed before sourcing configuration.
//
// TODO(docs): Improve docs.
func (b *Backend) DoFile(path string) error {
	b.scheduler.ScheduleFile(path)

	return nil
}

// Expose exposes a value at the given path. Implements [Backend].
func (b *Backend) Expose(path string, val any, opts *backend.ExposeOptions) error {
	p := custom.PathFromString(path)

	meta := b.createMeta(p, opts)

	if opts != nil {
		if opts.Handle {
			b.handles[path] = handle{
				handle: val,
				meta:   meta,
			}
		}

		if opts.Static.IsValid() && custom.PointerInnerType(opts.Static.Type()).Kind() != reflect.Struct {
			return ErrStaticMustBeAStruct
		}
	}

	reflectVal := reflect.ValueOf(val)

	// Return early if invalid.
	if err := b.validate(reflectVal); err != nil {
		return err
	}

	if path == "" {
		return nil
	}

	return b.exposeTree.SetPath(p, reflectVal, opts)
}

// Source sources a Lua file from an [io.Reader].
func (b *Backend) Source(mainFile io.Reader) error {
	err := b.expose()
	if err != nil {
		return err
	}

	err = b.executeScheduledCode()
	if err != nil {
		return err
	}

	fileContent, err := io.ReadAll(mainFile)
	if err != nil {
		return fmt.Errorf("could not read main lua file: %w", err)
	}

	// Source file.
	err = b.state.DoString(string(fileContent))
	if err != nil {
		return fmt.Errorf("could not source Lua config: %w", err)
	}

	err = b.writeChangesBack()
	if err != nil {
		return err
	}

	return nil
}

// SourceFile sources a Lua file from a path. Implements [backend.FileSourcer].
func (b *Backend) SourceFile(mainFilePath string) error {
	err := b.expose()
	if err != nil {
		return err
	}

	err = b.executeScheduledCode()
	if err != nil {
		return err
	}

	// Source file.
	err = b.state.DoFile(mainFilePath)
	if err != nil {
		return fmt.Errorf("could not source Lua config: %w", err)
	}

	err = b.writeChangesBack()
	if err != nil {
		return err
	}

	return nil
}

// SourceString sources configuration from a Lua code string. Implements [backend.StringSourcer].
func (b *Backend) SourceString(mainFileContent string) error {
	err := b.expose()
	if err != nil {
		return err
	}

	err = b.executeScheduledCode()
	if err != nil {
		return err
	}

	// Source file.
	err = b.state.DoString(mainFileContent)
	if err != nil {
		return fmt.Errorf("could not source Lua config: %w", err)
	}

	err = b.writeChangesBack()
	if err != nil {
		return err
	}

	return nil
}

func (b *Backend) expose() error {
	// Notes:
	// * ExposeTree contains all exposed Go objects
	// * The ExposeTree itself is not really an exposed object, its children are called root nodes even if are not
	//   ExposeTree root because they are the values really convert to Lua globals.
	// * Only root nodes are set as Lua globals, nested paths are implemented using Lua tables.
	var errs error

	// 1. For each root note.
	for segment, node := range b.exposeTree.Nodes {
		// 2. Create a Lua value (maybe a primitive or a table with its children).
		val, err := b.exposeNode(custom.PathFromString(segment), node)
		if err != nil {
			errs = errors.Join(errs, err)

			continue
		}

		b.state.SetGlobal(segment, val) // 3. And expose it to Lua.
	}

	if errs != nil {
		return fmt.Errorf("errors while exposing Go code: %w", errs)
	}

	return nil
}

func (b *Backend) executeScheduledCode() error {
	var errs error

	for _, task := range b.scheduler.Tasks {
		switch t := task.(type) {
		case custom.LuaTaskString:
			errs = errors.Join(errs, b.state.DoString(string(t)))
		case custom.LuaTaskFile:
			errs = errors.Join(errs, b.state.DoFile(string(t)))
		default:
			errs = errors.Join(
				errs,
				fmt.Errorf("a task of a not supported kind '%v' was scheduled: %w", t.Kind(), backend.ErrInvalidState),
			)
		}
	}

	if errs != nil {
		return fmt.Errorf("errors executed scheduled lua code: %w", errs)
	}

	return nil
}

func (b *Backend) writeChangesBack() error {
	var errs error

	if returnHandle, ok := b.handles[""]; ok {
		luaGot := b.state.Get(1)

		handleVal := reflect.ValueOf(returnHandle.handle)

		errs = errors.Join(errs, b.setHandle(handleVal, luaGot, returnHandle.meta))
	}

	// Retrieve configuration values from Lua and write it to handles.
	for rawPath, handle := range b.handles {
		reflectHandle := reflect.ValueOf(handle.handle)

		path := custom.PathFromString(rawPath)

		if len(path) == 0 {
			continue
		}

		rootVal := b.state.GetGlobal(path[0])

		if len(path) == 1 { // Handle is for a root node.
			err := b.setHandle(reflectHandle, rootVal, handle.meta)
			errs = errors.Join(errs, err)

			continue
		}

		// Handle is for a child node.
		child := b.state.GetField(rootVal, path[1])
		if child == nil {
			return fmt.Errorf("expected value at '%s' to be not nil: %w", path[0:2], backend.ErrInvalidExposedType)
		}

		val, err := b.getVal(path[2:], child)
		errs = errors.Join(errs, err)

		err = b.setHandle(reflectHandle, val, handle.meta)
		errs = errors.Join(errs, err)
	}

	return errs
}

func (b *Backend) validateStruct(val reflect.Value) error {
	for field := range val.Fields() {
		if !field.IsExported() {
			continue
		}

		_, _, err := custom.ReadTag(field)
		if err != nil {
			return err
		}
	}

	return nil
}

// validation is useful to be able to return errors early in `Expose` calls together its path and value instead of
// let them raise on `Source` call.
func (b *Backend) validate(val reflect.Value) error {
	val = custom.PointerInnerValue(val)

	switch val.Kind() {
	case reflect.Struct:
		return b.validateStruct(val)
	default:
		return nil
	}
}

func (b *Backend) getVal(path custom.Path, parent lua.LValue) (lua.LValue, error) {
	if len(path) == 0 {
		return parent, nil
	}

	val := b.state.GetField(parent, path[0])

	return b.getVal(path[1:], val)
}

func (b *Backend) createMeta(path custom.Path, opts *backend.ExposeOptions) backend.ValueMetadata {
	var (
		methExposer         backend.MethodExposer
		staticMethods       reflect.Value
		staticMethodExposer backend.MethodExposer
	)

	if opts != nil {
		methExposer = opts.MethodExposer
		staticMethods = opts.Static
		staticMethodExposer = opts.StaticMethodExposer
	} else {
		staticMethods = reflect.Zero(reflect.TypeFor[struct{}]())
	}

	meta := backend.ValueMetadata{
		MethodExposer:       methExposer,
		Depth:               len(path),
		StaticMethods:       staticMethods,
		StaticMethodExposer: staticMethodExposer,
	}

	return meta
}

func (b *Backend) exposeNode(path custom.Path, node custom.ExposeNode) (lua.LValue, error) {
	switch n := node.(type) {
	case *custom.ExposeTableNode:
		var table *lua.LTable

		meta := b.createMeta(path, n.Options)

		if n.Value != nil { // If table has a value
			val := custom.PointerInnerValue(*n.Value)

			if val.Kind() == reflect.Struct {
				if n.Options != nil && n.Options.AsClass { // And it should be converted to a class
					if len(n.Children) != 0 { // It cannot have children set by path.
						return nil, ErrClassNotPathChildren
					}

					meta.Class = true

					return b.converter.structToLuaClass(*n.Value, meta)
				}

				// Not a class, convert into a plain table.
				var err error

				table, err = b.converter.structToLuaTable(*n.Value, meta)
				if err != nil {
					return nil, err
				}
			}

			if val.Kind() == reflect.Map {
				var err error

				table, err = b.converter.mapToLua(val, meta)
				if err != nil {
					return nil, err
				}
			}
		}

		if table == nil {
			table = b.state.NewTable()
		}

		meta.Depth++
		meta.Class = false

		// Children may override struct fields.
		for segment, child := range n.Children {
			childPath := path

			if strSegment, ok := segment.(string); ok {
				childPath = slices.Clone(path)
				childPath = append(childPath, strSegment)
			}

			c, err := b.exposeNode(childPath, child)
			if err != nil {
				return nil, err
			}

			key, err := b.converter.toLua(reflect.ValueOf(segment), meta)
			if err != nil {
				return nil, err
			}

			table.RawSet(key, c)
		}

		return table, nil
	case *custom.ExposeFunctionNode:
		meta := b.createMeta(path, n.Options)

		luaFn, err := b.converter.toLuaFunc(n.Value, meta)
		if err != nil {
			return nil, err
		}

		if len(n.Children) == 0 {
			fn := b.state.NewFunction(luaFn)

			return fn, nil
		}

		values := make(map[any]lua.LValue)

		meta.Depth++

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

			fields, ok := ud.Value.(map[any]lua.LValue)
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

			fields, ok := ud.Value.(map[any]lua.LValue)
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
	case *custom.ExposeValueNode:
		var methExposer backend.MethodExposer

		if n.Options != nil {
			methExposer = n.Options.MethodExposer
		}

		meta := backend.ValueMetadata{
			MethodExposer: methExposer,
			Depth:         len(path),
		}

		return b.converter.toLua(n.Value, meta)
	default:
		return nil, fmt.Errorf("unsupported type %T: %w", node, backend.ErrUnsupportedType)
	}
}

func (b *Backend) setHandle(handle reflect.Value, luaVal lua.LValue, meta backend.ValueMetadata) error {
	handleE := handle.Elem()

	if !handleE.CanSet() {
		// Ensured by user facing API.
		return fmt.Errorf("handle values must be pointers: %w", backend.ErrInvalidState)
	}

	val, err := b.converter.toGo(luaVal, handleE.Type(), meta)
	if err != nil {
		return err
	}

	handleE.Set(val)

	return nil
}

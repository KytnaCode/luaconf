package backend

import (
	"errors"
	"fmt"
	"io"
	"reflect"

	"github.com/kytnacode/luaconf/internal/caseconv"
	"github.com/yuin/gopher-lua"
)

var (
	// ErrLuaFunctionToGoConversion is returned if trying to convert a Lua function to a Go function.
	ErrLuaFunctionToGoConversion = errors.New("could not convert a Lua function into a Go one")

	// ErrPointerMethodsNotSupported indicates a struct with a non-nil [MethodExposer] has pointer methods.
	ErrPointerMethodsNotSupported = errors.New("pointer receiving methods in non-class tables are not supported")

	// ErrClassNotPathChildren is returned if trying to set by path a value that would be a descendant of a class.
	ErrClassNotPathChildren = errors.New("classes cannot have children set by path")
)

var (
	_ exposer = &GopherBackend{}
	_ sourcer = &GopherBackend{}
)

// GopherBackend is a pure Go [Backend] based on [Gopher Lua].
//
// TODO(docs): improve docs and add examples.
//
// [Gopher Lua]: https://github.com/yuin/gopher-lua
type GopherBackend struct {
	state      *lua.LState
	exposeTree *ExposeTree // Exposed Go objects.
	luaTasks   []string    // Scheduled lua code.
	counter    uint
	classes    map[reflect.Type]struct{}

	// Handles are pointers exposed from Go, they should have their values updated after source Lua config.
	handles map[string]any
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
		luaTasks:   make([]string, 0, 4),
		classes:    make(map[reflect.Type]struct{}),
	}
}

// Close closes backend. Implements [io.Closer].
func (b *GopherBackend) Close() error {
	if !b.state.IsClosed() {
		b.state.Close()
	}

	return nil
}

// DoString schedules a string of Lua code to be executed before sourcing configuration.
//
// TODO(docs): Improve docs.
func (b *GopherBackend) DoString(luaCode string) error {
	b.luaTasks = append(b.luaTasks, luaCode)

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
	// * The ExposeTree itself is not really an exposed object, its children are called root nodes even if are not
	//   ExposeTree root because they are the values really convert to Lua globals.
	// * Only root nodes are set as Lua globals, nested paths are implemented using Lua tables.
	var errs error

	// 1. For each root note.
	for segment, node := range b.exposeTree.Nodes {
		// 2. Create a Lua value (maybe a primitive or a table with its children).
		val, err := b.exposeNode(PathFromString(segment), node)
		if err != nil {
			errs = errors.Join(errs, err)

			continue
		}

		b.state.SetGlobal(segment, val) // 3. And expose it to Lua.
	}

	if errs != nil {
		return fmt.Errorf("errors while exposing Go code: %w", errs)
	}

	for _, task := range b.luaTasks {
		errs = errors.Join(errs, b.state.DoString(task))
	}

	if errs != nil {
		return fmt.Errorf("errors executed scheduled lua code: %w", errs)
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
		var table *lua.LTable

		var (
			methExposer   MethodExposer
			staticMethods map[string]reflect.Value
		)

		if n.Options != nil {
			methExposer = n.Options.MethodExposer
			staticMethods = n.Options.StaticMethods
		} else {
			staticMethods = make(map[string]reflect.Value)
		}

		meta := ValueMetadata{
			MethodExposer: methExposer,
			Depth:         len(path),
			StaticMethods: staticMethods,
		}

		if n.Value != nil && n.Value.Kind() == reflect.Struct { // If table has a value
			for n.Value.Kind() == reflect.Pointer {
				if n.Value.IsNil() {
					n.Value.Set(reflect.New(n.Value.Type().Elem()))
				}

				*n.Value = n.Value.Elem()
			}

			if n.Options != nil && n.Options.AsClass { // And it should be converted to a class
				if len(n.Children) != 0 { // It cannot have children set by path.
					return nil, ErrClassNotPathChildren
				}

				meta.Class = true

				return b.structToLuaClass(*n.Value, meta)
			}

			// Not a class, convert into a plain table.
			var err error

			table, err = b.structToPlainTable(*n.Value, meta)
			if err != nil {
				return nil, err
			}
		}

		if table == nil {
			table = b.state.NewTable()
		}

		meta.Depth++
		meta.Class = false

		// Children may override struct fields.
		for segment, child := range n.Children {
			c, err := b.exposeNode(path[1:], child)
			if err != nil {
				return nil, err
			}

			key, err := b.goToLua(reflect.ValueOf(segment), meta)
			if err != nil {
				return nil, err
			}

			table.RawSet(key, c)
		}

		return table, nil
	case *ExposeFunctionNode:
		var methExposer MethodExposer
		if n.Options != nil {
			methExposer = n.Options.MethodExposer
		}

		meta := ValueMetadata{
			MethodExposer: methExposer,
			Depth:         len(path),
		}

		luaFn, err := b.luaFuncFromGo(nil, n.Value, meta)
		if err != nil {
			return nil, err
		}

		if len(n.Children) == 0 {
			fn := b.state.NewFunction(luaFn)

			return fn, nil
		}

		values := make(map[any]lua.LValue)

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
	case *ExposeValueNode:
		var methExposer MethodExposer

		if n.Options != nil {
			methExposer = n.Options.MethodExposer
		}

		meta := ValueMetadata{
			MethodExposer: methExposer,
			Depth:         len(path),
		}

		return b.goToLua(n.Value, meta)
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

	val, err := b.luaToValue(luaVal, handleE.Type())
	if err != nil {
		return err
	}

	handleE.Set(val)

	return nil
}

func (b *GopherBackend) luaFuncFromGo(
	recv *reflect.Value,
	fn reflect.Value,
	meta ValueMetadata,
) (lua.LGFunction, error) {
	if fn.Kind() != reflect.Func {
		return nil, fmt.Errorf("expected a Go function got '%v': %w", fn.Kind(), ErrInvalidState)
	}

	fnTyp := fn.Type()

	// Improve function checks to prevent runtime errors.

	return func(l *lua.LState) int {
		args := make([]reflect.Value, 0, fn.Type().NumIn()+1)

		if recv != nil {
			args = append(args, *recv)
		}

		argsNum := fnTyp.NumIn()
		if recv != nil {
			argsNum--
		}

		for i := range l.GetTop() {
			inArg := i

			if recv != nil {
				inArg++
			}

			var arg reflect.Type

			if inArg > fnTyp.NumIn()-1 && !fnTyp.IsVariadic() {
				l.ArgError(inArg+1, fmt.Sprintf("unexpected argument, function expects %v arguments", argsNum))
			}

			// If we are in the variadic part.
			if fnTyp.IsVariadic() && inArg >= fnTyp.NumIn()-1 {
				inArg = fnTyp.NumIn() - 1

				arg = fnTyp.In(inArg).Elem()
			} else {
				arg = fnTyp.In(inArg)
			}

			argPtr := reflect.New(arg)
			argE := argPtr.Elem()

			for argE.Kind() == reflect.Pointer {
				if argE.IsNil() {
					argE.Set(reflect.New(argE.Type().Elem()))
				}

				argE = argE.Elem()
			}

			argVal, err := b.luaToValue(l.Get(i+1), arg)
			if err != nil {
				l.Error(lua.LString(fmt.Sprintf("could not call function: %v", err)), 2) // TODO: Improve error handling.
			}

			argE.Set(argVal)

			args = append(args, argPtr.Elem())
		}

		out := fn.Call(args)

		meta.Depth++

		for _, outValue := range out {
			outTyp := outValue.Type()

			for outTyp.Kind() == reflect.Pointer {
				outTyp = outTyp.Elem()
			}

			_, class := b.classes[outTyp]

			meta.Class = class

			luaOut, err := b.goToLua(outValue, meta)
			if err != nil {
				l.Error(lua.LString(fmt.Sprintf("could not call function: %v", err)), 2) // TODO: Improve error handling.
			}

			l.Push(luaOut)
		}

		return fn.Type().NumOut()
	}, nil
}

func (b *GopherBackend) goToLua(val reflect.Value, meta ValueMetadata) (lua.LValue, error) {
	meta.Depth++

	switch val.Kind() {
	case reflect.String:
		return lua.LString(val.String()), nil
	case reflect.Bool:
		return lua.LBool(val.Bool()), nil
	case reflect.Slice:
		return b.sliceToLua(val, meta)
	case reflect.Map:
		return b.mapToLua(val, meta)
	case reflect.Struct:
		return b.structToLua(val, meta)
	case reflect.Func:
		luaFn, err := b.luaFuncFromGo(nil, val, meta)
		if err != nil {
			return nil, err
		}

		return b.state.NewFunction(luaFn), nil
	case reflect.Interface:
		if val.IsNil() {
			return lua.LNil, nil
		}

		return b.goToLua(val.Elem(), meta)
	case reflect.Pointer:
		if val.IsNil() {
			val.Set(reflect.New(val.Type().Elem()))
		}

		return b.goToLua(val.Elem(), meta)
	default:
		if IsNumeric(val.Kind()) {
			return lua.LNumber(val.Convert(reflect.TypeFor[float64]()).Float()), nil
		}

		return nil, fmt.Errorf("unsupported Go type '%v': %w", val.Kind(), ErrUnsupportedType)
	}
}

func (b *GopherBackend) luaToValue(luaVal lua.LValue, typ reflect.Type) (reflect.Value, error) {
	got := reflect.New(typ)
	elemTyp := got.Type().Elem()

	for elemTyp.Kind() == reflect.Pointer {
		elemTyp = elemTyp.Elem()
	}

	gotE := got.Elem()

	for gotE.Kind() == reflect.Pointer {
		gotE.Set(reflect.New(gotE.Type().Elem()))
		gotE = gotE.Elem()
	}

	type fieldData struct {
		Field reflect.StructField
		Omit  FieldTagOmit
	}

	switch v := luaVal.(type) {
	case lua.LBool:
		gotE.Set(reflect.ValueOf(bool(v)))
	case lua.LString:
		gotE.Set(reflect.ValueOf(string(v)))
	case lua.LNumber:
		gotE.Set(reflect.ValueOf(float64(v)).Convert(gotE.Type()))
	case *lua.LFunction:
		return reflect.Value{}, ErrLuaFunctionToGoConversion
	case *lua.LUserData:
		udValue := reflect.ValueOf(v.Value)

		for udValue.Kind() == reflect.Pointer {
			if udValue.IsNil() {
				udValue.Set(reflect.New(udValue.Type().Elem()))
			}

			udValue = udValue.Elem()
		}

		for field, value := range udValue.Fields() {
			if !field.IsExported() {
				continue
			}

			name, omit, _, err := ReadTag(field)
			if err != nil {
				return reflect.Value{}, err
			}

			if name == "" {
				continue
			}

			if omit == OmitEmpty && IsEmpty(value) {
				continue
			}

			if omit == OmitZero && value.IsZero() {
				continue
			}

			fieldHandle := gotE.FieldByName(field.Name)

			for fieldHandle.Kind() == reflect.Pointer {
				if fieldHandle.IsNil() {
					fieldHandle.Set(reflect.New(field.Type.Elem()))
				}

				fieldHandle = fieldHandle.Elem()
			}

			fieldHandle.Set(value)
		}
	case *lua.LTable:
		switch gotE.Kind() {
		case reflect.Struct:
			fieldNames := make(map[string]fieldData, gotE.NumField())

			for i := range gotE.NumField() {
				field := gotE.Type().Field(i)

				if !field.IsExported() {
					continue
				}

				name, omit, _, err := ReadTag(field) // TODO: handle static.
				if err != nil {
					return reflect.Value{}, err
				}

				if name == "" {
					continue
				}

				fieldNames[name] = fieldData{
					Omit:  omit,
					Field: field,
				}
			}

			var finalErr error

			v.ForEach(func(l1, l2 lua.LValue) {
				key, ok := l1.(lua.LString)
				if !ok {
					finalErr = fmt.Errorf("struct has non-string keys: %w", ErrInvalidExposedType)

					return
				}

				fieldData, ok := fieldNames[string(key)]
				if !ok {
					// Skip unknown fields.
					return
				}

				value, err := b.luaToValue(l2, fieldData.Field.Type)
				if errors.Is(err, ErrLuaFunctionToGoConversion) {
					return
				}

				if err != nil {
					finalErr = err

					return
				}

				if fieldData.Omit == OmitEmpty && IsEmpty(value) {
					return
				}

				if fieldData.Omit == OmitZero && value.IsZero() {
					return
				}

				fieldHandle := gotE.FieldByName(fieldData.Field.Name)

				for fieldHandle.Kind() == reflect.Pointer {
					if fieldHandle.IsNil() {
						fieldHandle.Set(reflect.New(fieldData.Field.Type.Elem()))
					}

					fieldHandle = fieldHandle.Elem()
				}

				fieldHandle.Set(value)
			})

			if finalErr != nil {
				return reflect.Value{}, finalErr
			}
		case reflect.Slice:
			got := reflect.MakeSlice(gotE.Type(), v.Len(), v.Len())

			last := 0

			var err error

			v.ForEach(func(l1, l2 lua.LValue) {
				// Indexes must be consecutive integers.
				index, ok := l1.(lua.LNumber)
				if !ok {
					err = fmt.Errorf("slice has not integer keys: %w", ErrInvalidExposedType)

					return
				}

				// Lua is 1-based indexed.
				if last != int(index)-1 {
					err = fmt.Errorf("slice has not consecutive keys, use map instead: %w", ErrInvalidExposedType)

					return
				}

				elem := got.Index(last)

				last++

				// Resolve pointers.
				for elem.Kind() == reflect.Pointer {
					// Avoid nil pointers.
					elem.Set(reflect.New(elem.Type().Elem()))
					elem = elem.Elem()
				}

				var elemValue reflect.Value

				elemValue, err = b.luaToValue(l2, gotE.Type().Elem())
				if err != nil {
					return
				}

				elem.Set(elemValue)
			})

			if err != nil {
				return reflect.Value{}, err
			}

			gotE.Set(got)
		case reflect.Map, reflect.Interface:
			var mapType reflect.Type
			if gotE.Kind() == reflect.Map {
				mapType = gotE.Type()
			} else {
				mapType = reflect.TypeFor[map[any]any]()
			}

			got := reflect.MakeMapWithSize(mapType, v.Len())

			var err error

			keyType := mapType.Key()

			v.ForEach(func(l1, l2 lua.LValue) {
				// Create an addressable key type, final key will be key.Elem().
				key := reflect.New(keyType)

				// keyE will be the inner primitive value. Deference once as `reflect.New` gave us a new pointer.
				keyE := key.Elem()

				// If key type itself is a pointer, deference it.
				for keyE.Kind() == reflect.Pointer {
					keyE.Set(reflect.New(keyE.Type().Elem())) // Avoid nil pointers.
					keyE = keyE.Elem()
				}

				var gotKey reflect.Value

				// luaToValue returns the inner primitive value.
				gotKey, err = b.luaToValue(l1, keyType)
				if err != nil {
					return
				}

				// Set inner value.
				keyE.Set(gotKey)

				// Create an addressable map element. Final element will be `elem.Elem()`.
				elem := reflect.New(mapType.Elem())

				// elemE will be the inner primitive value. `reflect.New` gave us a new pointer, deference it.
				elemE := elem.Elem()

				// If map element itself is a pointer, deference it.
				for elemE.Kind() == reflect.Pointer {
					elemE.Set(reflect.New(elemE.Type().Elem())) // Avoid nil pointers.
					elemE = elemE.Elem()
				}

				var elemValue reflect.Value

				elemValue, err = b.luaToValue(l2, mapType.Elem())
				if err != nil {
					return
				}

				// Set inner value.
				elemE.Set(elemValue)

				finalKey := key

				if IsHashable(finalKey.Elem()) {
					finalKey = finalKey.Elem()
				}

				// Set map element, note key and elem are pointers to final values, we're using `key.Elem` and `elem.Elem`
				// instead of `keyE` and `elemE` as `keyE` and `elemE` deference pointers recursively to get a primitive
				// value, `key.Elem` and `elem.Elem` preserve pointer keys and values.
				got.SetMapIndex(finalKey, elem.Elem())
			})

			if err != nil {
				return reflect.Value{}, err
			}

			gotE.Set(got)
		}
	default:
		return reflect.Value{}, ErrInvalidState
	}

	for got.Kind() == reflect.Pointer {
		got = got.Elem()
	}

	return got, nil
}

func (b *GopherBackend) structToLua(val reflect.Value, meta ValueMetadata) (lua.LValue, error) {
	if meta.Class {
		return b.structToLuaClass(val, meta)
	}

	return b.structToPlainTable(val, meta)
}

func (b *GopherBackend) structToLuaClass(val reflect.Value, meta ValueMetadata) (lua.LValue, error) {
	res := b.state.NewUserData()

	classValue := val.Addr()

	typeName := val.Type().Name()

	if typeName == "" {
		typeName = fmt.Sprintf("AnonymousClass%v", b.counter)
		b.counter++
	}

	mt := b.state.NewTypeMetatable(typeName)
	b.state.SetGlobal(typeName, mt)

	meta.Depth++
	meta.Class = false

	fieldNames := make(map[string]string, val.NumField())

	for field, value := range val.Fields() {
		if !field.IsExported() {
			continue
		}

		name, omit, static, err := ReadTag(field)
		if err != nil {
			return nil, err
		}

		if name == "" {
			continue
		}

		fieldNames[field.Name] = name

		if omit == OmitEmpty && IsEmpty(value) {
			continue
		}

		if omit == OmitZero && value.IsZero() {
			continue
		}

		luaVal, err := b.goToLua(value, meta)
		if err != nil {
			return nil, err
		}

		if static {
			b.state.SetField(mt, name, luaVal)
		} else {
			_, ok := val.Type().FieldByName(name)
			if ok {
				val.FieldByName(name).Set(value)
			} else {
				res.Env.RawSetString(name, luaVal)
			}
		}
	}

	for name, staticMeth := range meta.StaticMethods {
		luaFn, err := b.luaFuncFromGo(nil, staticMeth, meta)
		if err != nil {
			return nil, err
		}

		b.state.SetField(mt, name, b.state.NewFunction(luaFn))
	}

	res.Value = classValue.Interface()

	if meta.MethodExposer == nil {
		meta.MethodExposer = func(_ *ValueInfo, meth reflect.Method) string {
			if meth.IsExported() {
				return caseconv.Snake(meth.Name)
			}

			return ""
		}
	}

	methods := make(map[string]*lua.LFunction, val.Addr().NumMethod())

	for meth := range val.Addr().Methods() {
		tableKey := meta.MethodExposer(&meta.ValueInfo, meth)
		if tableKey == "" {
			continue
		}

		luaFn, err := b.luaFuncFromGo(&classValue, meth.Func, meta)
		if err != nil {
			return nil, err
		}

		methods[tableKey] = b.state.NewFunction(luaFn)
	}

	staticMethods := make(map[string]*lua.LFunction, len(meta.StaticMethods))

	for name, fn := range meta.StaticMethods {
		luaFn, err := b.luaFuncFromGo(nil, fn, meta)
		if err != nil {
			return nil, err
		}

		staticMethods[name] = b.state.NewFunction(luaFn)
	}

	b.state.SetField(mt, "__index", b.state.NewFunction(func(l *lua.LState) int {
		class := l.CheckUserData(1)
		key := l.CheckString(2)

		udValue := reflect.ValueOf(class.Value)
		if udValue.IsZero() {
			l.Error(lua.LString("invalid user defined type"), 2)
		}

		fieldName := fieldNames[key]

		for udValue.Kind() == reflect.Pointer {
			if udValue.IsNil() {
				udValue.Set(reflect.New(udValue.Type().Elem()))
			}

			udValue = udValue.Elem()
		}

		_, found := udValue.Type().FieldByName(fieldName)
		if found {
			fieldVal := udValue.FieldByName(fieldName)

			luaVal, err := b.goToLua(fieldVal, meta)
			if err != nil {
				l.Error(lua.LString("invalid user-defined type inner value"), 2)
			}

			l.Push(luaVal)

			return 1
		}

		if luaVal := class.Env.RawGetString(key); luaVal != lua.LNil {
			l.Push(luaVal)

			return 1
		}

		if fn, ok := methods[key]; ok {
			l.Push(fn)

			return 1
		}

		if fn, ok := staticMethods[key]; ok {
			l.Push(fn)

			return 1
		}

		l.Push(lua.LNil)

		return 1
	}))

	b.state.SetField(mt, "__newindex", b.state.NewFunction(func(l *lua.LState) int {
		class := l.CheckUserData(1)
		key := l.CheckString(2)
		val := l.Get(3)

		fields, ok := class.Value.(map[string]*lua.LValue)
		if !ok {
			l.Error(lua.LString("invalid user defined type"), 2)
		}

		field, ok := fields[key]
		if ok {
			*field = val
		} else {
			fields[key] = &val
		}

		return 0
	}))

	b.state.SetMetatable(res, b.state.GetTypeMetatable(typeName))

	b.classes[val.Type()] = struct{}{}

	return res, nil
}

// structToLua converts a Go value into a Lua Table. val MUST be of kind `reflect.Struct`.
func (b *GopherBackend) structToPlainTable(val reflect.Value, meta ValueMetadata) (*lua.LTable, error) {
	res := b.state.NewTable()

	meta.Depth++

	for field, value := range val.Fields() {
		if !field.IsExported() {
			continue
		}

		name, omit, _, err := ReadTag(field)
		if err != nil {
			return nil, err
		}

		if name == "" {
			continue
		}

		if omit == OmitEmpty && IsEmpty(value) {
			continue
		}

		if omit == OmitZero && value.IsZero() {
			continue
		}

		luaVal, err := b.goToLua(value, meta)
		if err != nil {
			return nil, err
		}

		res.RawSetString(name, luaVal)
	}

	methExposer := meta.MethodExposer
	if methExposer == nil {
		return res, nil
	}

	if val.Addr().NumMethod()-val.NumMethod() != 0 {
		return nil, fmt.Errorf("struct must not have any pointer method: %w", ErrPointerMethodsNotSupported)
	}

	for meth, fn := range val.Methods() {
		tableKey := methExposer(&meta.ValueInfo, meth)
		if tableKey == "" {
			continue
		}

		luaFn, err := b.luaFuncFromGo(nil, fn, meta)
		if err != nil {
			return nil, err
		}

		res.RawSetString(tableKey, b.state.NewFunction(luaFn))
	}

	return res, nil
}

// mapToLua converts a Go map into a Lua table. val MUST be of kind `reflect.Map`.
func (b *GopherBackend) mapToLua(val reflect.Value, meta ValueMetadata) (*lua.LTable, error) {
	res := b.state.NewTable()

	meta.Depth++

	iter := val.MapRange()
	for iter.Next() {
		key, err := b.goToLua(iter.Key(), meta)
		if err != nil {
			return nil, err
		}

		value, err := b.goToLua(iter.Value(), meta)
		if err != nil {
			return nil, err
		}

		res.RawSet(key, value)
	}

	return res, nil
}

// sliceToLua converts a Go slice into a Lua table. val MUST be of kind `reflect.Slice`.
func (b *GopherBackend) sliceToLua(val reflect.Value, meta ValueMetadata) (*lua.LTable, error) {
	res := b.state.NewTable()

	meta.Depth++

	for i := range val.Len() {
		value := val.Index(i)

		luaVal, err := b.goToLua(value, meta)
		if err != nil {
			return nil, err
		}

		res.RawSetInt(i+1, luaVal)
	}

	return res, nil
}

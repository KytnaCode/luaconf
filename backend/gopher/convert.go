package gopher

import (
	"fmt"
	"reflect"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/backend/custom"
	lua "github.com/yuin/gopher-lua"
)

func newPointer(typ reflect.Type) (ptr, element reflect.Value) {
	ptr = reflect.New(typ)
	element = custom.PointerInnerValue(ptr)

	return ptr, element
}

type converter struct {
	state   *lua.LState
	classes map[reflect.Type]struct{}
	counter uint
}

func newConverter(state *lua.LState, classes map[reflect.Type]struct{}) *converter {
	return &converter{
		state:   state,
		classes: classes,
		counter: 0,
	}
}

type fieldData struct {
	Field reflect.StructField
	Omit  custom.FieldTagOmit
}

func (c *converter) toGo(luaVal lua.LValue, typ reflect.Type, meta backend.ValueMetadata) (reflect.Value, error) {
	outType := custom.PointerInnerType(typ)

	switch v := luaVal.(type) {
	case lua.LBool:
		return reflect.ValueOf(bool(v)), nil
	case lua.LString:
		return reflect.ValueOf(string(v)), nil
	case lua.LNumber:
		return reflect.ValueOf(float64(v)).Convert(outType), nil
	case *lua.LFunction:
		return c.funcToGo(v, outType, meta)
	case *lua.LUserData:
		return c.userdataToGo(v, outType)
	case *lua.LTable:
		return c.tableToGo(v, outType, meta)
	case *lua.LNilType:
		return reflect.Zero(typ), nil
	default:
		return reflect.Value{}, backend.ErrInvalidState
	}
}

func (c *converter) funcToGo(v *lua.LFunction, fnType reflect.Type, meta backend.ValueMetadata) (reflect.Value, error) {
	fn := reflect.MakeFunc(fnType, func(args []reflect.Value) (results []reflect.Value) {
		isErr := fnType.Out(fnType.NumOut() - 1).Implements(reflect.TypeFor[error]())

		gotResults := make([]reflect.Value, fnType.NumOut())

		luaArgs := make([]lua.LValue, 0, len(args))

		for i := range args {
			if fnType.IsVariadic() && i == fnType.NumIn()-1 {
				lastArg := args[len(args)-1]

				for i := range lastArg.Len() {
					goVal := lastArg.Index(i)

					luaVal, err := c.toLua(goVal, meta)
					if err != nil {
						if isErr {
							functionErrorReturn(gotResults, fnType, err)

							return gotResults
						}

						panic(err)
					}

					luaArgs = append(luaArgs, luaVal)
				}

				break
			}

			goVal := args[i]

			luaVal, err := c.toLua(goVal, meta)
			if err != nil {
				if isErr {
					functionErrorReturn(gotResults, fnType, err)

					return gotResults
				}

				panic(err)
			}

			luaArgs = append(luaArgs, luaVal)
		}

		err := c.state.CallByParam(lua.P{
			Fn:      v,
			NRet:    fnType.NumOut(),
			Protect: isErr,
		}, luaArgs...)
		if err != nil {
			functionErrorReturn(gotResults, fnType, fmt.Errorf("could not call Lua function: %w", err))

			return gotResults
		}

		meta.Depth++

		for i := range fnType.NumOut() {
			luaOut := c.state.Get(-i - 1) // Negative 1-index based: -(i+1) = -i-1.

			outType := fnType.Out(i)

			outVal, err := c.toGo(luaOut, outType, meta)
			if err != nil {
				if isErr {
					functionErrorReturn(gotResults, fnType, fmt.Errorf("could not convert Lua output into Go value: %w", err))

					return gotResults
				}

				panic(fmt.Errorf("could not convert Lua output into Go value: %w", err))
			}

			gotResults[i] = outVal
		}

		return gotResults
	})

	return fn, nil
}

func (c *converter) userdataToGo(v *lua.LUserData, typ reflect.Type) (reflect.Value, error) {
	got, gotE := newPointer(typ)

	udValue := custom.PointerInnerValue(reflect.ValueOf(v.Value))

	for field, value := range udValue.Fields() {
		if !field.IsExported() {
			continue
		}

		name, omit, err := custom.ReadTag(field)
		if err != nil {
			return reflect.Value{}, err
		}

		if name == "" {
			continue
		}

		if omit == custom.OmitEmpty && custom.IsEmpty(value) {
			continue
		}

		if omit == custom.OmitZero && value.IsZero() {
			continue
		}

		fieldHandle := custom.PointerInnerValue(gotE.FieldByName(field.Name))

		fieldHandle.Set(value)
	}

	return got.Elem(), nil
}

// typ MUST be a struct.
func (c *converter) tableToGoStruct(
	v *lua.LTable,
	typ reflect.Type,
	meta backend.ValueMetadata,
) (reflect.Value, error) {
	got, gotE := newPointer(typ)

	fieldNames := make(map[string]fieldData, gotE.NumField())

	meta.Depth++

	for i := range gotE.NumField() {
		field := gotE.Type().Field(i)

		if !field.IsExported() {
			continue
		}

		name, omit, err := custom.ReadTag(field) // TODO: handle static.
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
			finalErr = fmt.Errorf("struct has non-string keys: %w", backend.ErrInvalidExposedType)

			return
		}

		fieldData, ok := fieldNames[string(key)]
		if !ok {
			// Skip unknown fields.
			return
		}

		value, err := c.toGo(l2, fieldData.Field.Type, meta)
		if err != nil {
			finalErr = err

			return
		}

		if fieldData.Omit == custom.OmitEmpty && custom.IsEmpty(value) {
			return
		}

		if fieldData.Omit == custom.OmitZero && value.IsZero() {
			return
		}

		fieldHandle := custom.PointerInnerValue(gotE.FieldByName(fieldData.Field.Name))

		fieldHandle.Set(value)
	})

	if finalErr != nil {
		return reflect.Value{}, finalErr
	}

	return got.Elem(), nil
}

// typ MUST be a slice.
func (c *converter) tableToGoSlice(v *lua.LTable, typ reflect.Type, meta backend.ValueMetadata) (reflect.Value, error) {
	got, gotE := newPointer(typ)

	gotE.Set(reflect.MakeSlice(gotE.Type(), v.Len(), v.Len()))

	last := 0

	var err error

	v.ForEach(func(l1, l2 lua.LValue) {
		// Indexes must be consecutive integers.
		index, ok := l1.(lua.LNumber)
		if !ok {
			err = fmt.Errorf("slice has not integer keys: %w", backend.ErrInvalidExposedType)

			return
		}

		// Lua is 1-based indexed.
		if last != int(index)-1 {
			err = fmt.Errorf("slice has not consecutive keys, use map instead: %w", backend.ErrInvalidExposedType)

			return
		}

		elem := custom.PointerInnerValue(gotE.Index(last))

		last++

		var elemValue reflect.Value

		elemValue, err = c.toGo(l2, gotE.Type().Elem(), meta)
		if err != nil {
			return
		}

		elem.Set(elemValue)
	})

	if err != nil {
		return reflect.Value{}, err
	}

	return got.Elem(), nil
}

func (c *converter) tableToGoMap(v *lua.LTable, typ reflect.Type, meta backend.ValueMetadata) (reflect.Value, error) {
	typInner := custom.PointerInnerType(typ)

	var mapType reflect.Type
	if typInner.Kind() == reflect.Map {
		mapType = typInner
	} else {
		mapType = reflect.TypeFor[map[any]any]()
	}

	got, gotE := newPointer(mapType)

	gotE.Set(reflect.MakeMapWithSize(mapType, v.Len()))

	var err error

	v.ForEach(func(l1, l2 lua.LValue) {
		// Create an addressable key type, final key will be key.Elem().
		key := reflect.New(mapType.Key())

		// keyE will be the inner primitive value. Deference once as `reflect.New` gave us a new pointer.
		keyE := custom.PointerInnerValue(key.Elem())

		var gotKey reflect.Value

		// luaToValue returns the inner primitive value.
		gotKey, err = c.toGo(l1, mapType.Key(), meta)
		if err != nil {
			return
		}

		// Set inner value.
		keyE.Set(gotKey)

		elem, elemE := newPointer(mapType.Elem())

		var elemValue reflect.Value

		elemValue, err = c.toGo(l2, mapType.Elem(), meta)
		if err != nil {
			return
		}

		// Set inner value.
		elemE.Set(elemValue)

		finalKey := key

		if custom.IsHashable(finalKey.Elem()) {
			finalKey = finalKey.Elem()
		}

		// Set map element, note key and elem are pointers to final values, we're using `key.Elem` and `elem.Elem`
		// instead of `keyE` and `elemE` as `keyE` and `elemE` deference pointers recursively to get a primitive
		// value, `key.Elem` and `elem.Elem` preserve pointer keys and values.
		gotE.SetMapIndex(finalKey, elem.Elem())
	})

	if err != nil {
		return reflect.Value{}, err
	}

	return got.Elem(), nil
}

func (c *converter) tableToGo(v *lua.LTable, typ reflect.Type, meta backend.ValueMetadata) (reflect.Value, error) {
	switch typ.Kind() {
	case reflect.Struct:
		return c.tableToGoStruct(v, typ, meta)
	case reflect.Slice:
		return c.tableToGoSlice(v, typ, meta)
	case reflect.Map, reflect.Interface:
		return c.tableToGoMap(v, typ, meta)
	default:
		return reflect.Value{},
			fmt.Errorf("expected handle to be the type struct, slice, map or any: %w", backend.ErrInvalidState)
	}
}

func (c *converter) toLua(val reflect.Value, meta backend.ValueMetadata) (lua.LValue, error) {
	meta.Depth++

	switch val.Kind() {
	case reflect.String:
		return lua.LString(val.String()), nil
	case reflect.Bool:
		return lua.LBool(val.Bool()), nil
	case reflect.Slice:
		return c.sliceToLua(val, meta)
	case reflect.Map:
		return c.mapToLua(val, meta)
	case reflect.Struct:
		return c.structToLua(val, meta)
	case reflect.Func:
		luaFn, err := c.toLuaFunc(val, meta)
		if err != nil {
			return nil, err
		}

		return c.state.NewFunction(luaFn), nil
	case reflect.Interface:
		if val.IsNil() {
			return lua.LNil, nil
		}

		return c.toLua(val.Elem(), meta)
	case reflect.Pointer:
		if val.IsNil() {
			return lua.LNil, nil
		}

		return c.toLua(val.Elem(), meta)
	default:
		if custom.IsNumeric(val.Kind()) {
			return c.toLuaNumber(val), nil
		}

		return nil, fmt.Errorf("unsupported Go type '%v': %w", val.Kind(), backend.ErrUnsupportedType)
	}
}

// mapToLua converts a Go map into a Lua table. val MUST be of kind `reflect.Map`.
func (c *converter) mapToLua(val reflect.Value, meta backend.ValueMetadata) (*lua.LTable, error) {
	res := c.state.NewTable()

	meta.Depth++

	iter := val.MapRange()
	for iter.Next() {
		key, err := c.toLua(iter.Key(), meta)
		if err != nil {
			return nil, err
		}

		value, err := c.toLua(iter.Value(), meta)
		if err != nil {
			return nil, err
		}

		res.RawSet(key, value)
	}

	return res, nil
}

// sliceToLua converts a Go slice into a Lua table. val MUST be of kind `reflect.Slice`.
func (c *converter) sliceToLua(val reflect.Value, meta backend.ValueMetadata) (*lua.LTable, error) {
	res := c.state.NewTable()

	meta.Depth++

	for i := range val.Len() {
		value := val.Index(i)

		luaVal, err := c.toLua(value, meta)
		if err != nil {
			return nil, err
		}

		res.RawSetInt(i+1, luaVal)
	}

	return res, nil
}

func (c *converter) structToLua(val reflect.Value, meta backend.ValueMetadata) (lua.LValue, error) {
	if meta.Class {
		return c.structToLuaClass(val, meta)
	}

	return c.structToLuaTable(val, meta)
}

func (c *converter) structToLuaClass(val reflect.Value, meta backend.ValueMetadata) (lua.LValue, error) {
	typeName := val.Type().Name()

	if typeName == "" {
		typeName = fmt.Sprintf("AnonymousClass%v", c.counter)
		c.counter++
	}

	res, err := setupLuaClass(c.state, c, typeName, val, meta)
	if err != nil {
		return nil, err
	}

	c.classes[val.Type()] = struct{}{}

	return res, nil
}

// structToLua converts a Go value into a Lua Table. val MUST be of kind `reflect.Struct`.
func (c *converter) structToLuaTable(val reflect.Value, meta backend.ValueMetadata) (*lua.LTable, error) {
	res := c.state.NewTable()

	meta.Depth++

	for field, value := range val.Fields() {
		if !field.IsExported() {
			continue
		}

		name, omit, err := custom.ReadTag(field)
		if err != nil {
			return nil, err
		}

		if name == "" {
			continue
		}

		if omit == custom.OmitEmpty && custom.IsEmpty(value) {
			continue
		}

		if omit == custom.OmitZero && value.IsZero() {
			continue
		}

		luaVal, err := c.toLua(value, meta)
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

		luaFn, err := c.toLuaFunc(fn, meta)
		if err != nil {
			return nil, err
		}

		res.RawSetString(tableKey, c.state.NewFunction(luaFn))
	}

	return res, nil
}

func (c *converter) toLuaFunc(
	fn reflect.Value,
	meta backend.ValueMetadata,
) (lua.LGFunction, error) {
	if fn.Kind() != reflect.Func {
		return nil, fmt.Errorf("expected a Go function got '%v': %w", fn.Kind(), backend.ErrInvalidState)
	}

	fnTyp := fn.Type()

	meta.Depth++

	// Improve function checks to prevent runtime errors.

	return func(l *lua.LState) int {
		args := make([]reflect.Value, 0, fn.Type().NumIn())

		for i := range l.GetTop() {
			inArg := i

			var arg reflect.Type

			if inArg > fnTyp.NumIn()-1 && !fnTyp.IsVariadic() {
				l.ArgError(inArg+1, fmt.Sprintf("unexpected argument, function expects %v arguments", fnTyp.NumIn()))
			}

			// If we are in the variadic part.
			if fnTyp.IsVariadic() && inArg >= fnTyp.NumIn()-1 {
				inArg = fnTyp.NumIn() - 1

				arg = fnTyp.In(inArg).Elem()
			} else {
				arg = fnTyp.In(inArg)
			}

			argPtr := reflect.New(arg)

			argVal, err := c.toGo(l.Get(i+1), arg, meta)
			if err != nil {
				l.Error(lua.LString(fmt.Sprintf("could not call function: %v", err)), 2) // TODO: Improve error handling.
			}

			getOrNil(argPtr.Elem(), argVal)

			args = append(args, argPtr.Elem())
		}

		out := fn.Call(args)

		for _, outValue := range out {
			outTyp := custom.PointerInnerType(outValue.Type())

			_, class := c.classes[outTyp]

			meta.Class = class

			outPtr := reflect.New(outValue.Type())

			getOrNil(outPtr.Elem(), outValue)

			luaOut, err := c.toLua(outPtr.Elem(), meta)
			if err != nil {
				l.Error(lua.LString(fmt.Sprintf("could not call function: %v", err)), 2) // TODO: Improve error handling.
			}

			l.Push(luaOut)
		}

		return fn.Type().NumOut()
	}, nil
}

// TODO: add panic warning.
func (c *converter) toLuaNumber(val reflect.Value) lua.LNumber {
	return lua.LNumber(val.Convert(reflect.TypeFor[float64]()).Float())
}

// getOrNil takes a tries to get the innermost value of a value (the first value for its `Kind` it's not `Pointer` or
// `Interface`), if it founds a nil value sets gotPtr to a nil pointer of the type of the argument, for non-nil values
// it sets the innermost value of gotPtr to the got value.
func getOrNil(gotPtr, raw reflect.Value) {
	for {
		switch raw.Kind() {
		case reflect.Pointer, reflect.Interface:
			if raw.IsNil() {
				gotPtr.Set(raw)

				return
			}

			raw = raw.Elem()
		default:
			gotE := custom.PointerInnerValue(gotPtr)

			gotE.Set(raw)

			return
		}
	}
}

func functionErrorReturn(outs []reflect.Value, fnType reflect.Type, err error) {
	for i := range fnType.NumOut() - 1 {
		outType := fnType.Out(i)

		outs[i] = reflect.Zero(outType)
	}

	outs[fnType.NumOut()-1] = reflect.ValueOf(err)
}

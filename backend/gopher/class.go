package gopher

import (
	"errors"
	"reflect"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/backend/custom"
	"github.com/kytnacode/luaconf/internal/caseconv"
	lua "github.com/yuin/gopher-lua"
)

// classDefinition constructs a Lua class from a Go struct.
type classDefinition struct {
	res           *lua.LUserData            // result LUserData.
	c             *converter                // used to convert fields and method parameters and outs.
	state         *lua.LState               // needed to create lua functions and tables.
	value         *reflect.Value            // Go struct.
	mt            *lua.LTable               // class metatable.
	staticMethods map[string]*lua.LFunction // Map of static methods.
	methods       map[string]*lua.LFunction // Map of methods.
	toLuaFields   map[string]string         // Map of field names, field final names indexed by its name in Go struct.
	toGoFields    map[string]string         // Map of field names, Go field names indexed by its final name in Lua table.
	staticFields  map[string]string         // Map of static fields, field final names indexed by its name in Go struct.
	meta          backend.ValueMetadata     // class' meta.
}

func defaultMethodExposer(_ *backend.ValueInfo, meth reflect.Method) string {
	if meth.IsExported() {
		return caseconv.Snake(meth.Name)
	}

	return ""
}

func setupLuaClass(
	state *lua.LState,
	c *converter,
	typeName string,
	val reflect.Value,
	meta backend.ValueMetadata,
) (*lua.LUserData, error) {
	res := c.state.NewUserData()

	res.Value = val.Addr().Interface()

	res.Env = state.NewTable()

	if meta.MethodExposer == nil {
		meta.MethodExposer = defaultMethodExposer
	}

	if meta.StaticMethodExposer == nil {
		meta.StaticMethodExposer = defaultMethodExposer
	}

	mt := c.state.NewTypeMetatable(typeName)
	c.state.SetGlobal(typeName, mt)

	c.state.SetMetatable(res, c.state.GetTypeMetatable(typeName))

	meta.Depth++

	meta.Class = false

	def := &classDefinition{
		res:           res,
		value:         &val,
		staticMethods: nil,
		toLuaFields:   nil,
		meta:          meta,
		state:         state,
		c:             c,
		mt:            mt,
	}

	var errs error

	errs = errors.Join(errs, def.setupFields())
	errs = errors.Join(errs, def.setupStaticFields())
	errs = errors.Join(errs, def.setupMethods())
	errs = errors.Join(errs, def.setupStaticMethods()) //nolint:wsl_v5
	if errs != nil {
		return nil, errs
	}

	def.setMetamethods()

	return def.res, nil
}

func (d *classDefinition) setupFields() error {
	d.toLuaFields = make(map[string]string, d.value.NumField())
	d.toGoFields = make(map[string]string, d.value.NumField())

	for field, value := range d.value.Fields() {
		if !field.IsExported() {
			continue
		}

		name, omit, err := custom.ReadTag(field)
		if err != nil {
			return err
		}

		if name == "" {
			continue
		}

		d.toLuaFields[field.Name] = name
		d.toGoFields[name] = field.Name

		if omit == custom.OmitEmpty && custom.IsEmpty(value) {
			continue
		}

		if omit == custom.OmitZero && value.IsZero() {
			continue
		}

		luaVal, err := d.c.toLua(value, d.meta)
		if err != nil {
			return err
		}

		_, ok := d.value.Type().FieldByName(name)
		if ok {
			d.value.FieldByName(name).Set(value)

			continue
		}

		d.res.Env.RawSetString(name, luaVal)
	}

	return nil
}

func (d *classDefinition) setupStaticFields() error {
	static := custom.PointerInnerValue(d.meta.StaticMethods)
	if !static.IsValid() { // Static struct is nil or invalid.
		return nil
	}

	d.staticFields = make(map[string]string, static.NumField())

	for field, value := range static.Fields() {
		if !field.IsExported() {
			continue
		}

		name, omit, err := custom.ReadTag(field)
		if err != nil {
			return err
		}

		if name == "" {
			continue
		}

		d.staticFields[field.Name] = name

		if omit == custom.OmitEmpty && custom.IsEmpty(value) {
			continue
		}

		if omit == custom.OmitZero && value.IsZero() {
			continue
		}

		luaVal, err := d.c.toLua(value, d.meta)
		if err != nil {
			return err
		}

		_, ok := static.Type().FieldByName(name)
		if ok {
			d.value.FieldByName(name).Set(value)

			continue
		}

		d.mt.RawSetString(name, luaVal)
	}

	return nil
}

func (d *classDefinition) classIndex() lua.LGFunction {
	return func(l *lua.LState) int {
		class := l.CheckUserData(1)
		key := l.CheckString(2)

		fieldName := d.toLuaFields[key]

		udValue := reflect.ValueOf(class.Value)
		if !udValue.IsValid() {
			l.Error(lua.LString("invalid user defined type"), 2)
		}

		udValue = custom.PointerInnerValue(udValue)

		_, found := udValue.Type().FieldByName(fieldName)
		if found {
			fieldVal := udValue.FieldByName(fieldName)

			luaVal, err := d.c.toLua(fieldVal, d.meta)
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

		if fn, ok := d.methods[key]; ok {
			l.Push(fn)

			return 1
		}

		if fn, ok := d.staticMethods[key]; ok {
			l.Push(fn)

			return 1
		}

		l.Push(lua.LNil)

		return 1
	}
}

func (d *classDefinition) classNewIndex() lua.LGFunction {
	return func(l *lua.LState) int {
		class := l.CheckUserData(1)
		key := l.CheckString(2)
		val := l.Get(3)

		fieldName := d.toGoFields[key]

		udValue := reflect.ValueOf(class.Value)
		if !udValue.IsValid() {
			l.Error(lua.LString("invalid user defined type"), 2)
		}

		udValue = custom.PointerInnerValue(udValue)

		_, found := udValue.Type().FieldByName(fieldName)
		if found {
			fieldVal := udValue.FieldByName(fieldName)

			fieldE := custom.PointerInnerValue(fieldVal)

			goVal, err := d.c.toGo(val, fieldE.Type(), d.meta)
			if err != nil {
				l.ArgError(3, "could not convert parse Lua value")
			}

			fieldVal.Set(goVal)

			return 0
		}

		class.Env.RawSetString(key, val)

		return 0
	}
}

func (d *classDefinition) setupStaticMethods() error {
	static := custom.PointerInnerValue(d.meta.StaticMethods)
	if !static.IsValid() { // Static struct is nil or invalid.
		return nil
	}

	if d.meta.StaticMethods.Kind() == reflect.Pointer {
		static = static.Addr() // Preserve pointer receiving methods.
	}

	d.staticMethods = make(map[string]*lua.LFunction, static.NumMethod())

	for meth, fn := range d.meta.StaticMethods.Methods() {
		tableKey := d.meta.MethodExposer(&d.meta.ValueInfo, meth)
		if tableKey == "" {
			continue
		}

		luaFn, err := d.c.toLuaFunc(fn, d.meta)
		if err != nil {
			return err
		}

		d.staticMethods[tableKey] = d.state.NewFunction(luaFn)

		d.state.SetField(d.mt, tableKey, d.state.NewFunction(luaFn))
	}

	return nil
}

func (d *classDefinition) setupMethods() error {
	val := d.value.Addr()

	d.methods = make(map[string]*lua.LFunction, val.NumMethod())

	for meth, fn := range val.Methods() {
		tableKey := d.meta.MethodExposer(&d.meta.ValueInfo, meth)
		if tableKey == "" {
			continue
		}

		luaFn, err := d.c.toLuaFunc(fn, d.meta)
		if err != nil {
			return err
		}

		d.methods[tableKey] = d.state.NewFunction(luaFn)
	}

	return nil
}

func (d *classDefinition) setMetamethods() {
	d.state.SetField(d.mt, "__index", d.state.NewFunction(d.classIndex()))

	d.state.SetField(d.mt, "__newindex", d.state.NewFunction(d.classNewIndex()))
}

# luaconf

> [!NOTE]
> I'm not a native speaker, if you found any grammar error in documentation, examples, this README
> or anywhere else, creating an issue or submitting a PR with a fix is really appreciated.

[![tests](https://github.com/KytnaCode/luaconf/actions/workflows/check.yml/badge.svg)](https://github.com/KytnaCode/luaconf/actions/workflows/check.yml)
[![Go Reference](https://pkg.go.dev/badge/kytnacode/luaconf.svg)](https://pkg.go.dev/kytnacode/luaconf)

<!-- START doctoc generated TOC please keep comment here to allow auto update -->
<!-- DON'T EDIT THIS SECTION, INSTEAD RE-RUN doctoc TO UPDATE -->

- [Introduction](#introduction)
- [Features](#features)
- [Roadmap](#roadmap)
- [Installation](#installation)
- [Usage](#usage)
  - [Exposing Go values](#exposing-go-values)
  - [Exposing Go functions](#exposing-go-functions)
  - [Calling Lua functions from Go](#calling-lua-functions-from-go)
  - [Exposing Go structs as simple tables](#exposing-go-structs-as-simple-tables)
  - [Exposing Go struct as classes](#exposing-go-struct-as-classes)
  - [Error handling](#error-handling)
  - [Lua Module](#lua-module)
  - [More examples](#more-examples)
- [Contributing](#contributing)
- [License](#license)

<!-- END doctoc -->

## Introduction

Implement Lua-based configuration in your Go apps easily, define Lua classes as structs, exposing
any Go function without any special form and expose and bind structs, maps, slices, strings,
booleans, any type of numbers (except `Complex`), in just one line. All as simple as:

```go
package main

import (
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

var luaFile = `
person.name = "Amity Blight"
person.age = 15
`

func main() {
	c := luaconf.New(gopher.New()) // Use gopher-lua backend, you can implement your own.

	var (
		name = "initial name"
		age  int
	)

	// Expose values
	c.ExposeVal("person.name", &name)
	c.ExposeVal("person.age", &age)

	if err := c.Source(strings.NewReader(luaFile)); err != nil {
		// handle error...
	}

	// Now `name` and `age` are populated.

	fmt.Printf("name=%q age=%v\n", name, age)
	// output:
	// name="Amity Blight" age=15
}
```

## Features

- Expose Go values to Lua and read its value back without manual type conversion, interaction with
  Lua state nor boilerplate.
- Expose Go values in deeply nested paths without manually creating verbose struct hierarchies (ex.
  you can expose a value at `my.deeply.nested.value` and `my`, `my.deeply` and `my.deeply.nested`
  tables will be created automatically).
- Define classes and its fields, methods, static fields and methods as normal Go structs.
- Automatically choose between PascalCase, camelCase, snake_case or user defined case for classes
  and tables methods.
- Easily read Lua tables with unknown and multiple key types by exposing a `map[any]typ`.
- Schedule Lua code from strings, files or `io.Readers` for executing before sourcing configuration.

## Roadmap

- [] Allow read fields created from Lua in Go structs.
- If there are some features you would like please submit an issue!

## Installation

This library is a Go module and is built with Go 1.27.4. To add the module as a dependency just run:

```sh
go get github.com/kytnacode/luaconf@latest
```

## Usage

### Exposing Go values

All go primitives (except `complex*` and `chan`) can be exposed as Lua values using
`Context.ExposeVal`, or `Context.ExposeSlice` and `Context.ExposeMap` for slices and maps
respectively. Values passed to those function must be pointers (including `ExposeSlice` which
accepts a `*[]any` and `ExposeMap` with `*map[any]any`).

If the passed pointer is not zero, its value will be used as initial value.

```go
package main

import (
	"io"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

func main() {
	// Load main file as a [io.Reader].
	var mainFile io.Reader

	c := luaconf.New(gopher.New())

	var (
		myInt   int
		mySlice []string
	)

	stringWithVal := "Hello world"
	mapWithVal := map[string]bool{
		"Hello": true,
		"World": false,
	}

	// Errors are not returned until `Source` is called which return an object with all occurred
	// errors, see `Error Handling` section.
	c.ExposeVal("nested.path.my_int", &myInt)
	c.ExposeVal("string_with_val", &stringWithVal)

	// The third argument is only meangful if the given slice or map has structs as elements or keys, for now set it
	// to nil.
	c.ExposeSlice("my_slice", &mySlice, nil)
	c.ExposeMap("map_with_val", &mapWithVal, nil)

	if err := c.Source(mainFile); err != nil {
		// handle errors.
	}

	// Now changes made from Lua are populated in your variables.
}
```

In the example above you exposed values at `nested.path.my_int`, `string_with_val`, `my_slice` and
`map_with_val`, and sourced Lua from a `io.Reader`, suppose that reader is reading from a file with
the following content:

```lua
nested.path.my_int = 42 -- This will set `myInt` variable in Go.

string_with_val = string_with_val .. "!" -- string_with_val arleady has a value, we can append to it.

-- Slices are just Lua's style arrays.
my_slice = {
	"Luz Noceda",
	"Amity Blight",
	"Willow Park",
	"Gus Porter",
	"Hunter",
}

-- We can add a new key to a map while preserving the rest.
map_with_val["HelloAndWorld"] = map_with_val["Hello"] and map_with_val["World"]
```

### Exposing Go functions

Functions can also be exposed to Lua, and them don't need to be in any particular form nor interact
with Lua stack, they are just normal Go functions.

```go
package main

import (
	"io"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

// Just a normal Go function.
func Greet(name string) string {
	return "Hello " + name + "!"
}

// Variadics are supported.
func GreetAll(names ...string) string {
	// returns something like: <greeting> <name1>, <name2>, ... and <nameN>!
	return "Hello " + strings.Join(names[:len(names)-2], ", ") + " and " + names[len(names)-1] + "!"
}

// slices, map, structs and `any` too.
func DoSomething(anyArg any, myMap map[string]struct{}) (results []any) {
	return []any{"something", 42, true}
}

// Pointers are also supported, they will get resolved to its inner value.
func GreetWithPointers(name *string) *string {
	if name == nil {
		return new("Hello stranger!")
	}

	return new("Hello " + *name + "!")
}

func main() {
	// Load main file as a [io.Reader].
	var mainFile io.Reader

	c := luaconf.New(gopher.New())

	counter := 0

	// Functions with side effects can be exposed, but may be annoying to debug, I recommend you to keep globa
	// functions *pure* (without side effects) and use classes for mutating state.
	withSideEffects := func() int {
		counter++

		return counter
	}

	c.ExposeFunc("greet", Greet)
	c.ExposeFunc("greet_all", GreetAll)
	c.ExposeFunc("do_something", DoSomething)
	c.ExposeFunc("greet_with_pointers", GreetWithPointers)
	c.ExposeFunc("with_side_effects", withSideEffects)

	if err := c.Source(mainFile); err != nil {
		panic(err)
	}
}
```

And now from Lua:

```lua
print(greet("Arya")) -- output: Hello Arya!
print(greet_all("Arya", "Sam", "Mich", "Ana")) -- output: Hello Arya, Sam, Mich and Ana!
print(do_something("any", { key = {} })[1]) -- output: something
print(greet_with_pointers(nil)) -- output: Hello stranger!
print(with_side_effects()) -- output: 1
print(with_side_effects()) -- output: 2
```

> [!WARNING]
> Functions with side effects are not recommended as they are error-prone an annoying to debug, I
> would recommend you to use classes if you need mutating state. It's up to you.

### Calling Lua functions from Go

`Context.ExposeFunc` works in both directions. Pass a Go function to let Lua call
it, or pass a pointer to a function variable to call a Lua function from Go:

1. Declare a Go variable with the matching signature, e.g. `var greet func(string) string`.
2. Register the variable with `c.ExposeFunc("greet", &greet)`.
3. Call `c.Source` with a script that defines `greet` at the registered path.
   After it succeeds, call `greet("Ada")` before closing the context.

The [runnable example](luaconf_examples_test.go) defines the greeting in Lua
and reuses it for two names. Run it from the repository root:

```sh
go test . -run '^ExampleContext_ExposeFunc_functionHandle$' -v
```

### Exposing Go structs as simple tables

Go structs can be exposed in two different ways, as tables with `ExposeObj` and as classes with
`ExposeClass` (or `ExposeClassStatic`).

In the former, the struct acts just as a *container* of fields and functions. `ExposeObj` accept a
third argument, a method exposer, it allows choosing which methods are exposed to Lua and their
names, leave nil to expose none.

```go
package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

type Consts struct {
	PI float64 `luaconf:"pi"`
}

// Define your struct as any normal struct.
type MyTable struct {
	// `luaconf` tag allows you to set field name.
	Name string `luaconf:"name"`

	// You can use `omitempty` and `omitzero` as in [encoding/json/v2].
	Age int `json:",omitzero" luaconf:"age,omitzero"`

	// Slices of any type (except channels and complex*) are supported
	Slice []bool `json:",omitempty" luaconf:"slice,omitempty"`

	// Pointers are also supported.
	BigAndResult    *bool `json:",omitzero" luaconf:"big_and_result"`
	FuncFieldResult int   `json:",omitzero" luaconf:"func_field_result"`

	// Unexported fields are never exposed.
	unexported int

	// As in json package you can hide fields with `luaconf:"-"`. If you want your field to be named literally "-" just
	// use `luaconf:"-,"`
	Hidden float64 `json:",omitzero" luaconf:"-"`

	// Nested structs are also translated to tables
	Const *Consts `luaconf:"consts"`

	// Even recursive valus are supported! just remember to use `omitempty` to avoid infinite recursion.
	Recursive *MyTable `json:",omitempty" luaconf:"recursive,omitempty"`

	// Func fields works without problems.
	FuncField func(n int) int `json:"-" luaconf:"func_field"`
}

// As a MethodExposer was set in the `ExposeClass` call, the methods selected by it will be exposed. In this case
// `luaconf.MethodsAll(luaconf.SnakeCase)` was used, so all **exported** methods will be exposed, as we
// passed `luaconf.SnakeCase` to it, method names will be automatically converted to snake_case.
func (t MyTable) BigAnd() bool {
	res := true

	for _, v := range t.Slice {
		res = res && v
	}

	return res
}

func main() {
	// Load main file as a [io.Reader].
	var mainFile io.Reader

	// Create a new context.
	c := luaconf.New(gopher.New())

	// Create a new zero value struct:
	// var got MyTable
	//
	// Or expose it with some initial values:
	got := MyTable{
		Name:      "MyTable",
		Slice:     []bool{true, true, false, true},
		FuncField: func(n int) int { return n * 2 },
	}

	// Expose your table
	c.ExposeObj(
		"my_table", // Path.
		&got,       // Pointer to your table.
		// And then choose a `MethodExposer`:

		// No methods will be exposed.
		// nil

		// All exported methods will be exposed in snake_case.
		luaconf.MethodsAll(luaconf.SnakeCase),

		// Methods matching name will be exposed in PascalCase:
		// luaconf.Methods(luaconf.PascalCase, "BigAnd")

		// All exported methods but the named ones will be exposed in camelCase:
		// luaconf.MethodsSkip(luaconf.CamelCase, "BigAnd")

		// Expose absolute all methods, even unexported. Not recommended.
		// lua.MethodAllEvenUnexportedInternalMethods(luaconf.SnakeCase)
	)

	if err := c.Source(mainFile); err != nil {
		panic(err)
	}

	// Now changes made from Lua are populated into `got`.

	prettyOut, err := json.Marshal(got, jsontext.Multiline(true))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(prettyOut))
	// Output will be something like:
	// {
	//       "Name": "MyTable!!!",  // Modified from Lua.
	//       "Slice": [             // Untouched.
	//               true,
	//               true,
	//               false,
	//               true
	//       ],
	//       "Age": 42,             // Set from Lua.
	//       "BigAndResult": false, // Set from Lua.
	//       "FuncFieldResult": 10, // Set from Lua.
	//       "nested": {            // Set from Lua.
	//          "pi": 3.14
	//       },
	//       "Recursive": {         // Set from Lua.
	//               "Name": "child"
	//       }
	// }

	// Hidden field was not set even if it was assigned from Lua because it has the tag `luaconf:"-"`.
	// unexported fields are not shown my json module, but we can verify it wasn't set.
	if got.unexported != 0 {
		panic(fmt.Sprintf("expected field `unexported` to be 0, got %v", got.unexported))
	}
}
```

From Lua:

```lua
my_table.name = my_table.name .. "!!!" -- Modify initial values.
my_table.age = 42 -- Set values.
my_table.big_and_result = my_table.big_and() -- Call exposed function, converted to snake_case by the MethodExposer.
my_table.func_field_result = my_table.func_field(5) -- Call functions from fields.
my_table.unexported = 40 -- This will have no effect, as unexported fields aren't exposed.
my_table.Hidden = 3.14 -- This will not work either as `Hidden` field is ignored.

-- Nested field are just tables.
my_table.consts = {
	pi = 3.14,
}

-- Recursive ones too.
my_table.recursive = {
	name = "child",
}
```

### Exposing Go struct as classes

```go
package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

// Define a class as a normal go struct.
type Person struct {
	// Classes support the same kind of fields and struct tag options as plain tables, see the example above this.

	// Struct fields will be instance fields.
	Name       string `luaconf:"name"`
	Age        uint   `luaconf:"age"`
	HaveRights bool   `luaconf:"have_rights"`
}

// Classes allow state mutating methods.
func (p *Person) Birthday() {
	p.Age++
}

// To define static fields and methods for a class, create its *static class* its methods and fields will be available
// as static members.
type PersonStatic struct {
	HasRights bool `luaconf:"has_rights"` // `luaconf` tags behaves the same way as in normal structs.
}

// Static classes allow state mutating methods, so can be used as a sort of singleton, but singletons tend to be
// error-prone, I would recommend you to make static methods free of side effects.
func (s *PersonStatic) New(name string, age uint) *Person {
	return &Person{
		Name: name,
		Age:  age,
	}
}

func (s *PersonStatic) DoPersonHaveRights(person *Person) bool {
	return s.HasRights
}

func main() {
	// Load main file as a [io.Reader].
	var mainFile io.Reader

	// Create a new context.
	c := luaconf.New(gopher.New())

	person := Person{}

	personStatic := PersonStatic{
		HasRights: true,
	}

	// Expose it to Lua. Don't forget to pass a pointer to your struct.
	c.ExposeClass(
		"person",
		&person,
		&personStatic,
		luaconf.MethodsAll(luaconf.SnakeCase), // Expose all exported methods in the given case.
	)

	// Source your Lua file.
	err := c.Source(mainFile)
	if err != nil {
		panic(err)
	}

	// Now person data is written in `person`.

	// Pretty print it.
	prettyOut, err := json.Marshal(person, jsontext.Multiline(true))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(prettyOut))
	// output:
	// {
	//   "Name": "Luz Noceda",
	//   "Age": 17,
	//   "HaveRights": true
	// }
}
```

Lua configuration:

```lua
-- Config struct is exposed as `config`.
person = Person.new("Luz Noceda", 15) -- Call a static method from class.

person.have_rights = person:do_person_have_rights() -- Call a static method from an instance.

-- Call instance mutating methods.
person.birthday() -- Now Luz is 16 y/o.
person.birthday() -- And now 17 y/o.
```

> [!WARNING]
> Static methods supports mutating static fields, this may be used as a sort of singleton, but for
> the same reasons stated in functions example, I cannot recommend it. It's up to you.

### Error handling

You surely have noticed that most of `Context` methods, including all `Expose*` methods don't return
errors. For simplifying the API all errors are stored and returned when calling `Source`. You can
handle them like this:

```go
package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

func main() {
	// Load main file as a [io.Reader].
	var mainFile io.Reader

	c := luaconf.New(gopher.New())

	// Expose some values...

	err := c.Source(mainFile)
	if errs, ok := errors.AsType[*luaconf.Errors](err); ok {
		for _, err := range errs.Errors {
			// Most errors are expose errors, they contain information about which object caused the error and why.
			exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
			if ok {
				fmt.Printf(
					"ERROR: kind=%v path=%v value=%v: %v\n",
					exposeErr.Kind,
					exposeErr.Path,
					exposeErr.Value,
					exposeErr.Err,
				)

				continue
			}

			// Errors occurred by executing files or source configuration are not expose errors.
			fmt.Printf("ERROR: %v\n", err)
		}

		return
	}

	if err != nil {
		// Returned error should ALWAYS be of type `luaconf.Errors`, but you may want to handle this case to prevent
		// a possible bug making your program get into a invalid state.
	}
}
```

### Lua Module

Lua modules are files that end with a global scope return statement. You can bind any type of value
to main file's return by exposing it at `luaconf.BindModule` (or just the empty path).

```go
package main

import (
	"io"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

type MyConfig struct {
	Name string `luaconf:"name"`
	Age  uint   `luaconf:"age"`
}

func main() {
	// Read main file from any source.
	var mainFile io.Reader

	c := luaconf.New(gopher.New())
	defer c.Close()

	var got MyConfig

	c.ExposeObj(luaconf.BindModule, &got, nil)

	if err := c.Source(mainFile); err != nil {
		panic(err)
	}

	// Module's return is now written into `got`.
}
```

And the corresponding Lua config:

```lua
return {
	name = "Arya",
	age = 18,
}
```

### More examples

For more usage examples check [examples folder](./examples)

## Contributing

Any help is appreciated, for more information about contributing check
[CONTRIBUTING.md](./CONTRIBUTING.md).

## License

See [LICENSE.txt](./LICENSE.txt)

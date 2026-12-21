package luaconf_test

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

func ExampleContext() {
	c := luaconf.New(gopher.New()) // Use gopher backend.
	defer c.Close()

	// Expose objects
	type MyStruct struct {
		Greet string `luaconf:"greet"`
	}

	var (
		myString string
		mySlice  []int
		myStruct MyStruct
	)

	// luaconf will automatically create parent tables.
	c.ExposeVal("my.cool.path.string", &myString)
	c.ExposeSlice("my.cool.path.slice", &mySlice, nil)
	c.ExposeObj("my.cool.path.struct", &myStruct, nil)

	// Source configuration
	mainFile := strings.NewReader(`
	  my.cool.path.string = "hello world"
	  my.cool.path.slice = { 1, 1, 2, 3, 5, 8, 13 }
	  my.cool.path.struct.greet = "hello again"
	  `)

	// Source configuration.
	if err := c.Source(mainFile); err != nil {
		panic(err)
	}

	fmt.Printf("myString=%q mySlice=%v myStruct.Greet=%q\n", myString, mySlice, myStruct.Greet)
	// output:
	// myString="hello world" mySlice=[1 1 2 3 5 8 13] myStruct.Greet="hello again"
}

func ExampleContext_error_handling() {
	c := luaconf.New(gopher.New()) // Use gopher backend.
	defer c.Close()

	type WithInvalidTag struct {
		Invalid bool `luaconf:"invalid,omitzero,"` // struct should have at most two parts.
	}

	// Exposing a value as a child of a primitive is not supported.
	c.ExposeConst("parent", "strings doesn't")
	c.ExposeConst("parent.child", "support children")

	c.ExposeObj("invalidtag", new(WithInvalidTag), nil) // See `WithInvalidTag` definition above.

	c.ExposeVal("", new("cannot expose values at root path")) // Expose to root path don't make sense.

	// Source configuration
	mainFile := strings.NewReader("") // No-op

	err := c.Source(mainFile)

	// Handle errors
	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok {
		panic(fmt.Sprintf("error must be of type %T, got '%v'", &luaconf.Errors{}, err))
	}

	for _, err := range errs.Errors {
		// Most of the errors are [luaconf.ExposeError]. They contain the path of the value that raised the error, the
		// kind of the error, the value itself and, if any, the underlying backend error.
		if exposeErr, ok := errors.AsType[*luaconf.ExposeError](err); ok {
			fmt.Printf("ERROR: path=%-14s kind=%-20v : %v\n", exposeErr.Path, exposeErr.Kind, exposeErr.Err)

			continue
		}

		// An error on Lua state or when scheduling Lua code execution may not be a [luaconf.ExposeError].
		fmt.Printf("ERROR: kind=other: %v\n", err)
	}

	// output:
	// ERROR: path=parent.child   kind=ErrKindBackendError  : children not supported
	// ERROR: path=               kind=ErrKindNoRootNode    : could not assign a value to root path
}

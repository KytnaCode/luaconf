package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

//go:embed config.lua
var mainFileContent string

type MyConfig struct {
	Name string `luaconf:"name"`
	Age  uint   `luaconf:"age"`

	// For supported field types and more examples of `luaconf` struct tag see `structs` example.
}

func main() {
	// Create context.
	c := luaconf.New(gopher.New())
	defer c.Close()

	const (
		expectedName = "Arya"
		expectedAge  = 18
	)

	// Define handle.
	var got MyConfig
	// got := &MyConfig{ Name: "Mich", Age: 17 } // Initial value is discarded.

	c.ExposeObj("", &got, nil) // Exposing at root path means bind to main file return value.
	// You can bind any type of value to return value.
	// c.ExposeFunc("", &myFunc)
	// c.ExposeClass("", &myClass, &myClassStatic, nil)
	// c.ExposeMap("", &myMap, nil)
	// c.ExposeSlice("", &mySlice, nil)
	// c.ExposeVal("", &myVal)

	// Source main file.
	if err := c.Source(strings.NewReader(mainFileContent)); err != nil {
		panic(err)
	}

	// Now values were written into `got`.
	fmt.Printf("got.name=%v got.age=%v\n", got.Name, got.Age)

	if got.Name != expectedName || got.Age != expectedAge {
		panic(fmt.Sprintf(
			"expected got.name=%v and got.age=%v: got.name=%v and got.age=%v",
			expectedName,
			expectedAge,
			got.Name,
			got.Age,
		))
	}
}

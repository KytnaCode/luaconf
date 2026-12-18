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

func main() {
	mainFile := strings.NewReader(mainFileContent)

	var (
		myInt    int
		myFloat  float64
		myString string
		mySlice  []int
		myMap    map[string]string
	)

	c := luaconf.New(gopher.New())

	c.ExposeVal("vals.my_int", &myInt)
	c.ExposeVal("vals.my_float", &myFloat)
	c.ExposeVal("vals.my_string", &myString)
	c.ExposeSlice("vals.my_slice", &mySlice, nil)
	c.ExposeMap("vals.my_map", &myMap, nil)

	if err := c.Source(mainFile); err != nil {
		panic(err)
	}

	fmt.Printf("myInt: %v\n", myInt)
	fmt.Printf("myFloat: %v\n", myFloat)
	fmt.Printf("myString: %v\n", myString)
	fmt.Printf("mySlice: %v\n", mySlice)
	fmt.Printf("myMap: %v\n", myMap)
}

package main

import (
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

//go:embed config.lua
var mainFileContent string

// This is your configuration struct.
type Person struct {
	// You can define primitive fields.
	Name       string `luaconf:"name"` // And change field names with `luaconf` tag.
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
	// Load Lua file.
	mainFile := strings.NewReader(mainFileContent)

	// Create a new context.
	c := luaconf.New(gopher.New())

	person := Person{}

	personStatic := PersonStatic{
		HasRights: true,
	}

	// Expose it to Lua. Don't forget to pass a pointer to your struct.
	c.ExposeClass("person", &person, &personStatic, luaconf.MethodsAll(luaconf.SnakeCase)) // Expose all exported methods in the given case.

	// Source your Lua file.
	err := c.Source(mainFile)
	if err != nil {
		panic(err)
	}

	// Now person data is written in `person`.

	// Pretty print it.
	formattedConf, err := json.Marshal(person, jsontext.Multiline(true))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(formattedConf))
}

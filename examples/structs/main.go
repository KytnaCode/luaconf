package main

import (
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend"
)

//go:embed config.lua
var mainFileContent string

type Nested struct {
	MyFavoritePrimeNumber int `luaconf:"my_favorite_prime_number"`
}

// This is your configuration struct.
type Config struct {
	// You can define primitive fields.
	Name           string `luaconf:"name"`                              // And change field names with `luaconf` tag.
	Age            uint   `luaconf:"age,omitempty"`                     // omitempty works as in [encoding/json/v2].
	Overage        bool   `luaconf:"overage,omitzero"`                  // omitzero is also supported and also works as in json package.`
	MysterousValue any    `luaconf:"mysterous_value" json:",omitempty"` // Any fields are also supported.

	unexported int // unexported fields are not exposed.

	// Slices and maps are also supported.
	MySlice []string       `luaconf:"my_slice"`
	MyMap   map[any]string `luaconf:"my_map" json:"-"` // Json doesn't support non-string keys, aw.

	// Nested structs are also supported.
	Nested Nested `luaconf:"nested,omitzero" json:",omitzero"`

	// Even recursive ones!
	RecursiveConfig *Config `luaconf:"recursive_config,omitempty" json:",omitempty"` // Remember to declare it as a pointer and add `omitempty`!
}

// You also can expose methods, but only not pointer ones, to allow methods to modify struct's value see `classes` example.
func (c Config) IsOverage(age uint) bool {
	return age >= 18
}

func main() {
	// Load Lua file.
	mainFile := strings.NewReader(mainFileContent)

	// Create a new context.
	c := luaconf.New(backend.Gopher())

	var conf Config

	// Expose it to Lua. Don't forget to pass a pointer to your struct.
	c.ExposeObj("config", &conf, luaconf.MethodsAll) // Use [luaconf.MethodsAll] to expose all exported methods in snake_case.

	// Source your Lua file.
	err := c.Source(mainFile)
	if err != nil {
		panic(err)
	}

	// Now your config is written to `conf`.

	// Pretty print it.
	formattedConf, err := json.Marshal(conf, jsontext.Multiline(true))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(formattedConf))

	fmt.Println("MyMap field:")

	for key, value := range conf.MyMap {
		fmt.Printf("\t%T(%v): %v\n", key, key, value)
	}
}

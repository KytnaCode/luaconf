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

type Results struct {
	Greet         string  `luaconf:"greet_result"`
	GreetAll      string  `luaconf:"greet_all_result"`
	NewPerson     *Person `luaconf:"new_person_result"`
	ComparePerson bool    `luaconf:"compare_person_result"`
}

// A normal function.
func Greet(name string) string {
	return "Hi " + name + "!"
}

// Variadic functions are supported.
func GreetAll(greeting string, names ...string) string {
	// returns something like: <greeting> <name1>, <name2>, ... and <nameN>!
	return greeting + " " + strings.Join(names[:len(names)-2], ", ") + " and " + names[len(names)-1] + "!"
}

type Person struct {
	ID   uint
	Name string
}

// Structs and pointers also are supported as arguments.
func ComparePerson(a Person, b *Person) bool {
	return a.ID == b.ID
}

// And as returns.
func NewPerson(id uint, name string) *Person {
	return &Person{
		ID:   id,
		Name: name,
	}
}

func main() {
	mainFile := strings.NewReader(mainFileContent)

	c := luaconf.New(gopher.New())

	c.ExposeFunc("greet", Greet)
	c.ExposeFunc("greet_all", GreetAll)
	c.ExposeFunc("compare_person", ComparePerson)
	c.ExposeFunc("new_person", NewPerson)

	var got Results

	c.ExposeObj("results", &got, nil)

	if err := c.Source(mainFile); err != nil {
		panic(err)
	}

	formattedResutls, err := json.Marshal(got, jsontext.Multiline(true))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(formattedResutls))
}

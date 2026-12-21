package luaconf_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend/gopher"
)

//nolint:gochecknoglobals
var mainFileContent = `
people.me = Person.new("Arya", 17) -- Call static methods.

people.mom = Person.new("Mom", 99)

people.mom.add_child(people.me) -- Call mutating class methods

people.me.birthday()

am_i_older = people.me:am_i_older(people.mom) -- Static methods can be called from instances.
species = Person.species
`

// Person is exposed as a Lua class.
type Person struct {
	// Fields name will use the name defined with the `luaconf` structtag, defaults to struct field name.
	Name string `luaconf:"name"`
	Age  uint   `luaconf:"age"`

	Children []Person `luaconf:"children,omityempty"` // `luaconf` tag also supports `omityempty` and `omitzero`.
}

// State mutating methods.
func (p *Person) Birthday() {
	p.Age++
}

func (p *Person) AddChild(child Person) {
	p.Children = append(p.Children, child)
}

// Static fields and methods are defined in a separate *static* struct.
type PersonStatic struct {
	// Static field.
	Species string `luaconf:"species"`
}

// Static method.
func (s PersonStatic) New(name string, age uint, children ...Person) *Person {
	return &Person{
		Name:     name,
		Age:      age,
		Children: children,
	}
}

// If you define methods with the first argument being the receiver you can use Lua
// syntactic sugar: `instance:am_i_older(other)`.
func (s PersonStatic) AmIOlder(me, other Person) bool {
	return me.Age > other.Age
}

// Utility.
func prettyFormat(in any) string {
	out, err := json.Marshal(in, jsontext.Multiline(true))
	if err != nil {
		panic(err)
	}

	return string(out)
}

func ExampleContext_classes() {
	c := luaconf.New(gopher.New()) // Use gopher backend.
	defer c.Close()                //nolint:errcheck

	var (
		me  Person
		mom Person

		// results.
		amIOlder bool
		species  string
	)

	static := &PersonStatic{
		Species: "Homo sapiens",
	}

	c.ExposeClass("people.me", &me, static, luaconf.MethodsAll(luaconf.SnakeCase))
	c.ExposeClass("people.mom", &mom, static, luaconf.MethodsAll(luaconf.SnakeCase))

	c.ExposeVal("am_i_older", &amIOlder)
	c.ExposeVal("species", &species)

	// Source configuration
	mainFile := strings.NewReader(mainFileContent)

	if err := c.Source(mainFile); err != nil {
		panic(err)
	}

	// Pretty print.
	meVal := prettyFormat(me)
	momVal := prettyFormat(mom)

	fmt.Printf("me: %v\n", meVal)
	fmt.Printf("mom: %v\n", momVal)
	fmt.Printf("amIOlder: %v\n", amIOlder)
	fmt.Printf("species: %v\n", species)
	// output:
	// me: {
	// 	"Name": "Arya",
	// 	"Age": 17,
	// 	"Children": []
	// }
	// mom: {
	// 	"Name": "Mom",
	// 	"Age": 100,
	// 	"Children": [
	// 		{
	// 			"Name": "Arya",
	// 			"Age": 17,
	// 			"Children": []
	// 		}
	// 	]
	// }
	// amIOlder: false
	// species: Homo sapiens
}

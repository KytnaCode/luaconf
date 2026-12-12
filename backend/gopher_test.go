package backend_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"text/template"

	"github.com/kytnacode/luaconf/backend"
)

func marshal(t *testing.T, val any) string {
	t.Helper()

	got, err := json.MarshalIndent(val, "", "  ")
	if err != nil {
		t.Fatalf("could not marshal value: %v", err)
	}

	return string(got)
}

func TestGopherBackendShouldSourcePrimitiveValues(t *testing.T) {
	t.Parallel()

	back := backend.Gopher()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	type Values struct {
		MyInt     int
		MyInt64   int64
		MyInt32   int32
		MyInt16   int16
		MyInt8    int8
		MyUint    uint
		MyUInt64  uint64
		MyUInt32  uint32
		MyUInt16  uint16
		MyUint8   uint8
		MyFloat64 float64
		MyFloat32 float32
		MyString  string
		MyBool    bool
	}

	tmplText := `
	my_int={{.MyInt}}
	my_int64={{.MyInt64}}
	my_int32={{.MyInt32}}
	my_int16={{.MyInt16}}
	my_int8={{.MyInt8}}
	my_uint={{.MyUint}}
	my_uint64={{.MyUInt64}}
	my_uint32={{.MyUInt32}}
	my_uint16={{.MyUInt16}}
	my_uint8={{.MyUint8}}
	my_float64={{.MyFloat64}}
	my_float32={{.MyFloat32}}
	my_string="{{.MyString}}"
	my_bool={{.MyBool}}
	`

	tmpl := template.Must(template.New("lua-test").Parse(tmplText))

	expectedValues := Values{
		MyInt:     42,
		MyInt64:   57,
		MyInt32:   67,
		MyInt16:   0b1010,
		MyInt8:    127,
		MyUint:    1,
		MyUInt64:  2,
		MyUInt32:  3,
		MyUInt16:  5,
		MyUint8:   8,
		MyFloat64: 3.14159,
		MyFloat32: 2.717,
		MyString:  "No me subestimes guardian Wrath, yo soy Luz la humanda, guerrera de la Paz!",
		MyBool:    true,
	}

	var buf bytes.Buffer

	err := tmpl.Execute(&buf, expectedValues)
	if err != nil {
		t.Fatalf("could not build main lua file: %v", err)
	}

	var gotValues Values

	var errs error

	errs = errors.Join(errs, back.Expose("my_int", &gotValues.MyInt, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int64", &gotValues.MyInt64, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int32", &gotValues.MyInt32, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int16", &gotValues.MyInt16, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int8", &gotValues.MyInt8, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint", &gotValues.MyUint, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint64", &gotValues.MyUInt64, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint32", &gotValues.MyUInt32, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint16", &gotValues.MyUInt16, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint8", &gotValues.MyUint8, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float64", &gotValues.MyFloat64, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float32", &gotValues.MyFloat32, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_string", &gotValues.MyString, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_bool", &gotValues.MyBool, &backend.ExposeOptions{Handle: true}))

	if errs != nil {
		t.Fatalf("could not expose values: %v", errs)
	}

	err = back.Source(&buf)
	if err != nil {
		t.Fatalf("could not source lua code: %v", err)
	}

	if !reflect.DeepEqual(expectedValues, gotValues) {
		t.Log("Sourced values don't match expected ones")
		t.Fatalf("Expected:\n%v\n-----\nGot:\n%v", marshal(t, expectedValues), marshal(t, gotValues))
	}
}

func TestGopherBackendShouldExposeFunctions(t *testing.T) {
	t.Parallel()

	greet := func(name string) string {
		return fmt.Sprintf("Hello %s", name)
	}

	const name = "Atsuko Kagari"

	expectedResult := greet(name)

	back := backend.Gopher()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var errs error

	var gotResult string

	errs = errors.Join(errs, back.Expose("greet", greet, nil))
	errs = errors.Join(errs, back.Expose("result", &gotResult, &backend.ExposeOptions{Handle: true}))

	if errs != nil {
		t.Fatalf("could not expose function and/or result: %v", errs)
	}

	mainFIle := strings.NewReader(fmt.Sprintf("result = greet(\"%s\")", name))

	err := back.Source(mainFIle)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if expectedResult != gotResult {
		t.Fatalf("expected result to be '%v' got '%v'", expectedResult, gotResult)
	}
}

func TestGopherBackendShouldExposeNestedFunctions(t *testing.T) {
	t.Parallel()

	greet := func(name string) string {
		return fmt.Sprintf("Hello %s", name)
	}

	const name = "Atsuko Kagari"

	expectedResult := greet(name)

	back := backend.Gopher()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var errs error

	var gotResult string

	errs = errors.Join(errs, back.Expose("nested.greet", greet, nil))
	errs = errors.Join(errs, back.Expose("result", &gotResult, &backend.ExposeOptions{Handle: true}))

	if errs != nil {
		t.Fatalf("could not expose function and/or result: %v", errs)
	}

	mainFIle := strings.NewReader(fmt.Sprintf("result = nested.greet(\"%s\")", name))

	err := back.Source(mainFIle)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if expectedResult != gotResult {
		t.Fatalf("expected result to be '%v' got '%v'", expectedResult, gotResult)
	}
}

func TestGopherBackendShouldAllowSetFunctionChildren(t *testing.T) {
	t.Parallel()

	greet := func(name string) string {
		return fmt.Sprintf("Hello %s", name)
	}

	const name = "Atsuko Kagari"

	expectedResult := greet(name)

	back := backend.Gopher()

	var errs error

	var gotResult string

	errs = errors.Join(errs, back.Expose("greet", greet, nil))
	errs = errors.Join(errs, back.Expose("greet.result", &gotResult, &backend.ExposeOptions{Handle: true}))

	if errs != nil {
		t.Fatalf("could not expose function and/or result: %v", errs)
	}

	mainFIle := strings.NewReader(fmt.Sprintf("greet.result = greet(\"%s\")", name))

	err := back.Source(mainFIle)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if expectedResult != gotResult {
		t.Fatalf("expected result to be '%v' got '%v'", expectedResult, gotResult)
	}
}

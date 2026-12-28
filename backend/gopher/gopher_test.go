package gopher_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"text/template"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/backend/gopher"
)

type MyClass struct {
	Name string `luaconf:"name"`
	Age  uint   `luaconf:"age"`
}

type MyClassStatic struct {
	NewName string `luaconf:"new_name"`
}

func (s *MyClassStatic) New(name string, age uint) *MyClass {
	return &MyClass{
		Name: name,
		Age:  age,
	}
}

func (s *MyClass) SetNameAndAge(name string, age uint) {
	s.Name = name
	s.Age = age
}

func marshal(t *testing.T, val any) string {
	t.Helper()

	got, err := json.MarshalIndent(val, "", "  ")
	if err != nil {
		t.Fatalf("could not marshal value: %v", err)
	}

	return string(got)
}

func TestGopherBackendShouldExecuteLuaStrings(t *testing.T) {
	t.Parallel()

	const expected = "hello world"

	luaCode := fmt.Sprintf("result = \"%v\"", expected)

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var result string

	err := back.Expose("result", &result, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose result handle: %v", err)
	}

	err = back.DoString(luaCode)
	if err != nil {
		t.Fatalf("could not schedule Lua file: %v", err)
	}

	err = back.Source(strings.NewReader(""))
	if err != nil {
		t.Fatalf("could not source Lua configuration: %v", err)
	}

	if expected != result {
		t.Errorf("expected result to be '%v', got '%v'", expected, result)
	}
}

func TestGopherBackendShouldExecuteLuaFiles(t *testing.T) {
	t.Parallel()

	const expected = "hello world"

	luaContent := fmt.Sprintf("result = \"%v\"", expected)

	pth := path.Join(t.TempDir(), "file.lua")

	err := os.WriteFile(pth, []byte(luaContent), 0o400)
	if err != nil {
		t.Fatalf("could not write test file: %v", err)
	}

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var result string

	err = back.Expose("result", &result, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose result handle: %v", err)
	}

	err = back.DoFile(pth)
	if err != nil {
		t.Fatalf("could not schedule Lua file: %v", err)
	}

	err = back.Source(strings.NewReader(""))
	if err != nil {
		t.Fatalf("could not source Lua configuration: %v", err)
	}

	if expected != result {
		t.Errorf("expected result to be '%v', got '%v'", expected, result)
	}
}

func TestGopherBackendShouldSourcePrimitiveValues(t *testing.T) {
	t.Parallel()

	back := gopher.New()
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
	errs = errors.Join(errs, back.Expose("my_bool", &gotValues.MyBool, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5,lll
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

//nolint:lll // This test is actually cleaner with long lines.
func TestGopherBackendShouldExposeSlices(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	type Values struct {
		MyIntSlice            []int
		MyInt64Slice          []int64
		MyInt32Slice          []int32
		MyInt16Slice          []int16
		MyInt8Slice           []int8
		MyUintSlice           []uint
		MyUInt64Slice         []uint64
		MyUInt32Slice         []uint32
		MyUInt16Slice         []uint16
		MyUint8Slice          []uint8
		MyFloat64Slice        []float64
		MyFloat32Slice        []float32
		MyStringSlice         []string
		MyBoolSlice           []bool
		MyIntSlicePointer     []*int
		MyInt64SlicePointer   []*int64
		MyInt32SlicePointer   []*int32
		MyInt16SlicePointer   []*int16
		MyInt8SlicePointer    []*int8
		MyUintSlicePointer    []*uint
		MyUInt64SlicePointer  []*uint64
		MyUInt32SlicePointer  []*uint32
		MyUInt16SlicePointer  []*uint16
		MyUint8SlicePointer   []*uint8
		MyFloat64SlicePointer []*float64
		MyFloat32SlicePointer []*float32
		MyStringSlicePointer  []*string
		MyBoolSlicePointer    []*bool
	}

	tmplText := `
	my_int_slice={ {{range $i, $v := .MyIntSlice}}{{$v}},{{end}} }
	my_int64_slice={ {{range $i, $v := .MyInt64Slice}}{{$v}},{{end}} }
	my_int32_slice={ {{range $i, $v := .MyInt32Slice}}{{$v}},{{end}} }
	my_int16_slice={ {{range $i, $v := .MyInt16Slice}}{{$v}},{{end}} }
	my_int8_slice={ {{range $i, $v := .MyInt8Slice}}{{$v}},{{end}} }
	my_uint_slice={ {{range $i, $v := .MyUintSlice}}{{$v}},{{end}} }
	my_uint64_slice={ {{range $i, $v := .MyUInt64Slice}}{{$v}},{{end}} }
	my_uint32_slice={ {{range $i, $v := .MyUInt32Slice}}{{$v}},{{end}} }
	my_uint16_slice={ {{range $i, $v := .MyUInt16Slice}}{{$v}},{{end}} }
	my_uint8_slice={ {{range $i, $v := .MyUint8Slice}}{{$v}},{{end}} }
	my_float64_slice={ {{range $i, $v := .MyFloat64Slice}}{{$v}},{{end}} }
	my_float32_slice={ {{range $i, $v := .MyFloat32Slice}}{{$v}},{{end}} }
	my_string_slice={ {{range $i, $v := .MyStringSlice}}"{{$v}}",{{end}} }
	my_bool_slice={ {{range $i, $v := .MyBoolSlice}}{{$v}},{{end}} }
	my_int_slice_pointer={ {{range $i, $v := .MyIntSlicePointer}}{{$v}},{{end}} }
	my_int64_slice_pointer={ {{range $i, $v := .MyInt64SlicePointer}}{{$v}},{{end}} }
	my_int32_slice_pointer={ {{range $i, $v := .MyInt32SlicePointer}}{{$v}},{{end}} }
	my_int16_slice_pointer={ {{range $i, $v := .MyInt16SlicePointer}}{{$v}},{{end}} }
	my_int8_slice_pointer={ {{range $i, $v := .MyInt8SlicePointer}}{{$v}},{{end}} }
	my_uint_slice_pointer={ {{range $i, $v := .MyUintSlicePointer}}{{$v}},{{end}} }
	my_uint64_slice_pointer={ {{range $i, $v := .MyUInt64SlicePointer}}{{$v}},{{end}} }
	my_uint32_slice_pointer={ {{range $i, $v := .MyUInt32SlicePointer}}{{$v}},{{end}} }
	my_uint16_slice_pointer={ {{range $i, $v := .MyUInt16SlicePointer}}{{$v}},{{end}} }
	my_uint8_slice_pointer={ {{range $i, $v := .MyUint8SlicePointer}}{{$v}},{{end}} }
	my_float64_slice_pointer={ {{range $i, $v := .MyFloat64SlicePointer}}{{$v}},{{end}} }
	my_float32_slice_pointer={ {{range $i, $v := .MyFloat32SlicePointer}}{{$v}},{{end}} }
	my_string_slice_pointer={ {{range $i, $v := .MyStringSlicePointer}}"{{$v}}",{{end}} }
	my_bool_slice_pointer={ {{range $i, $v := .MyBoolSlicePointer}}{{$v}},{{end}} }
	`

	tmpl := template.Must(template.New("lua-test").Parse(tmplText))

	expectedValues := Values{
		MyIntSlice:     []int{42, 57},
		MyInt64Slice:   []int64{1, 2, 3, 4, 5},
		MyInt32Slice:   []int32{1, 1, 2, 3, 5, 8, 13},
		MyInt16Slice:   []int16{0b1, 0b10, 0b100, 0b1000},
		MyInt8Slice:    []int8{64, 32, 16, 8, 4, 2, 1},
		MyUintSlice:    []uint{99999, 9999, 999, 99, 9},
		MyUInt64Slice:  []uint64{123456789, 12345678, 1234567, 123456, 12345, 1234, 123, 12, 1},
		MyUInt32Slice:  []uint32{1, 2, 4, 8, 16, 32},
		MyUInt16Slice:  []uint16{1, 2, 4, 8, 16},
		MyUint8Slice:   []uint8{128, 32, 16, 8, 4, 2, 1},
		MyFloat64Slice: []float64{3., 0.1, 0.04, 0.001, 0.0005, 0.00009},
		MyFloat32Slice: []float32{2., 0.7, 0.01, 0.007},
		MyStringSlice: []string{
			"No",
			"me",
			"subestimes",
			"guardian",
			"Wrath",
			", yo",
			"soy",
			"Luz",
			"la",
			"humana",
			"guerrera",
			"de",
			"la",
			"Paz",
		},
		MyBoolSlice:         []bool{true, false, true, false},
		MyIntSlicePointer:   []*int{new(42), new(57)},
		MyInt64SlicePointer: []*int64{new(int64(1)), new(int64(2)), new(int64(3)), new(int64(4)), new(int64(5))},
		MyInt32SlicePointer: []*int32{
			new(int32(1)),
			new(int32(1)),
			new(int32(2)),
			new(int32(3)),
			new(int32(5)),
			new(int32(8)),
			new(int32(13)),
		},
		MyInt16SlicePointer: []*int16{new(int16(0b1)), new(int16(0b10)), new(int16(0b100)), new(int16(0b1000))},
		MyInt8SlicePointer: []*int8{
			new(int8(64)),
			new(int8(32)),
			new(int8(16)),
			new(int8(8)),
			new(int8(4)),
			new(int8(2)),
			new(int8(1)),
		},
		MyUintSlicePointer: []*uint{new(uint(99999)), new(uint(9999)), new(uint(999)), new(uint(99)), new(uint(9))},
		MyUInt64SlicePointer: []*uint64{
			new(uint64(123456789)),
			new(uint64(12345678)),
			new(uint64(1234567)),
			new(uint64(123456)),
			new(uint64(12345)),
			new(uint64(1234)),
			new(uint64(123)),
			new(uint64(12)),
			new(uint64(1)),
		},
		MyUInt32SlicePointer: []*uint32{
			new(uint32(1)),
			new(uint32(2)),
			new(uint32(4)),
			new(uint32(8)),
			new(uint32(16)),
			new(uint32(32)),
		},
		MyUInt16SlicePointer: []*uint16{new(uint16(1)), new(uint16(2)), new(uint16(4)), new(uint16(8)), new(uint16(16))},
		MyUint8SlicePointer: []*uint8{
			new(uint8(128)),
			new(uint8(32)),
			new(uint8(16)),
			new(uint8(8)),
			new(uint8(4)),
			new(uint8(2)),
			new(uint8(1)),
		},
		MyFloat64SlicePointer: []*float64{
			new(float64(3.)),
			new(float64(0.1)),
			new(float64(0.04)),
			new(float64(0.001)),
			new(float64(0.0005)),
			new(float64(0.00009)),
		},
		MyFloat32SlicePointer: []*float32{new(float32(2.)), new(float32(0.7)), new(float32(0.01)), new(float32(0.007))},
		MyStringSlicePointer: []*string{
			new("No"),
			new("me"),
			new("subestimes"),
			new("guardian"),
			new("Wrath"),
			new(", yo"),
			new("soy"),
			new("Luz"),
			new("la"),
			new("humana"),
			new("guerrera"),
			new("de"),
			new("la"),
			new("Paz"),
		},
		MyBoolSlicePointer: []*bool{new(true), new(false), new(true), new(false)},
	}

	var buf bytes.Buffer

	err := tmpl.Execute(&buf, expectedValues)
	if err != nil {
		t.Fatalf("could not build main lua filePointer: %v", err)
	}

	var gotValues Values

	var errs error

	errs = errors.Join(errs, back.Expose("my_int_slice", &gotValues.MyIntSlice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int64_slice", &gotValues.MyInt64Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int32_slice", &gotValues.MyInt32Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int16_slice", &gotValues.MyInt16Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int8_slice", &gotValues.MyInt8Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint_slice", &gotValues.MyUintSlice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint64_slice", &gotValues.MyUInt64Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint32_slice", &gotValues.MyUInt32Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint16_slice", &gotValues.MyUInt16Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint8_slice", &gotValues.MyUint8Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float64_slice", &gotValues.MyFloat64Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float32_slice", &gotValues.MyFloat32Slice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_string_slice", &gotValues.MyStringSlice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_bool_slice", &gotValues.MyBoolSlice, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int_slice_pointer", &gotValues.MyIntSlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int64_slice_pointer", &gotValues.MyInt64SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int32_slice_pointer", &gotValues.MyInt32SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int16_slice_pointer", &gotValues.MyInt16SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int8_slice_pointer", &gotValues.MyInt8SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint_slice_pointer", &gotValues.MyUintSlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint64_slice_pointer", &gotValues.MyUInt64SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint32_slice_pointer", &gotValues.MyUInt32SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint16_slice_pointer", &gotValues.MyUInt16SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint8_slice_pointer", &gotValues.MyUint8SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float64_slice_pointer", &gotValues.MyFloat64SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float32_slice_pointer", &gotValues.MyFloat32SlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_string_slice_pointer", &gotValues.MyStringSlicePointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose( //nolint:wsl_v5
		"my_bool_slice_pointer",
		&gotValues.MyBoolSlicePointer,
		&backend.ExposeOptions{Handle: true},
	))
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

func TestGopherBackendShouldExposeMapWithInitialValues(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	const (
		expectedNewKey = "new"
		expectedNewVal = 10
	)

	got := map[string]uint{
		"Ary": 36,
		"Mar": 52,
		"Ana": 46,
	}

	expected := make(map[string]uint, 4)
	for key, value := range got {
		expected[key] = value / 2
	}

	expected[expectedNewKey] = expectedNewVal

	err := back.Expose("got", &got, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose map: %v", err)
	}

	mainFile := strings.NewReader(fmt.Sprintf(`
	for key, value in pairs(got) do
		got[key] = value / 2
	end

	got["%v"] = %v
	`, expectedNewKey, expectedNewVal))

	if err := back.Source(mainFile); err != nil {
		t.Fatalf("could not souce Lua configuration: %v", err)
	}

	if !reflect.DeepEqual(expected, got) {
		t.Log("Got value doesn't match expected one")
		t.Log("Expected:")
		t.Log(marshal(t, expected))
		t.Log("Got:")
		t.Log(marshal(t, got))
		t.FailNow()
	}
}

//nolint:lll // This test is actually cleaner with long lines.
func TestGopherBackendShouldExposeMaps(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	type Values struct {
		MyIntMap            map[string]int
		MyInt64Map          map[int]int64
		MyInt32Map          map[uint16]int32
		MyInt16Map          map[bool]int16
		MyInt8Map           map[bool]int8
		MyUintMap           map[int8]uint
		MyUInt64Map         map[uint32]uint64
		MyUInt32Map         map[uint8]uint32
		MyUInt16Map         map[bool]uint16
		MyUint8Map          map[string]uint8
		MyFloat64Map        map[int]float64
		MyFloat32Map        map[uint32]float32
		MyStringMap         map[int]string
		MyBoolMap           map[bool]bool
		MyIntMapPointer     map[int16]*int
		MyInt64MapPointer   map[string]*int64
		MyInt32MapPointer   map[bool]*int32
		MyInt16MapPointer   map[uint8]*int16
		MyInt8MapPointer    map[uint16]*int8
		MyUintMapPointer    map[uint32]*uint
		MyUInt64MapPointer  map[uint64]*uint64
		MyUInt32MapPointer  map[int8]*uint32
		MyUInt16MapPointer  map[int16]*uint16
		MyUint8MapPointer   map[int32]*uint8
		MyFloat64MapPointer map[int64]*float64
		MyFloat32MapPointer map[int32]*float32
		MyStringMapPointer  map[uint32]*string
		MyBoolMapPointer    map[uint64]*bool
	}

	tmplText := `
	my_int_map={ {{range $k, $v := .MyIntMap}}["{{$k}}"] = {{$v}},{{end}} }
	my_int64_map={ {{range $k, $v := .MyInt64Map}}[{{$k}}] = {{$v}},{{end}} }
	my_int32_map={ {{range $k, $v := .MyInt32Map}}[{{$k}}] = {{$v}},{{end}} }
	my_int16_map={ {{range $k, $v := .MyInt16Map}}[{{$k}}] = {{$v}},{{end}} }
	my_int8_map={ {{range $k, $v := .MyInt8Map}}[{{$k}}] = {{$v}},{{end}} }
	my_uint_map={ {{range $k, $v := .MyUintMap}}[{{$k}}] = {{$v}},{{end}} }
	my_uint64_map={ {{range $k, $v := .MyUInt64Map}}[{{$k}}] = {{$v}},{{end}} }
	my_uint32_map={ {{range $k, $v := .MyUInt32Map}}[{{$k}}] = {{$v}},{{end}} }
	my_uint16_map={ {{range $k, $v := .MyUInt16Map}}[{{$k}}] = {{$v}},{{end}} }
	my_uint8_map={ {{range $k, $v := .MyUint8Map}}["{{$k}}"] = {{$v}},{{end}} }
	my_float64_map={ {{range $k, $v := .MyFloat64Map}}[{{$k}}] = {{$v}},{{end}} }
	my_float32_map={ {{range $k, $v := .MyFloat32Map}}[{{$k}}] = {{$v}},{{end}} }
	my_string_map={ {{range $k, $v := .MyStringMap}}[{{$k}}] = "{{$v}}",{{end}} }
	my_bool_map={ {{range $k, $v := .MyBoolMap}}[{{$k}}] = {{$v}},{{end}} }
	my_int_map_pointer={ {{range $k, $v := .MyIntMapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_int64_map_pointer={ {{range $k, $v := .MyInt64MapPointer}}["{{$k}}"] = {{$v}},{{end}} }
	my_int32_map_pointer={ {{range $k, $v := .MyInt32MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_int16_map_pointer={ {{range $k, $v := .MyInt16MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_int8_map_pointer={ {{range $k, $v := .MyInt8MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_uint_map_pointer={ {{range $k, $v := .MyUintMapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_uint64_map_pointer={ {{range $k, $v := .MyUInt64MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_uint32_map_pointer={ {{range $k, $v := .MyUInt32MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_uint16_map_pointer={ {{range $k, $v := .MyUInt16MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_uint8_map_pointer={ {{range $k, $v := .MyUint8MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_float64_map_pointer={ {{range $k, $v := .MyFloat64MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_float32_map_pointer={ {{range $k, $v := .MyFloat32MapPointer}}[{{$k}}] = {{$v}},{{end}} }
	my_string_map_pointer={ {{range $k, $v := .MyStringMapPointer}}[{{$k}}] = "{{$v}}",{{end}} }
	my_bool_map_pointer={ {{range $k, $v := .MyBoolMapPointer}}[{{$k}}] = {{$v}},{{end}} }
	`

	tmpl := template.Must(template.New("lua-test").Parse(tmplText))

	expectedValues := Values{
		MyIntMap:   map[string]int{"a": 42, "b": 57},
		MyInt64Map: map[int]int64{1: 1, 2: 2, 3: 3, 4: 4, 5: 5},
		MyInt32Map: map[uint16]int32{1: 1, 2: 1, 4: 2, 8: 3, 16: 5, 32: 8, 64: 13},
		MyInt16Map: map[bool]int16{true: 0b1, false: 0b10},
		MyInt8Map:  map[bool]int8{false: 64, true: 32},
		MyUintMap:  map[int8]uint{4: 99999, 2: 9999, 3: 999, 1: 99, 5: 9},
		MyUInt64Map: map[uint32]uint64{
			6:   123456789,
			2:   12345678,
			12:  1234567,
			19:  123456,
			1:   12345,
			99:  1234,
			123: 123,
			4:   12,
			3:   1,
		},
		MyUInt32Map:     map[uint8]uint32{32: 1, 16: 2, 8: 4, 4: 8, 2: 16, 1: 32},
		MyUInt16Map:     map[bool]uint16{true: 1, false: 2},
		MyUint8Map:      map[string]uint8{"a": 128, "b": 32, "c": 16, "d": 8, "e": 4, "f": 2, "g": 1},
		MyFloat64Map:    map[int]float64{1: 3., 10: 0.1, 100: 0.04, 1000: 0.001, 10000: 0.0005, 100000: 0.00009},
		MyFloat32Map:    map[uint32]float32{uint32(1): 2., uint32(10): 0.7, uint32(100): 0.01, uint32(1000): 0.007},
		MyStringMap:     map[int]string{1: "Ma-", 2: "-te-", 3: "-nme", 4: "por", 5: "fa-", 6: "-vor"},
		MyBoolMap:       map[bool]bool{false: true, true: false},
		MyIntMapPointer: map[int16]*int{57: new(42), 42: new(57)},
		MyInt64MapPointer: map[string]*int64{
			"i": new(int64(1)),
			"m": new(int64(2)),
			"g": new(int64(3)),
			"a": new(int64(4)),
			"y": new(int64(5)),
		},
		MyInt32MapPointer: map[bool]*int32{true: new(int32(1)), false: new(int32(1))},
		MyInt16MapPointer: map[uint8]*int16{
			uint8(123): new(int16(0b1)),
			uint8(132): new(int16(0b10)),
			uint8(111): new(int16(0b100)),
			uint8(127): new(int16(0b1000)),
		},
		MyInt8MapPointer: map[uint16]*int8{1: new(int8(64)), 2: new(int8(32)), 4: new(int8(16)), 8: new(int8(8))},
		MyUintMapPointer: map[uint32]*uint{
			10000: new(uint(99999)),
			1000:  new(uint(9999)),
			100:   new(uint(999)),
			10:    new(uint(99)),
		},
		MyUInt64MapPointer: map[uint64]*uint64{
			'p': new(uint64(123456789)),
			'a': new(uint64(12345678)),
			'i': new(uint64(1234567)),
			'n': new(uint64(123456)),
		},
		MyUInt32MapPointer: map[int8]*uint32{
			1: new(uint32(1)),
			2: new(uint32(2)),
			3: new(uint32(4)),
			4: new(uint32(8)),
			5: new(uint32(16)),
		},
		MyUInt16MapPointer: map[int16]*uint16{
			16: new(uint16(1)),
			8:  new(uint16(2)),
			4:  new(uint16(4)),
			2:  new(uint16(8)),
			1:  new(uint16(16)),
		},
		MyUint8MapPointer: map[int32]*uint8{
			4:  new(uint8(128)),
			8:  new(uint8(32)),
			16: new(uint8(16)),
			32: new(uint8(8)),
			64: new(uint8(4)),
		},
		MyFloat64MapPointer: map[int64]*float64{
			1:    new(float64(3.)),
			10:   new(float64(0.1)),
			100:  new(float64(0.04)),
			1000: new(float64(0.001)),
		},
		MyFloat32MapPointer: map[int32]*float32{int32(1): new(float32(2.)), int32(2): new(float32(0.7))},
		MyStringMapPointer:  map[uint32]*string{uint32(1): new("Ma-"), uint32(2): new("-te-"), uint32(3): new("-nme")},
		MyBoolMapPointer: map[uint64]*bool{
			uint64(3):  new(true),
			uint64(9):  new(false),
			uint64(27): new(true),
			uint64(81): new(false),
		},
	}

	var buf bytes.Buffer

	err := tmpl.Execute(&buf, expectedValues)
	if err != nil {
		t.Fatalf("could not build main lua filePointer: %v", err)
	}

	var gotValues Values

	var errs error

	errs = errors.Join(errs, back.Expose("my_int_map", &gotValues.MyIntMap, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int64_map", &gotValues.MyInt64Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int32_map", &gotValues.MyInt32Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int16_map", &gotValues.MyInt16Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int8_map", &gotValues.MyInt8Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint_map", &gotValues.MyUintMap, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint64_map", &gotValues.MyUInt64Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint32_map", &gotValues.MyUInt32Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint16_map", &gotValues.MyUInt16Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint8_map", &gotValues.MyUint8Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float64_map", &gotValues.MyFloat64Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float32_map", &gotValues.MyFloat32Map, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_string_map", &gotValues.MyStringMap, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_bool_map", &gotValues.MyBoolMap, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int_map_pointer", &gotValues.MyIntMapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int64_map_pointer", &gotValues.MyInt64MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int32_map_pointer", &gotValues.MyInt32MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int16_map_pointer", &gotValues.MyInt16MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_int8_map_pointer", &gotValues.MyInt8MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint_map_pointer", &gotValues.MyUintMapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint64_map_pointer", &gotValues.MyUInt64MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint32_map_pointer", &gotValues.MyUInt32MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint16_map_pointer", &gotValues.MyUInt16MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_uint8_map_pointer", &gotValues.MyUint8MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float64_map_pointer", &gotValues.MyFloat64MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_float32_map_pointer", &gotValues.MyFloat32MapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_string_map_pointer", &gotValues.MyStringMapPointer, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("my_bool_map_pointer", &gotValues.MyBoolMapPointer, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5
	if errs != nil {
		t.Fatalf("could not expose values: %v", errs)
	}

	err = back.Source(&buf)
	if err != nil {
		t.Fatalf("could not source lua code: %v", err)
	}

	if !reflect.DeepEqual(expectedValues.MyStringMapPointer, gotValues.MyStringMapPointer) {
		t.Log("Sourced values don't match expected ones")
		t.Fatalf("Expected:\n%+v\n-----\nGot:\n%+v", expectedValues.MyStringMapPointer, gotValues.MyStringMapPointer)
	}
}

func TestGopherBackendShouldExposeFunctions(t *testing.T) {
	t.Parallel()

	greet := func(name string) string {
		return "Hello " + name
	}

	type MulData struct {
		A, B float64
	}

	mul := func(data *MulData) *float64 {
		return new(data.A * data.B)
	}

	const (
		name = "Atsuko Kagari"
		a    = 4
		b    = 6.7
	)

	expectedName := greet(name)
	expectedFloat := a * b

	back := gopher.New()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var errs error

	var (
		gotName  string
		gotFloat float64
	)

	errs = errors.Join(errs, back.Expose("greet", greet, nil))
	errs = errors.Join(errs, back.Expose("mul", mul, nil))
	errs = errors.Join(errs, back.Expose("result_name", &gotName, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("result_float", &gotFloat, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5
	if errs != nil {
		t.Fatalf("could not expose function and/or result: %v", errs)
	}

	mainFileContent := `
	result_name = greet("%s")
	result_float = mul({ A = %v, B = %v })
	`

	mainFIle := strings.NewReader(fmt.Sprintf(mainFileContent, name, a, b))

	err := back.Source(mainFIle)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if expectedName != gotName {
		t.Errorf("expected name to be '%v' got '%v'", expectedName, gotName)
	}

	if expectedFloat != gotFloat {
		t.Errorf("expected float to be %v, got %v", expectedFloat, gotFloat)
	}
}

func TestGopherBackendShouldExposeFunctionsWithPointers(t *testing.T) {
	t.Parallel()

	greet := func(name *string) *string {
		if name == nil {
			return nil
		}

		return new("Hello " + *name)
	}

	const name = "Atsuko Kagari"

	expectedWithName := greet(new(name))

	back := gopher.New()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var errs error

	var (
		gotWithName string
		gotWithNil  *string
	)

	errs = errors.Join(errs, back.Expose("greet", greet, nil))
	errs = errors.Join(errs, back.Expose("with_name", &gotWithName, &backend.ExposeOptions{Handle: true}))
	errs = errors.Join(errs, back.Expose("with_nil", &gotWithNil, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5
	if errs != nil {
		t.Fatalf("could not expose function and/or result: %v", errs)
	}

	mainFileContent := `
	with_name = greet("%s")
	with_nil = greet(nil) 
	`

	mainFile := strings.NewReader(fmt.Sprintf(mainFileContent, name))

	err := back.Source(mainFile)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if expectedWithName == nil || *expectedWithName != gotWithName {
		t.Errorf("expected result when called with a name to be '%v' got '%v'", expectedWithName, gotWithName)
	}

	if gotWithNil != nil {
		t.Errorf("expected result when called with nil to be %v, got '%v'", nil, *gotWithNil)
	}
}

func TestGopherBackendShouldExposeNestedFunctions(t *testing.T) {
	t.Parallel()

	greet := func(name string) string {
		return "Hello " + name
	}

	const name = "Atsuko Kagari"

	expectedResult := greet(name)

	back := gopher.New()
	defer func() {
		err := back.Close()
		if err != nil {
			t.Errorf("error closing backend: %v", err)
		}
	}()

	var errs error

	var gotResult string

	errs = errors.Join(errs, back.Expose("nested.greet", greet, nil))
	errs = errors.Join(errs, back.Expose("result", &gotResult, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5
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
		return "Hello " + name
	}

	const name = "Atsuko Kagari"

	expectedResult := greet(name)

	back := gopher.New()

	var errs error

	var gotResult string

	errs = errors.Join(errs, back.Expose("greet", greet, nil))
	errs = errors.Join(errs, back.Expose("greet.result", &gotResult, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5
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

func TestGopherBackendShouldExposeStructs(t *testing.T) {
	t.Parallel()

	double := func(a int) int {
		return a * 2
	}

	type MyStruct struct {
		StringField   string
		IntField      int
		WithStructTag bool `luaconf:"struct_tag"`
		unexported    string
		OmitEmpty     map[string]int `luaconf:",omitempty"`
		OmitZero      []string       `luaconf:",omitzero"`
		FunctionField func(int) int

		Recursive *MyStruct `luaconf:",omitempty"`
	}

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	expected := MyStruct{
		StringField:   "hello world",
		IntField:      42,
		unexported:    "unexported",
		WithStructTag: true,
		OmitEmpty:     map[string]int{},
		OmitZero:      []string{},
		FunctionField: double,
		Recursive: &MyStruct{
			StringField: "hello again",
			IntField:    57,
		},
	}

	err := back.Expose("my_struct", &expected, &backend.ExposeOptions{Handle: false})
	if err != nil {
		t.Fatalf("could not expose struct: %v", err)
	}

	tmplText := `
	if my_struct.StringField ~= "{{.StringField}}" then
	  error("expected StringField to be \"{{.StringField}}\", got " .. my_struct.StringField)
	end

	if my_struct.IntField ~= {{.IntField}} then
	  error("expected IntField to be {{.IntField}}, got " .. my_struct.IntField)
	end

	if my_struct.struct_tag ~= {{.WithStructTag}} then
	  error("expected struct_tag to be {{.WithStructTag}}, got " .. my_struct.struct_tag)
	end

	if my_struct.unexported ~= nil then
	  error("expected unexported to be nil, got " .. my_struct.unexported)
	end

	if my_struct.OmitEmpty ~= nil then
		error("expected OmitEmpty to be nil, got " .. my_struct.OmitEmpty)
	end

	if #my_struct.OmitZero ~= 0 then
		error("expected OmitZero to be not nil but with length 0, got length " .. #my_struct.OmitZero)
	end

	if my_struct.Recursive.StringField ~= "{{.Recursive.StringField}}" then
		error("expected Recursive.StringField to be \"{{.Recursive.StringField}}\", got " .. my_struct.Recursive.StringField)
	end

	if my_struct.Recursive.IntField ~= {{.Recursive.IntField}} then
		error("expected Recursive.IntField to be {{.Recursive.IntField}}, got " .. my_struct.Recursive.IntField)
	end

	local out = my_struct.FunctionField(2)

	if out ~= 4 then
		error("expected FunctionField to be a function that dobles its input, expected 4, got " .. out)
	end
	`

	tmpl := template.Must(template.New("mainFile").Parse(tmplText))

	var buf bytes.Buffer

	err = tmpl.Execute(&buf, expected)
	if err != nil {
		t.Fatalf("could not execute mainFile template: %v", err)
	}

	err = back.Source(&buf)
	if err != nil {
		t.Fatalf("could not source lua code: %v", err)
	}
}

func TestGopherBackendShouldExposeStructsAsHandles(t *testing.T) {
	t.Parallel()

	type MyStruct struct {
		StringField   string
		WithStructTag bool `luaconf:"struct_tag"`
		SkipField     int  `luaconf:"-"`
		unexported    string
		OmitEmpty     map[string]int `luaconf:",omitempty"`
		OmitZero      []string       `luaconf:",omitzero"`
		FunctionField func(int) int

		Recursive *MyStruct `luaconf:",omitempty"`
	}

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	expected := MyStruct{
		StringField:   "hello world",
		unexported:    "unexported",
		SkipField:     27,
		WithStructTag: true,
		OmitEmpty:     map[string]int{},
		OmitZero:      []string{},
		Recursive: &MyStruct{
			StringField: "hello again",
		},
	}

	var got MyStruct

	err := back.Expose("my_struct", &got, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose struct: %v", err)
	}

	tmplText := `
	my_struct.StringField = "{{.StringField}}"
	my_struct.unexported = "unexported" -- This shouldn't do anything
	my_struct.SkipField = {{.SkipField}}
	my_struct.struct_tag = {{.WithStructTag}}
	my_struct.OmitEmpty = {}
	my_struct.OmitZero = {}
	my_struct.Recursive = {
		StringField = "{{.Recursive.StringField}}" 
	}

	-- Handles should ignore function fields.
	my_struct.FunctionField = function (a)
	  return a * 2
	end
	`

	tmpl := template.Must(template.New("mainFile").Parse(tmplText))

	var buf bytes.Buffer

	err = tmpl.Execute(&buf, expected)
	if err != nil {
		t.Fatalf("could not execute mainFile template: %v", err)
	}

	err = back.Source(&buf)
	if err != nil {
		t.Fatalf("could not source lua code: %v", err)
	}

	if got.StringField != expected.StringField {
		t.Errorf("expected StringField to be '%v', got '%v'", expected.StringField, got.StringField)
	}

	if got.unexported != "" {
		t.Errorf("expected unexported field to be untouched, got '%v'", got.unexported)
	}

	if got.WithStructTag != expected.WithStructTag {
		t.Errorf("expected WithStructTag to be '%v', got '%v'", expected.WithStructTag, got.WithStructTag)
	}

	if got.OmitEmpty != nil {
		t.Errorf("expected OmitEmpty to be nil, got '%v'", got.OmitEmpty)
	}

	if got.OmitZero == nil || len(got.OmitZero) != 0 {
		t.Errorf("expected OmitZero to be not nil and have length zero, got '%v'", got.OmitZero)
	}

	if got.Recursive == nil {
		t.Error("expected Recursive to be not nil")
	}

	if got.Recursive.StringField != expected.Recursive.StringField {
		t.Errorf(
			"expected Recursive.StringField to be '%v', got '%v'",
			expected.Recursive.StringField,
			got.Recursive.StringField,
		)
	}

	if got.SkipField != 0 {
		t.Errorf("expected SkipField to be not set, got %v", got.SkipField)
	}
}

func TestGOpherBackendShouldExecuteLuaCode(t *testing.T) {
	t.Parallel()

	back := gopher.New()

	const expected = 7

	err := back.DoString(fmt.Sprintf("my_value = %v", expected))
	if err != nil {
		t.Fatalf("could not schedule lua code: %v", err)
	}

	var got int

	err = back.Expose("my_value", &got, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose Go value: %v", err)
	}

	err = back.Source(strings.NewReader(""))
	if err != nil {
		t.Fatalf("could not source lua config: %v", err)
	}

	if got != expected {
		t.Errorf("expected value to be %v, got %v", expected, got)
	}
}

type MyStructWithMethods struct {
	Name string `luaconf:"name"`
}

func baseGreet(name string) string {
	return fmt.Sprintf("Hi %v!", name)
}

func (s MyStructWithMethods) Greet() string {
	return baseGreet(s.Name)
}

func MethodsExposeAll(_ *backend.ValueInfo, meth reflect.Method) string {
	if !meth.IsExported() {
		return ""
	}

	return meth.Name
}

func TestGopherBackendShouldExposeMethods(t *testing.T) {
	t.Parallel()

	back := gopher.New()

	const expected = "Atsuko Kagari"

	myStruct := &MyStructWithMethods{
		Name: expected,
	}

	var (
		errs error
		got  string
	)

	//nolint:lll // I find it more readeable as a long line.
	errs = errors.Join(errs, back.Expose("my_struct", myStruct, &backend.ExposeOptions{Handle: true, MethodExposer: MethodsExposeAll}))
	errs = errors.Join(errs, back.Expose("result", &got, &backend.ExposeOptions{Handle: true})) //nolint:wsl_v5
	if errs != nil {
		t.Fatalf("exposition errors: %v", errs)
	}

	mainFileContent := `
	result = my_struct.Greet()
	`

	mainFile := strings.NewReader(mainFileContent)

	err := back.Source(mainFile)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if got != baseGreet(expected) {
		t.Errorf("expected result to be '%v', got '%v'", expected, got)
	}
}

type MyStructWithPointerMethods struct {
	Name string `luaconf:"name"`
}

func (s *MyStructWithPointerMethods) Greet() string {
	return baseGreet(s.Name)
}

func TestGopherBackendShouldNotExposePointerRecveingMethods(t *testing.T) {
	t.Parallel()

	back := gopher.New()

	myStruct := &MyStructWithPointerMethods{
		Name: "Luz Noceda",
	}

	err := back.Expose("my_struct", myStruct, &backend.ExposeOptions{Handle: true, MethodExposer: MethodsExposeAll})
	if err != nil {
		t.Fatalf("exposition errors: %v", err)
	}

	mainFile := strings.NewReader("my_struct.Greet()")

	err = back.Source(mainFile)
	if !errors.Is(err, gopher.ErrPointerMethodsNotSupported) {
		t.Errorf("expected error to be ErrPointerMethodsNotSupported, got '%v'", err)
	}
}

func TestGopherBackendShouldExposeClasses(t *testing.T) {
	t.Parallel()

	const (
		expectedName = "Amity Blight"
		expectedAge  = 15
	)

	back := gopher.New()

	myClass := MyClass{}

	err := back.Expose("my_class", &myClass, &backend.ExposeOptions{
		AsClass: true,
		Handle:  true,
		Static:  reflect.ValueOf(&MyClassStatic{NewName: expectedName}),
	})
	if err != nil {
		t.Fatalf("could not expose class: %v", err)
	}

	mainFileContent := `
	my_class = MyClass.new(MyClass.new_name, 0)

	my_class.set_name_and_age(my_class.name, 99)

	my_class.age = %v
	`

	mainFile := strings.NewReader(fmt.Sprintf(mainFileContent, expectedAge))

	err = back.Source(mainFile)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if myClass.Name != expectedName {
		t.Errorf("expected name to be '%v', got '%v'", expectedName, myClass.Name)
	}

	if myClass.Age != expectedAge {
		t.Errorf("expected age to be %v, got %v", expectedAge, myClass.Age)
	}
}

func TestGopherBackendShouldExposeClassesWithoutStaticFieldsNorMethods(t *testing.T) {
	t.Parallel()

	const (
		expectedName = "Luz Noceda"
		expectedAge  = 15
	)

	back := gopher.New()

	myClass := MyClass{}

	err := back.Expose("my_class", &myClass, &backend.ExposeOptions{
		AsClass: true,
		Handle:  true,
		// Static: reflect.Value{}, // Not passing a `Static` struct must not make expose call fail.
	})
	if err != nil {
		t.Fatalf("could not expose class: %v", err)
	}

	mainFileContent := `
	my_class.name = "%v"
	my_class.age = %v
	`

	mainFile := strings.NewReader(fmt.Sprintf(mainFileContent, expectedName, expectedAge))

	err = back.Source(mainFile)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if myClass.Name != expectedName {
		t.Errorf("expected name to be '%v', got '%v'", expectedName, myClass.Name)
	}

	if myClass.Age != expectedAge {
		t.Errorf("expected age to be %v, got %v", expectedAge, myClass.Age)
	}
}

// Gopher classes use a custom `__index` method that use the per-instance `Env` table to allow setting custom fields
// that are not defined in Go, but if the `Env` table is not initialized as a new table it could make class returning
// values from the global scope (i.e. `my_class.name` would return the value of the variable `name` if defined). This
// test ensures not reintroducing that bug.
func TestGopherBackendShouldImplementIndexMethodCorrectly(t *testing.T) {
	t.Parallel()

	back := gopher.New()

	expected := MyClass{
		Name: "Amity Blight",
		Age:  15,
	}

	err := back.Expose("expected", &expected, &backend.ExposeOptions{
		AsClass: true,
		Handle:  true,
		Static:  reflect.Zero(reflect.TypeFor[struct{}]()),
	})
	if err != nil {
		t.Fatalf("could not expose class: %v", err)
	}

	var got MyClass

	err = back.Expose("got", &got, &backend.ExposeOptions{
		Handle:  true,
		AsClass: true,
		Static:  reflect.Zero(reflect.TypeFor[struct{}]()),
	})
	if err != nil {
		t.Fatalf("could not expose global const: %v", err)
	}

	err = back.Expose("name", new("fake name"), nil)
	if err != nil {
		t.Fatalf("could not expose fake name: %v", err)
	}

	mainFileContent := strings.NewReader(`
  got.name = expected.name
	got.age = expected.age
	`)

	err = back.Source(mainFileContent)
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if got.Name != expected.Name {
		t.Errorf("expected name to be '%v', got '%v'", expected.Name, got.Name)
	}

	if got.Age != expected.Age {
		t.Errorf("expected age to be %v, got %v", expected.Age, got.Age)
	}
}

func TestGopherBackendShouldSupportVariadicFunctions(t *testing.T) {
	t.Parallel()

	back := gopher.New()

	greetAll := func(greeting string, names ...string) string {
		return greeting + " " + strings.Join(names[:len(names)-2], ", ") + " and " + names[len(names)-1] + "!"
	}

	names := []string{"Arya", "Sam", "Jossh"}
	greeting := "Hi"

	expected := greetAll(greeting, names...)

	err := back.Expose("greet_all", greetAll, nil)
	if err != nil {
		t.Fatalf("could not expose function: %v", err)
	}

	var got string

	err = back.Expose("got", &got, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose result handle: %v", err)
	}

	var namesArgs string

	for i, name := range names {
		if i == len(names)-1 {
			namesArgs += fmt.Sprintf("%q", name)

			break
		}

		namesArgs += fmt.Sprintf("%q, ", name) //nolint:perfsprint // innefficient, but it's just a test.
	}

	mainFileContent := fmt.Sprintf(`got = greet_all(%q, %v)`, greeting, namesArgs)

	err = back.Source(strings.NewReader(mainFileContent))
	if err != nil {
		t.Fatalf("could not source Lua code: %v", err)
	}

	if expected != got {
		t.Errorf("expected result to be '%v', got '%v'", expected, got)
	}
}

func TestGopherBackendShouldReturnInvalidStructTagErrorEarly(t *testing.T) {
	t.Parallel()

	type WithInvalidTag struct {
		MyField string `luaconf:"these,are,too.many,tag,parts"`
	}

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("error on backend close: %v", err)
		}
	}()

	var myStruct WithInvalidTag

	err := back.Expose("my_struct", &myStruct, &backend.ExposeOptions{Handle: true})
	if !errors.Is(err, backend.ErrInvalidTag) {
		t.Fatalf("expected error to be '%v', got '%v'", backend.ErrInvalidTag, err)
	}
}

func TestGopherBackendShouldSetDeeplyNestedPaths(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	const (
		path     = "my.really.deeply.nested.awesome.path"
		expected = "I Love Slime Rancher"
	)

	var got string

	err := back.Expose(path, &got, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose path: %v", err)
	}

	mainFile := strings.NewReader(fmt.Sprintf("%v = %q", path, expected))

	if err := back.Source(mainFile); err != nil {
		t.Fatalf("could not source Lua configuration: %v", err)
	}

	if got != expected {
		t.Fatalf("expected result to be '%v', got '%v'", expected, got)
	}
}

func TestGopherBackendShouldSetShouldExposeFunctionsAsHandles(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	expectedGreet := func(name string) string {
		return "Hello " + name
	}

	var gotGreet func(string) string

	err := back.Expose("expected", expectedGreet, &backend.ExposeOptions{Handle: false})
	if err != nil {
		t.Fatalf("could not expose path: %v", err)
	}

	err = back.Expose("got", &gotGreet, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose function handle: %v", err)
	}

	const mainFileContent = `
	got = function(name)
		return expected(name)
	end
	`

	mainFile := strings.NewReader(mainFileContent)

	if err := back.Source(mainFile); err != nil {
		t.Fatalf("could not source Lua configuration: %v", err)
	}

	const name = "Arya"

	expectedGreetResult := expectedGreet(name)
	gotGreetResult := gotGreet(name)

	if gotGreetResult != expectedGreetResult {
		t.Fatalf("expected result to be '%v', got '%v'", expectedGreetResult, gotGreetResult)
	}
}

func TestGopherBackendShouldSetShouldExposeVariadicFunctionsAsHandles(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	expectedGreetAll := func(names ...string) string {
		return "Hello " + strings.Join(names, ",")
	}

	var gotGreetAll func(...string) string

	err := back.Expose("expected", expectedGreetAll, &backend.ExposeOptions{Handle: false})
	if err != nil {
		t.Fatalf("could not expose path: %v", err)
	}

	err = back.Expose("got", &gotGreetAll, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose function handle: %v", err)
	}

	const mainFileContent = `
	got = function(...)
		return expected(...)
	end
	`

	mainFile := strings.NewReader(mainFileContent)

	if err := back.Source(mainFile); err != nil {
		t.Fatalf("could not source Lua configuration: %v", err)
	}

	names := []string{"Arya", "Sam", "Mich", "Ana"}

	expectedGreetResult := expectedGreetAll(names...)
	gotGreetResult := gotGreetAll(names...)

	if gotGreetResult != expectedGreetResult {
		t.Fatalf("expected result to be '%v', got '%v'", expectedGreetResult, gotGreetResult)
	}
}

func TestGopherBackendShouldExposeReturn(t *testing.T) {
	t.Parallel()

	back := gopher.New()

	expected := 42

	var got int

	err := back.Expose("", &got, &backend.ExposeOptions{Handle: true})
	if err != nil {
		t.Fatalf("could not expose return value: %v", err)
	}

	mainFile := strings.NewReader(fmt.Sprintf("return %v", expected))

	if err := back.Source(mainFile); err != nil {
		t.Fatalf("could not source Lua: %v", err)
	}

	if got != expected {
		t.Fatalf("expected value to be %v, got %v", expected, got)
	}
}

func TestGopherBackendShouldSourceString(t *testing.T) {
	t.Parallel()

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	const expected = 42

	var got int

	if err := back.Expose("got", &got, &backend.ExposeOptions{Handle: true}); err != nil {
		t.Fatalf("could not expose variable: %v", err)
	}

	if err := back.SourceString(fmt.Sprintf("got = %v", expected)); err != nil {
		t.Fatalf("could not source string: %v", err)
	}

	if got != expected {
		t.Errorf("expected value to be %v, got %v", expected, got)
	}
}

func TestGopherBackendShouldSourceFile(t *testing.T) {
	t.Parallel()

	const expected = 42

	tmpDir := t.TempDir()

	mainFilePath := filepath.Join(tmpDir, "main.lua")

	err := os.WriteFile(mainFilePath, fmt.Appendf(nil, "got = %v", expected), 0o400)
	if err != nil {
		t.Fatalf("could not write test file: %v", err)
	}

	back := gopher.New()
	defer func() {
		if err := back.Close(); err != nil {
			t.Errorf("could not close backend: %v", err)
		}
	}()

	var got int

	if err := back.Expose("got", &got, &backend.ExposeOptions{Handle: true}); err != nil {
		t.Fatalf("could not expose variable: %v", err)
	}

	if err := back.SourceFile(mainFilePath); err != nil {
		t.Fatalf("could not source string: %v", err)
	}

	if got != expected {
		t.Errorf("expected value to be %v, got %v", expected, got)
	}
}

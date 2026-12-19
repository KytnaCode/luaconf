//nolint:dupl // Explicitness over DRY.
package custom_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/backend/custom"
)

func TestExposeTree_ShouldSetValues(t *testing.T) {
	t.Parallel()

	cases := map[string]reflect.Value{
		"true":    reflect.ValueOf(true),
		"false":   reflect.ValueOf(false),
		"int":     reflect.ValueOf(int(325342643)),
		"int64":   reflect.ValueOf(int64(325342643)),
		"int32":   reflect.ValueOf(int32(32534)),
		"int16":   reflect.ValueOf(int16(3243)),
		"int8":    reflect.ValueOf(int8(123)),
		"uint":    reflect.ValueOf(uint(2135)),
		"uint64":  reflect.ValueOf(uint64(13212647)),
		"uint32":  reflect.ValueOf(uint32(777)),
		"uint16":  reflect.ValueOf(uint16(1111)),
		"uint8":   reflect.ValueOf(uint8(255)),
		"float64": reflect.ValueOf(float64(3.1415)),
		"float32": reflect.ValueOf(float32(2.717)),
		"string":  reflect.ValueOf(string("hello world")),
	}

	for name, val := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const path = "my_value"

			tree := custom.NewExposeTree()

			err := tree.SetPath(custom.PathFromString(path), val, nil)
			if err != nil {
				t.Fatalf("could not set value in path: %v", err)
			}

			got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
			if err != nil {
				t.Fatalf("could not get node: %v", err)
			}

			gotValue, ok := got.(*custom.ExposeValueNode)
			if !ok {
				t.Fatalf("expected node to be of type ExposeValueNode: %T", got)
			}

			if !gotValue.Value.Equal(val) {
				t.Fatalf("expected value to be '%v' got '%v'", val.Interface(), gotValue.Value.Interface())
			}
		})
	}
}

func TestExposeTree_ShoulSetPointerValuesAsItsPointingElement(t *testing.T) {
	t.Parallel()

	cases := map[string]reflect.Value{
		"true":    reflect.ValueOf(new(true)),
		"false":   reflect.ValueOf(new(false)),
		"int":     reflect.ValueOf(new(int(325342643))),
		"int64":   reflect.ValueOf(new(int64(325342643))),
		"int32":   reflect.ValueOf(new(int32(32534))),
		"int16":   reflect.ValueOf(new(int16(3243))),
		"int8":    reflect.ValueOf(new(int8(123))),
		"uint":    reflect.ValueOf(new(uint(2135))),
		"uint64":  reflect.ValueOf(new(uint64(13212647))),
		"uint32":  reflect.ValueOf(new(uint32(777))),
		"uint16":  reflect.ValueOf(new(uint16(1111))),
		"uint8":   reflect.ValueOf(new(uint8(255))),
		"float64": reflect.ValueOf(new(float64(3.1415))),
		"float32": reflect.ValueOf(new(float32(2.717))),
		"string":  reflect.ValueOf(new(string("hello world"))),
	}

	for name, val := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const path = "my_value"

			tree := custom.NewExposeTree()

			err := tree.SetPath(custom.PathFromString(path), val, nil)
			if err != nil {
				t.Fatalf("could not set value in path: %v", err)
			}

			got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
			if err != nil {
				t.Fatalf("could not get node: %v", err)
			}

			gotValue, ok := got.(*custom.ExposeValueNode)
			if !ok {
				t.Fatalf("expected node to be of type ExposeValueNode: %T", got)
			}

			if !gotValue.Value.Equal(val.Elem()) {
				t.Fatalf("expected value to be '%v' got '%v'", val.Interface(), gotValue.Value.Interface())
			}
		})
	}
}

func TestExposeTree_ShouldSetNestedValues(t *testing.T) {
	t.Parallel()

	cases := map[string]reflect.Value{
		"true":    reflect.ValueOf(true),
		"false":   reflect.ValueOf(false),
		"int":     reflect.ValueOf(int(325342643)),
		"int64":   reflect.ValueOf(int64(325342643)),
		"int32":   reflect.ValueOf(int32(32534)),
		"int16":   reflect.ValueOf(int16(3243)),
		"int8":    reflect.ValueOf(int8(123)),
		"uint":    reflect.ValueOf(uint(2135)),
		"uint64":  reflect.ValueOf(uint64(13212647)),
		"uint32":  reflect.ValueOf(uint32(777)),
		"uint16":  reflect.ValueOf(uint16(1111)),
		"uint8":   reflect.ValueOf(uint8(255)),
		"float64": reflect.ValueOf(float64(3.1415)),
		"float32": reflect.ValueOf(float32(2.717)),
		"string":  reflect.ValueOf(string("hello world")),
	}

	for name, val := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const path = "my.nested.value"

			tree := custom.NewExposeTree()

			err := tree.SetPath(custom.PathFromString(path), val, nil)
			if err != nil {
				t.Fatalf("could not set value in path: %v", err)
			}

			got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
			if err != nil {
				t.Fatalf("could not get node: %v", err)
			}

			gotValue, ok := got.(*custom.ExposeValueNode)
			if !ok {
				t.Fatalf("expected node to be of type ExposeValueNode: %T", got)
			}

			if !gotValue.Value.Equal(val) {
				t.Fatalf("expected value to be '%v' got '%v'", val.Interface(), gotValue.Value.Interface())
			}
		})
	}
}

func TestExposeTree_ShouldSetStructs(t *testing.T) {
	t.Parallel()

	type Nested struct {
		Hello string
	}

	type MyStruct struct {
		ExposedValue int
		Nested       Nested
		notExposed   uint
	}

	val := reflect.ValueOf(MyStruct{
		ExposedValue: 42,
		notExposed:   57, // My favorite primer number.
		Nested: Nested{
			Hello: "world!",
		},
	})

	const path = "my_struct"

	tree := custom.NewExposeTree()

	err := tree.SetPath(custom.PathFromString(path), val, nil)
	if err != nil {
		t.Errorf("could not set value in path: %v", err)
	}

	got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
	if err != nil {
		t.Fatalf("could not get node: %v", err)
	}

	gotTable, ok := got.(*custom.ExposeTableNode)
	if !ok {
		t.Fatalf("expected node to be of type ExposeTableNode: %T", got)
	}

	if !reflect.DeepEqual(*gotTable.Value, val) {
		t.Fatalf("expected value to be '%v' got '%v'", val.Interface(), gotTable.Value.Interface())
	}
}

func TestExposeTree_ShouldNotSetNotStructValuesToTables(t *testing.T) {
	t.Parallel()

	child := reflect.ValueOf(42)

	path := custom.PathFromString("parent.child")

	tree := custom.NewExposeTree()

	err := tree.SetPath(path, child, nil)
	if err != nil {
		t.Fatalf("could not set value in path: %v", err)
	}

	err = tree.SetPath(path[:len(path)-1], reflect.ValueOf("not struct value"), nil)
	if !errors.Is(err, backend.ErrInvalidValue) {
		t.Errorf("expected error to be '%v': got '%v'", backend.ErrInvalidValue, err)
	}
}

func TestExposeTree_ShouldSetNestedStructs(t *testing.T) {
	t.Parallel()

	type Nested struct {
		Hello string
	}

	type MyStruct struct {
		ExposedValue int
		Nested       Nested
		notExposed   uint
	}

	val := reflect.ValueOf(MyStruct{
		ExposedValue: 42,
		notExposed:   57, // My favorite primer number.
		Nested: Nested{
			Hello: "world!",
		},
	})

	const path = "my.nested.struct"

	tree := custom.NewExposeTree()

	err := tree.SetPath(custom.PathFromString(path), val, nil)
	if err != nil {
		t.Errorf("could not set value in path: %v", err)
	}

	got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
	if err != nil {
		t.Fatalf("could not get node: %v", err)
	}

	gotTable, ok := got.(*custom.ExposeTableNode)
	if !ok {
		t.Fatalf("expected node to be of type ExposeTableNode: %T", got)
	}

	if !reflect.DeepEqual(*gotTable.Value, val) {
		t.Fatalf("expected value to be '%v' got '%v'", val.Interface(), gotTable.Value.Interface())
	}
}

func TestExposeTree_ShouldSetFunctions(t *testing.T) {
	t.Parallel()

	myFunc := func(name string) string {
		return "Hello " + name
	}

	val := reflect.ValueOf(myFunc)

	const path = "my_func"

	tree := custom.NewExposeTree()

	err := tree.SetPath(custom.PathFromString(path), val, nil)
	if err != nil {
		t.Errorf("could not set value in path: %v", err)
	}

	got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
	if err != nil {
		t.Fatalf("could not get node: %v", err)
	}

	gotFunc, ok := got.(*custom.ExposeFunctionNode)
	if !ok {
		t.Fatalf("expected node to be of type %T: %T", custom.ExposeFunctionNode{}, got)
	}

	const name = "Luz Noceda"

	expectedResult := myFunc(name)

	gotResult := gotFunc.Value.Call([]reflect.Value{reflect.ValueOf(name)})[0].String()

	if expectedResult != gotResult {
		t.Fatalf("expected function result when called with '%v' to be '%v' got '%v'", name, expectedResult, gotResult)
	}
}

func TestExposeTree_ShouldSetNestedFunctions(t *testing.T) {
	t.Parallel()

	myFunc := func(name string) string {
		return "Hello " + name
	}

	val := reflect.ValueOf(myFunc)

	const path = "my.nested.func"

	tree := custom.NewExposeTree()

	err := tree.SetPath(custom.PathFromString(path), val, nil)
	if err != nil {
		t.Errorf("could not set value in path: %v", err)
	}

	got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
	if err != nil {
		t.Fatalf("could not get node: %v", err)
	}

	gotFunc, ok := got.(*custom.ExposeFunctionNode)
	if !ok {
		t.Fatalf("expected node to be of type %T: %T", custom.ExposeFunctionNode{}, got)
	}

	const name = "Luz Noceda"

	expectedResult := myFunc(name)

	gotResult := gotFunc.Value.Call([]reflect.Value{reflect.ValueOf(name)})[0].String()

	if expectedResult != gotResult {
		t.Fatalf("expected function result when called with '%v' to be '%v' got '%v'", name, expectedResult, gotResult)
	}
}

func TestExposeTree_ShouldSetExposeOptions(t *testing.T) {
	t.Parallel()

	greet := func(_ string) string {
		return "idc who you are, fy"
	}

	cases := map[string]reflect.Value{
		"true":    reflect.ValueOf(true),
		"false":   reflect.ValueOf(false),
		"int":     reflect.ValueOf(int(325342643)),
		"int64":   reflect.ValueOf(int64(325342643)),
		"int32":   reflect.ValueOf(int32(32534)),
		"int16":   reflect.ValueOf(int16(3243)),
		"int8":    reflect.ValueOf(int8(123)),
		"uint":    reflect.ValueOf(uint(2135)),
		"uint64":  reflect.ValueOf(uint64(13212647)),
		"uint32":  reflect.ValueOf(uint32(777)),
		"uint16":  reflect.ValueOf(uint16(1111)),
		"uint8":   reflect.ValueOf(uint8(255)),
		"float64": reflect.ValueOf(float64(3.1415)),
		"float32": reflect.ValueOf(float32(2.717)),
		"string":  reflect.ValueOf(string("hello world")),
		"struct":  reflect.ValueOf(struct{}{}),
		"func":    reflect.ValueOf(greet),
	}

	for name, val := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const path = "my_value"

			opts := &backend.ExposeOptions{
				AsClass: true,
			}

			tree := custom.NewExposeTree()

			err := tree.SetPath(custom.PathFromString(path), val, opts)
			if err != nil {
				t.Fatalf("could not set value in path: %v", err)
			}

			got, err := custom.NodeGetPath(tree, custom.PathFromString(path))
			if err != nil {
				t.Fatalf("could not get node: %v", err)
			}

			var gotOpts *backend.ExposeOptions

			switch g := got.(type) {
			case *custom.ExposeTableNode:
				gotOpts = g.Options
			case *custom.ExposeFunctionNode:
				gotOpts = g.Options
			case *custom.ExposeValueNode:
				gotOpts = g.Options
			default:
				t.Fatalf("unexpected node type: %T", g)
			}

			if gotOpts == nil {
				t.Fatal("expected non-nil options")
			}

			if !reflect.DeepEqual(*opts, *gotOpts) {
				t.Fatalf("expected options to be '%v' got '%v'", *opts, *gotOpts)
			}
		})
	}
}

func TestExposeTree_ShouldNotAllowRootValues(t *testing.T) {
	t.Parallel()

	tree := custom.NewExposeTree()

	err := tree.SetPath(custom.PathFromString(""), reflect.ValueOf(42), nil)
	if !errors.Is(err, backend.ErrNoRootNode) {
		t.Fatalf("expected error to be '%v', got '%v'", backend.ErrNoRootNode, err)
	}
}

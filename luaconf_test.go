//nolint:err113,dupl // err113: Allow dynamic errors on tests. dupl: Prefer explictness over DRY in tests.
package luaconf_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/kytnacode/luaconf"
	"github.com/kytnacode/luaconf/backend"
)

type TestBackend struct {
	doStrErrors    map[string]error
	doFileErrors   map[string]error
	doReaderErrors map[io.Reader]error
	exposeErrors   map[string]error
	sourceError    error
}

func (b *TestBackend) DoString(luaCode string) error {
	return b.doStrErrors[luaCode]
}

func (b *TestBackend) DoFile(path string) error {
	return b.doFileErrors[path]
}

func (b *TestBackend) DoReader(r io.Reader) error {
	return b.doReaderErrors[r]
}

func (b *TestBackend) Expose(path string, _ any, _ *backend.ExposeOptions) error {
	return b.exposeErrors[path]
}

func (b *TestBackend) Source(_ io.Reader) error {
	return b.sourceError
}

type TestBackendWithoutCustomExecutors struct {
	Inner *TestBackend
}

func (b *TestBackendWithoutCustomExecutors) DoString(luaCode string) error {
	return b.Inner.DoString(luaCode)
}

func (b *TestBackendWithoutCustomExecutors) Expose(path string, val any, opts *backend.ExposeOptions) error {
	return b.Inner.Expose(path, val, opts)
}

func (b *TestBackendWithoutCustomExecutors) Source(r io.Reader) error {
	return b.Inner.Source(r)
}

func exposeSlice(t *testing.T, c *luaconf.Context, path string, slice reflect.Value) {
	t.Helper()

	if slice.Elem().Len() == 0 {
		c.ExposeSlice(path, &[]int{}, nil)

		return
	}

	switch slice.Type().Elem().Elem().Kind() {
	case reflect.Bool:
		c.ExposeSlice(path, slice.Interface().(*[]bool), nil)
	case reflect.Int:
		c.ExposeSlice(path, slice.Interface().(*[]int), nil)
	case reflect.Int64:
		c.ExposeSlice(path, slice.Interface().(*[]int64), nil)
	case reflect.Int32:
		c.ExposeSlice(path, slice.Interface().(*[]int32), nil)
	case reflect.Int16:
		c.ExposeSlice(path, slice.Interface().(*[]int16), nil)
	case reflect.Int8:
		c.ExposeSlice(path, slice.Interface().(*[]int8), nil)
	case reflect.Float64:
		c.ExposeSlice(path, slice.Interface().(*[]float64), nil)
	case reflect.Float32:
		c.ExposeSlice(path, slice.Interface().(*[]float32), nil)
	case reflect.String:
		c.ExposeSlice(path, slice.Interface().(*[]string), nil)
	default:
		t.Fatalf("unsupported slice type: %v", slice.Type())
	}
}

func TestContext_DoStringShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	luaCode := "local hello = \"world\""

	mainReader := strings.NewReader("print(hello)")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		doStrErrors: map[string]error{luaCode: expectedErr},
	}

	c := luaconf.New(testBackend)

	c.DoString(luaCode)

	err := c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error to be '%v' got '%v'", expectedErr, err)
	}
}

func TestContext_DoFileShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	luaCode := "local hello = \"world\""

	pth := path.Join(t.TempDir(), "file.lua")

	err := os.WriteFile(pth, []byte(luaCode), os.ModeAppend)
	if err != nil {
		t.Fatalf("could not write test file: %v", err)
	}

	mainReader := strings.NewReader("print(hello)")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		doFileErrors: map[string]error{pth: expectedErr},
	}

	c := luaconf.New(testBackend)

	c.DoFile(pth)

	err = c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error to be '%v' got '%v'", expectedErr, err)
	}
}

func TestContext_DoFileShouldUseFallbackImplementation(t *testing.T) {
	t.Parallel()

	luaCode := "local hello = \"world\""

	pth := path.Join(t.TempDir(), "file.lua")

	err := os.WriteFile(pth, []byte(luaCode), 0o400)
	if err != nil {
		t.Fatalf("could not write test file: %v", err)
	}

	mainReader := strings.NewReader("print(hello)")

	expectedErr := errors.New("test error")

	testBackend := &TestBackendWithoutCustomExecutors{
		Inner: &TestBackend{
			// As we not expose a `DoFile` method, Context will call our `DoString` method, so use `doStrErrors`
			// instead of `doFileErrors`.
			doStrErrors: map[string]error{luaCode: expectedErr},
		},
	}

	c := luaconf.New(testBackend)

	c.DoFile(pth)

	err = c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error to be '%v' got '%v'", expectedErr, err)
	}
}

func TestContext_DoReaderShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	luaReader := strings.NewReader("local hello = \"world\"")

	mainReader := strings.NewReader("print(hello)")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		doReaderErrors: map[io.Reader]error{luaReader: expectedErr},
	}

	c := luaconf.New(testBackend)

	c.DoReader(luaReader)

	err := c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error to be '%v' got '%v'", expectedErr, err)
	}
}

func TestContext_DoReaderShouldUseFallbackImplementation(t *testing.T) {
	t.Parallel()

	luaCode := "local hello = \"world\""

	luaReader := strings.NewReader(luaCode)

	mainReader := strings.NewReader("print(hello)")

	expectedErr := errors.New("test error")

	testBackend := &TestBackendWithoutCustomExecutors{
		Inner: &TestBackend{
			// As we not expose a `DoReader` method, Context will call our `DoString` method, so use `doStrErrors`
			// instead of `doReaderErrors`.
			doStrErrors: map[string]error{luaCode: expectedErr},
		},
	}

	c := luaconf.New(testBackend)

	c.DoReader(luaReader)

	err := c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error to be '%v' got '%v'", expectedErr, err)
	}
}

func TestContext_ExposeObjShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	const expectedErrorsNum = 3

	const (
		pathCustom         = "my.path"
		pathNotImplemented = "not.implemented"
		pathInvalidTag     = "invalid.tag"
	)

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		exposeErrors: map[string]error{
			pathCustom:         expectedErr,
			pathNotImplemented: backend.ErrNotImplemented,
			pathInvalidTag:     backend.ErrInvalidTag,
		},
	}

	c := luaconf.New(testBackend)

	var (
		objCustomErr         struct{}
		objNotImplementedErr struct{}
		objInvalidTagErr     struct{}
	)

	c.ExposeObj(pathCustom, &objCustomErr, nil)
	c.ExposeObj(pathNotImplemented, &objNotImplementedErr, nil)
	c.ExposeObj(pathInvalidTag, &objInvalidTagErr, nil)

	err := c.Source(mainReader)

	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", &luaconf.Errors{}, err)
	}

	if len(errs.Errors) != expectedErrorsNum {
		t.Fatalf("expected %v errors, got %v: %v", expectedErrorsNum, len(errs.Errors), errs.Errors)
	}

	for _, err := range errs.Errors {
		exposeErr, ok := errors.AsType[*luaconf.ExposeError](errs.Errors[0])
		if !ok {
			t.Errorf("expected error to be of type '%T', got '%v'", &luaconf.ExposeError{}, err)
		}

		switch exposeErr.Path {
		case pathCustom:
			if exposeErr.Kind != luaconf.ErrKindBackendError {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, expectedErr) {
				t.Errorf("expected error to be '%v', got '%v'", expectedErr, exposeErr.Err)
			}
		case pathNotImplemented:
			if exposeErr.Kind != luaconf.ErrKindNotImplemented {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindNotImplemented, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, backend.ErrNotImplemented) {
				t.Errorf("expected error to be '%v', got '%v'", backend.ErrNotImplemented, exposeErr.Err)
			}
		case pathInvalidTag:
			if exposeErr.Kind != luaconf.ErrKindInvalidTag {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindInvalidTag, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, backend.ErrInvalidTag) {
				t.Errorf("expected error to be '%v', got '%v'", backend.ErrInvalidTag, exposeErr.Err)
			}
		default:
			t.Errorf("unexpected error of kind '%v' at path '%v'", exposeErr.Kind, exposeErr.Path)
		}
	}
}

func TestContext_ExposeObjShouldExpectAPointer(t *testing.T) {
	t.Parallel()

	const path = "my.path"

	mainReader := strings.NewReader("print(hello)")

	testBackend := &TestBackend{}

	c := luaconf.New(testBackend)

	var myObj struct{}

	c.ExposeObj(path, myObj, nil)

	err := c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
	if !ok {
		t.Fatalf("expected error to be a '%T' got '%v'", &luaconf.ExposeError{}, err)
	}

	if exposeErr.Kind != luaconf.ErrKindExpectedPointer {
		t.Errorf("expected error kind to be '%v' got '%v'", luaconf.ErrKindExpectedPointer, exposeErr.Kind)
	}
}

func TestContext_ExposeClassShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	const expectedErrorsNum = 3

	const (
		pathCustom         = "my.path"
		pathNotImplemented = "not.implemented"
		pathInvalidTag     = "invalid.tag"
	)

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		exposeErrors: map[string]error{
			pathCustom:         expectedErr,
			pathNotImplemented: backend.ErrNotImplemented,
			pathInvalidTag:     backend.ErrInvalidTag,
		},
	}

	c := luaconf.New(testBackend)

	var (
		classCustomErr         struct{}
		classNotImplementedErr struct{}
		classInvalidTagErr     struct{}
	)

	c.ExposeClass(pathCustom, &classCustomErr, nil, luaconf.MethodsAll(luaconf.SnakeCase))
	c.ExposeClass(pathNotImplemented, &classNotImplementedErr, nil, luaconf.MethodsAll(luaconf.SnakeCase))
	c.ExposeClass(pathInvalidTag, &classInvalidTagErr, nil, luaconf.MethodsAll(luaconf.SnakeCase))

	err := c.Source(mainReader)

	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", &luaconf.Errors{}, err)
	}

	if len(errs.Errors) != expectedErrorsNum {
		t.Fatalf("expected %v errors, got %v: %v", expectedErrorsNum, len(errs.Errors), errs.Errors)
	}

	for _, err := range errs.Errors {
		exposeErr, ok := errors.AsType[*luaconf.ExposeError](errs.Errors[0])
		if !ok {
			t.Errorf("expected error to be of type '%T', got '%v'", &luaconf.ExposeError{}, err)
		}

		switch exposeErr.Path {
		case pathCustom:
			if exposeErr.Kind != luaconf.ErrKindBackendError {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, expectedErr) {
				t.Errorf("expected error to be '%v', got '%v'", expectedErr, exposeErr.Err)
			}
		case pathNotImplemented:
			if exposeErr.Kind != luaconf.ErrKindNotImplemented {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindNotImplemented, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, backend.ErrNotImplemented) {
				t.Errorf("expected error to be '%v', got '%v'", backend.ErrNotImplemented, exposeErr.Err)
			}
		case pathInvalidTag:
			if exposeErr.Kind != luaconf.ErrKindInvalidTag {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindInvalidTag, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, backend.ErrInvalidTag) {
				t.Errorf("expected error to be '%v', got '%v'", backend.ErrInvalidTag, exposeErr.Err)
			}
		default:
			t.Errorf("unexpected error of kind '%v' at path '%v'", exposeErr.Kind, exposeErr.Path)
		}
	}
}

func TestContext_ExposeClassStaticShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	const expectedErrorsNum = 3

	const (
		pathCustom         = "my.path"
		pathNotImplemented = "not.implemented"
		pathInvalidTag     = "invalid.tag"
	)

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		exposeErrors: map[string]error{
			pathCustom:         expectedErr,
			pathNotImplemented: backend.ErrNotImplemented,
			pathInvalidTag:     backend.ErrInvalidTag,
		},
	}

	c := luaconf.New(testBackend)

	var (
		classCustomErr         struct{}
		classNotImplementedErr struct{}
		classInvalidTagErr     struct{}
	)

	methodExposer := luaconf.MethodsAll(luaconf.SnakeCase)
	staticExposer := luaconf.MethodsAll(luaconf.PascalCase)

	c.ExposeClassStatic(pathCustom, &classCustomErr, nil, methodExposer, staticExposer)
	c.ExposeClassStatic(pathNotImplemented, &classNotImplementedErr, nil, methodExposer, staticExposer)
	c.ExposeClassStatic(pathInvalidTag, &classInvalidTagErr, nil, methodExposer, staticExposer)

	err := c.Source(mainReader)

	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", &luaconf.Errors{}, err)
	}

	if len(errs.Errors) != expectedErrorsNum {
		t.Fatalf("expected %v errors, got %v: %v", expectedErrorsNum, len(errs.Errors), errs.Errors)
	}

	for _, err := range errs.Errors {
		exposeErr, ok := errors.AsType[*luaconf.ExposeError](errs.Errors[0])
		if !ok {
			t.Errorf("expected error to be of type '%T', got '%v'", &luaconf.ExposeError{}, err)
		}

		switch exposeErr.Path {
		case pathCustom:
			if exposeErr.Kind != luaconf.ErrKindBackendError {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, expectedErr) {
				t.Errorf("expected error to be '%v', got '%v'", expectedErr, exposeErr.Err)
			}
		case pathNotImplemented:
			if exposeErr.Kind != luaconf.ErrKindNotImplemented {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindNotImplemented, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, backend.ErrNotImplemented) {
				t.Errorf("expected error to be '%v', got '%v'", backend.ErrNotImplemented, exposeErr.Err)
			}
		case pathInvalidTag:
			if exposeErr.Kind != luaconf.ErrKindInvalidTag {
				t.Errorf("expected kind of error to be '%v', got '%v'", luaconf.ErrKindInvalidTag, exposeErr.Kind)
			}

			if !errors.Is(exposeErr.Err, backend.ErrInvalidTag) {
				t.Errorf("expected error to be '%v', got '%v'", backend.ErrInvalidTag, exposeErr.Err)
			}
		default:
			t.Errorf("unexpected error of kind '%v' at path '%v'", exposeErr.Kind, exposeErr.Path)
		}
	}
}

func TestContext_ExposeValShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	cases := map[string]any{
		"bool-true":  true,
		"bool-false": false,
		"int":        int(32),
		"int64":      int64(2623),
		"int32":      int32(23),
		"int16":      int16(128),
		"int8":       int8(24),
		"flaot64":    float64(3.1416),
		"float32":    float32(2.717),
		"string":     "hello world",
	}

	for name, val := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const path = "my.path"

			mainReader := strings.NewReader("print(\"hello world\")")

			expectedErr := errors.New("test error")

			testBackend := &TestBackend{
				exposeErrors: map[string]error{
					path: expectedErr,
				},
			}

			c := luaconf.New(testBackend)

			switch v := val.(type) {
			case bool:
				c.ExposeVal(path, &v)
			case int:
				c.ExposeVal(path, &v)
			case int64:
				c.ExposeVal(path, &v)
			case int32:
				c.ExposeVal(path, &v)
			case int16:
				c.ExposeVal(path, &v)
			case int8:
				c.ExposeVal(path, &v)
			case float64:
				c.ExposeVal(path, &v)
			case float32:
				c.ExposeVal(path, &v)
			case string:
				c.ExposeVal(path, &v)
			}

			err := c.Source(mainReader)
			if err == nil {
				t.Error("expected a non-nil error")
			}

			errs, ok := errors.AsType[*luaconf.Errors](err)
			if !ok {
				t.Fatalf("expected error to be of type '%T', got '%v'", errs, err)
			}

			if len(errs.Errors) != 1 {
				t.Fatalf("expected exactly one error, got %v: %v", len(errs.Errors), errs.Errors)
			}

			exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
			if !ok {
				t.Fatalf("expected error to be of type '%T', got '%v'", exposeErr, err)
			}

			if exposeErr.Path != path {
				t.Errorf("expected path to be '%v', got '%v'", path, exposeErr.Path)
			}

			if exposeErr.Kind != luaconf.ErrKindBackendError {
				t.Errorf("expected error kind to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
			}

			if !reflect.ValueOf(exposeErr.Value).Elem().Equal(reflect.ValueOf(val)) {
				t.Errorf("expected value to be %T(%v), got %T(%v)", val, val, exposeErr.Value, exposeErr.Value)
			}
		})
	}
}

func TestContext_ExposeSliceShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	cases := map[string]reflect.Value{
		"bool":    reflect.ValueOf(&[]bool{true, false}),
		"int":     reflect.ValueOf(&[]int{32, 33, 34}),
		"int64":   reflect.ValueOf(&[]int64{745, 2426, 77, 7777}),
		"int32":   reflect.ValueOf(&[]int32{1, 2, 3, 4, 5}),
		"int16":   reflect.ValueOf(&[]int16{1, 1, 2, 3, 5, 8, 13}),
		"int8":    reflect.ValueOf(&[]int8{1, 0, 0, 1}),
		"float64": reflect.ValueOf(&[]float64{3., 0.1, 0.04, 0.001, 0.0005}),
		"float32": reflect.ValueOf(&[]float32{2., 0.7, 0.01, 0.007}),
		"string":  reflect.ValueOf(&[]string{"hello", "world"}),
	}

	for name, val := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const path = "my.path"

			mainReader := strings.NewReader("print(\"hello world\")")

			expectedErr := errors.New("test error")

			testBackend := &TestBackend{
				exposeErrors: map[string]error{
					path: expectedErr,
				},
			}

			c := luaconf.New(testBackend)

			exposeSlice(t, c, path, val)

			err := c.Source(mainReader)

			errs, ok := errors.AsType[*luaconf.Errors](err)
			if !ok {
				t.Fatalf("expected error to be of type '%T', got '%v'", errs, err)
			}

			if len(errs.Errors) != 1 {
				t.Fatalf("expected exactly one error, got %v: %v", len(errs.Errors), errs.Errors)
			}

			exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
			if !ok {
				t.Fatalf("expected error to be of type '%T', got '%v'", exposeErr, err)
			}

			if exposeErr.Path != path {
				t.Errorf("expected path to be '%v', got '%v'", path, exposeErr.Path)
			}

			if exposeErr.Kind != luaconf.ErrKindBackendError {
				t.Errorf("expected error kind to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
			}

			if !reflect.DeepEqual(exposeErr.Value, val.Interface()) {
				t.Errorf(
					"expected value to be %T(%v), got %T(%v)",
					val.Interface(),
					val.Interface(),
					exposeErr.Value,
					exposeErr.Value,
				)
			}
		})
	}
}

func TestContext_ExposeConstShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	const path = "my.path"

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		exposeErrors: map[string]error{
			path: expectedErr,
		},
	}

	c := luaconf.New(testBackend)

	myConst := 42

	c.ExposeConst(path, myConst)

	err := c.Source(mainReader)

	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", errs, err)
	}

	if len(errs.Errors) != 1 {
		t.Fatalf("expected exactly one error, got %v: %v", len(errs.Errors), errs.Errors)
	}

	exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", exposeErr, err)
	}

	if exposeErr.Path != path {
		t.Errorf("expected path to be '%v', got '%v'", path, exposeErr.Path)
	}

	if exposeErr.Kind != luaconf.ErrKindBackendError {
		t.Errorf("expected error kind to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
	}
}

func TestContext_ExposeFuncShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	const path = "my.path"

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErr := errors.New("test error")

	testBackend := &TestBackend{
		exposeErrors: map[string]error{
			path: expectedErr,
		},
	}

	c := luaconf.New(testBackend)

	myFunc := func(name string) string {
		return fmt.Sprintf("hello %v", name)
	}

	c.ExposeFunc(path, myFunc)

	err := c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	errs, ok := errors.AsType[*luaconf.Errors](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", errs, err)
	}

	if len(errs.Errors) != 1 {
		t.Fatalf("expected exactly one error, got %v: %v", len(errs.Errors), errs.Errors)
	}

	exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
	if !ok {
		t.Fatalf("expected error to be of type '%T', got '%v'", exposeErr, err)
	}

	if exposeErr.Path != path {
		t.Errorf("expected path to be '%v', got '%v'", path, exposeErr.Path)
	}

	if exposeErr.Kind != luaconf.ErrKindBackendError {
		t.Errorf("expected error kind to be '%v', got '%v'", luaconf.ErrKindBackendError, exposeErr.Kind)
	}
}

func TestContext_ExposeFuncShouldExpectAFunction(t *testing.T) {
	t.Parallel()

	const path = "my.path"

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErrKind := luaconf.ErrKindExpectedFunction

	testBackend := &TestBackend{}

	c := luaconf.New(testBackend)

	nonFunc := "Diana Cavendish"

	c.ExposeFunc(path, nonFunc)

	err := c.Source(mainReader)
	if err == nil {
		t.Error("expected a non-nil error")
	}

	exposeErr, ok := errors.AsType[*luaconf.ExposeError](err)
	if !ok {
		t.Fatalf("expected error to be '%v' got '%v'", expectedErrKind, err)
	}

	if exposeErr.Kind != expectedErrKind {
		t.Errorf("expected error kind to be '%s' got '%s'", expectedErrKind, exposeErr.Kind)
	}
}

func TestContext_SourceShouldReturnBackendErrors(t *testing.T) {
	t.Parallel()

	const path = "my.path"

	mainReader := strings.NewReader("print(\"hello world\")")

	expectedErr := errors.New("test source error")

	testBackend := &TestBackend{
		sourceError: expectedErr,
	}

	c := luaconf.New(testBackend)

	c.ExposeConst(path, "value")

	err := c.Source(mainReader)
	if err == nil {
		t.Fatal("expected a non-nil error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error to be '%v' got '%v'", expectedErr, err)
	}
}

func TestContextShouldCallMultipleMethodsWithoutError(t *testing.T) {
	t.Parallel()

	mainReader := strings.NewReader("print(\"hello world\")")

	type testObj struct {
		Hello string
		Name  string
	}

	testBackend := &TestBackend{}

	c := luaconf.New(testBackend)

	c.ExposeConst("global,first", "value")
	c.ExposeConst("global.second", 2)

	c.ExposeSlice("global.my_slice", &[]string{"hello", "world"}, nil)

	c.ExposeMap("global.map", &map[string]string{"Diana": "Cavendish", "Luz": "Noceda", "Amity": "Blight"}, nil)

	var myObj testObj

	c.ExposeObj("global.obj", &myObj, nil)

	err := c.Source(mainReader)
	if err != nil {
		t.Fatalf("could not source configuration: %v", err)
	}
}

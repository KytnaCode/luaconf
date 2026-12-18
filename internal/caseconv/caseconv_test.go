package caseconv_test

import (
	"reflect"
	"testing"

	"github.com/kytnacode/luaconf/internal/caseconv"
)

type testCase struct {
	input  string
	snake  string
	pascal string
	camel  string
}

//nolint:gochecknoglobals // never mutated, this way is easier to ensure all test cases are defined for all cases.
var cases = map[string]testCase{
	"Exported": {
		input:  "greet",
		snake:  "greet",
		pascal: "Greet",
		camel:  "greet",
	},
	"unexported-1word": {
		input:  "Greet",
		snake:  "greet",
		pascal: "Greet",
		camel:  "greet",
	},
	"exported-3word": {
		input:  "MySuperFunc",
		snake:  "my_super_func",
		pascal: "MySuperFunc",
		camel:  "mySuperFunc",
	},
	"unexported-3word": {
		input:  "mySuperFunc",
		snake:  "my_super_func",
		pascal: "MySuperFunc",
		camel:  "mySuperFunc",
	},
	"acronym": {
		input:  "ServeHTTP",
		snake:  "serve_http",
		pascal: "ServeHTTP",
		camel:  "serveHttp",
	},
	"acronym-at-start": {
		input:  "JSONMarshal",
		snake:  "json_marshal",
		pascal: "JSONMarshal",
		camel:  "jsonMarshal",
	},
	"acronym-in-the-middle": {
		input:  "IHateXMLWithMySoul",
		snake:  "i_hate_xml_with_my_soul",
		pascal: "IHateXMLWithMySoul",
		camel:  "iHateXmlWithMySoul",
	},
}

func TestSnake(t *testing.T) {
	t.Parallel()

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := caseconv.Snake(data.input)

			if !reflect.DeepEqual(data.snake, got) {
				t.Errorf("expected '%v' to be converted in %v, got '%v'", data.input, data.snake, got)
			}
		})
	}
}

func TestPascal(t *testing.T) {
	t.Parallel()

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := caseconv.Pascal(data.input)

			if !reflect.DeepEqual(data.pascal, got) {
				t.Errorf("expected '%v' to be converted in %v, got '%v'", data.input, data.pascal, got)
			}
		})
	}
}

func TestCamel(t *testing.T) {
	t.Parallel()

	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := caseconv.CamelCase(data.input)

			if !reflect.DeepEqual(data.camel, got) {
				t.Errorf("expected '%v' to be converted in %v, got '%v'", data.input, data.camel, got)
			}
		})
	}
}

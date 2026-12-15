package backend

import (
	"fmt"
	"reflect"
	"strings"
)

// ReadTag reads luaconf struct tag and extract table key name (fallbacks to field's name) and if omitempty or
// omitzero are set. If returned name it's the empty string, the field must be skipped.
//
// Returns an [ErrInvalidTag] error with a malformed tag.
func ReadTag(field reflect.StructField) (name string, omit FieldTagOmit, static bool, err error) {
	tagValue := field.Tag.Get(StructTagName)

	if tagValue == "" {
		return field.Name, OmitDisable, false, nil
	}

	if tagValue == "-" {
		return "", OmitDisable, false, nil
	}

	tagParts := strings.Split(tagValue, StructTagSeparator)

	if len(tagParts) < 1 || len(tagParts) > 3 {
		return "", OmitDisable, false, fmt.Errorf("luaconf tag must have one to three components: %w", ErrInvalidTag)
	}

	name = tagParts[0]
	omit = OmitDisable
	static = false

	if len(tagParts) == 2 {
		switch tagParts[1] {
		case StructTagOmitEmpty:
			omit = OmitEmpty
		case StructTagOmitZero:
			omit = OmitZero
		default:
			omit = OmitDisable
		}
	}

	if len(tagParts) == 3 && tagParts[2] == StructTagStatic {
		static = true
	}

	if name == "" {
		name = field.Name
	}

	return name, omit, static, nil
}

// IsEmpty check if a value is `empty` with empty meaning the same as in [encoding/json].
func IsEmpty(val reflect.Value) bool {
	switch val.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return val.Len() == 0
	case reflect.Bool:
		return !val.Bool()
	case reflect.Int, reflect.Int64, reflect.Int32, reflect.Int16, reflect.Int8:
		return val.Int() == 0
	case reflect.Uint, reflect.Uint64, reflect.Uint32, reflect.Uint16, reflect.Uint8, reflect.Uintptr:
		return val.Uint() == 0
	case reflect.Float64, reflect.Float32:
		return val.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return val.IsNil()
	}

	return false
}

// IsHashable returns true if val is hashable by a map, that is, can be used as a map key.
func IsHashable(val reflect.Value) bool {
	switch val.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.Func:
		return false
	case reflect.Interface:
		return IsHashable(val.Elem())
	case reflect.Struct:
		for _, value := range val.Fields() {
			if !IsHashable(value) {
				return false
			}
		}

		return true
	default:
		return true
	}
}

// FormatFieldName creates a string suitable for debugging of the form `ParentType.FieldName`. Expected parent
// to be a named struct.
func FormatFieldName(parent reflect.Value, field reflect.StructField) string {
	return fmt.Sprintf("%v.%v", parent.Type().Name(), field.Name)
}

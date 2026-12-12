package backend

import "reflect"

// IsNumeric returns true if kind is a supported numeric kind.
//
// It supports:
// * reflect.Int
// * reflect.Int64
// * reflect.Int32
// * reflect.Int16
// * reflect.Int8
// * reflect.Uint
// * reflect.Uint64
// * reflect.Uint32
// * reflect.Uint16
// * reflect.Uint8
// * reflect.Float64
// * reflect.Float32
func IsNumeric(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int,
		reflect.Int64,
		reflect.Int32,
		reflect.Int16,
		reflect.Int8,
		reflect.Uint,
		reflect.Uint64,
		reflect.Uint32,
		reflect.Uint16,
		reflect.Uint8,
		reflect.Float64,
		reflect.Float32:
		return true
	default:
		return false
	}
}

// IsPrimitive returns true if kind is a supported non slice nor map primitive.
//
// It supports same numeric kinds as [IsNumeric] and:
// * reflect.String
// * reflect.Bool
func IsPrimitive(kind reflect.Kind) bool {
	if IsNumeric(kind) {
		return true
	}

	switch kind {
	case reflect.String, reflect.Bool:
		return true
	default:
		return false
	}
}

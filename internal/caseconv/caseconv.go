// Package caseconv implements simple case conversions.
package caseconv

import (
	"strings"
	"unicode"
)

// Snake converts input from PascalCase or camelCase to snake_case.
func Snake(str string) string {
	str = strings.TrimSpace(str)

	var builder strings.Builder

	for i, c := range str[:len(str)-1] {
		builder.WriteRune(unicode.ToLower(c))

		// Add a '_' when next character is uppercase
		if !unicode.IsUpper(c) && unicode.IsUpper(rune(str[i+1])) {
			builder.WriteRune('_')
		}
	}

	builder.WriteByte(str[len(str)-1])

	return builder.String()
}

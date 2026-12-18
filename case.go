package luaconf

import "github.com/kytnacode/luaconf/internal/caseconv"

// CaseConverter is a function that converts a string from Go's style case (camel for unexported, Pascal for exported)
// into another case.
type CaseConverter = caseconv.CaseConverter

// SnakeCase is a [CaseConverter] for snake_case.
func SnakeCase(in string) string {
	return caseconv.Snake(in)
}

// PascalCase is a [CaseConverter] for PascalCase. Keeps acronym in uppercase.
func PascalCase(in string) string {
	return caseconv.Pascal(in)
}

// CamelCase is [CaseConverter] for camelCase. Treats acronym as normal words.
func CamelCase(in string) string {
	return caseconv.CamelCase(in)
}

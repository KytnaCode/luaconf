// Package caseconv implements simple case conversions.
package caseconv

import (
	"strings"
	"unicode"
)

// CaseConverter converts an input in Go's style case (camel for unexported, pascal for exported) into another case.
type CaseConverter func(in string) (out string)

// fromGo converts a Go's style case into a list of words, it recognizes as an acronym words of two or more
// upper case characters before the next word (that is, in 'OSOpen' the word 'OS' is an acronym but in 'IHave', the
// word 'I' is not) and keep it as a single word. All words are converted to lower case but acronyms, that are left in
// uppercase.
//
// Examples
// ServeHTTP -> [server, HTTP].
// HelloWorld -> [hello, world].
// IHave -> [i, have].
func fromGo(str string) []string {
	res := make([]string, 0, len(str)/4)
	str = strings.TrimSpace(str)

	start := 0
	inAcronym := false

	for i, c := range str {
		last := false
		if i == len(str)-1 {
			last = true
		}

		if !last && unicode.IsUpper(c) && unicode.IsUpper(rune(str[i+1])) {
			inAcronym = true
		}

		if inAcronym {
			if last {
				res = append(res, str[start:i+1])

				continue
			}

			if !unicode.IsUpper(c) && unicode.IsUpper(rune(str[i-1])) {
				if i-1-start == 1 {
					res = append(res, strings.ToLower(str[start:i-1]))
					start = i - 1
					inAcronym = false

					continue
				}

				res = append(res, str[start:i-1])
				start = i - 1
				inAcronym = false
			}
		} else if !unicode.IsUpper(c) && (last || unicode.IsUpper(rune(str[i+1]))) {
			res = append(res, strings.ToLower(str[start:i+1]))
			start = i + 1
		}
	}

	return res
}

// Snake is a [CaseConverter] for snake_case.
func Snake(in string) string {
	words := fromGo(in)

	var builder strings.Builder

	for i, word := range words {
		builder.WriteString(strings.ToLower(word))

		if i < len(words)-1 {
			builder.WriteRune('_')
		}
	}

	return builder.String()
}

// Pascal is a [CaseConverter] for PascalCase. Keeps acronym in uppercase.
func Pascal(in string) string {
	words := fromGo(in)

	var b strings.Builder

	for _, word := range words {
		b.WriteRune(unicode.ToUpper(rune(word[0])))

		if len(word) > 1 {
			b.WriteString(word[1:])
		}
	}

	return b.String()
}

// CamelCase is [CaseConverter] for camelCase. Treats acronym as normal words.
func CamelCase(in string) string {
	words := fromGo(in)

	var b strings.Builder

	for i, word := range words {
		if i == 0 {
			b.WriteString(strings.ToLower(word))

			continue
		}

		b.WriteRune(unicode.ToUpper(rune(word[0])))

		if len(word) > 1 {
			b.WriteString(strings.ToLower(word[1:]))
		}
	}

	return b.String()
}

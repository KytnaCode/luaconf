package custom

import (
	"strings"
	"unicode"
)

// PathSeparator is the separator between [Path] segments in string form.
const PathSeparator = "."

// Path represents the path of a Go exposed object.
type Path []string

func (p Path) String() string {
	return strings.Join(p, PathSeparator)
}

// EmptyPath returns the empty path.
func EmptyPath() Path {
	return Path([]string{})
}

// PathFromString returns a [Path] from its string form.
//
// Example:
//
//	path := PathFromString("my.multiple.segment.path")
func PathFromString(str string) Path {
	if str == "" {
		return EmptyPath()
	}

	withoutSpaces := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}

		return r
	}, str)

	return Path(strings.Split(withoutSpaces, PathSeparator))
}

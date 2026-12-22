package ps

import (
	"strings"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/runner"
)

// init contributes the string comparisons to stdlib.Register.

func registerStringCompare(rt *runner.Runtime) {
	// strcmp compares $string1 and $string2 byte by byte, answering a
	// negative number when $string1 sorts first, a positive one when it sorts
	// last, and 0 when they are equal.
	rt.RegisterFunc("strcmp", func(string1, string2 string) int64 {
		return compareBytes(string1, string2, wholeString, false)
	})
	// strcasecmp compares $string1 and $string2 byte by byte with the ASCII
	// letters folded to lower case, answering a negative number, a positive
	// one, or 0 as strcmp does; it compares a byte above 127 unfolded and the
	// folding does not reach an accented letter.
	rt.RegisterFunc("strcasecmp", func(string1, string2 string) int64 {
		return compareBytes(string1, string2, wholeString, true)
	})
	// strncmp compares at most $length leading bytes of $string1 and $string2
	// as strcmp does; a $length past the end of both compares the bytes
	// present. A negative one compares nothing and answers 0.
	rt.RegisterFunc("strncmp", func(string1, string2 string, length int64) int64 {
		return compareBytes(string1, string2, clampLength(length), false)
	})
	// strncasecmp compares at most $length leading bytes of $string1 and
	// $string2 as strcasecmp does. A $length past the end or below zero reads
	// the same way.
	rt.RegisterFunc("strncasecmp", func(string1, string2 string, length int64) int64 {
		return compareBytes(string1, string2, clampLength(length), true)
	})
	// version_compare compares $version1 and $version2 under PHP's version ordering and, with $operator, tests the comparison.
	rt.RegisterFunc("version_compare", phpVersionCompare)
}

type versionCompareError struct {
	message string
}

func (e *versionCompareError) Error() string { return e.message }

func (e *versionCompareError) ThrowableClass() string { return "ValueError" }

var versionSpecialForms = []struct {
	name string
	rank int
}{
	{"dev", 0},
	{"alpha", 1},
	{"a", 1},
	{"beta", 2},
	{"b", 2},
	{"RC", 3},
	{"rc", 3},
	{"pl", 6},
	{"p", 6},
}

const versionMissingRank = 4

func phpVersionCompare(version1, version2 string, operator ...any) (any, error) {
	result := compareVersionStrings(version1, version2)
	if len(operator) == 0 {
		return int64(result), nil
	}
	op := phpval.String(operator[0])
	switch op {
	case "<", "lt":
		return result < 0, nil
	case "<=", "le":
		return result <= 0, nil
	case ">", "gt":
		return result > 0, nil
	case ">=", "ge":
		return result >= 0, nil
	case "==", "=", "eq":
		return result == 0, nil
	case "!=", "<>", "ne":
		return result != 0, nil
	}
	return nil, &versionCompareError{message: "version_compare(): Argument #3 ($operator) must be a valid comparison operator"}
}

func compareVersionStrings(version1, version2 string) int {
	parts1 := versionParts(version1)
	parts2 := versionParts(version2)
	n := len(parts1)
	if len(parts2) > n {
		n = len(parts2)
	}
	for i := 0; i < n; i++ {
		part1, present1 := "", i < len(parts1)
		if present1 {
			part1 = parts1[i]
		}
		part2, present2 := "", i < len(parts2)
		if present2 {
			part2 = parts2[i]
		}
		if cmp := compareVersionPart(part1, present1, part2, present2); cmp != 0 {
			return cmp
		}
	}
	return 0
}

func compareVersionPart(part1 string, present1 bool, part2 string, present2 bool) int {
	if !present1 && !present2 {
		return 0
	}
	num1 := present1 && isVersionNumber(part1)
	num2 := present2 && isVersionNumber(part2)
	if num1 && num2 {
		return compareVersionNumbers(part1, part2)
	}
	rank1 := versionPartRank(part1, present1, num1)
	rank2 := versionPartRank(part2, present2, num2)
	switch {
	case rank1 < rank2:
		return -1
	case rank1 > rank2:
		return 1
	}
	return 0
}

func versionPartRank(part string, present, number bool) int {
	if !present {
		return versionMissingRank
	}
	if number {
		return 5
	}
	for _, form := range versionSpecialForms {
		if strings.HasPrefix(part, form.name) {
			return form.rank
		}
	}
	return -1
}

func compareVersionNumbers(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func isVersionNumber(part string) bool {
	if part == "" {
		return false
	}
	for i := 0; i < len(part); i++ {
		if part[i] < '0' || part[i] > '9' {
			return false
		}
	}
	return true
}

func versionParts(version string) []string {
	parts := make([]string, 0, 8)
	start := 0
	for i := 0; i < len(version); i++ {
		c := version[i]
		if c == '.' || c == '-' || c == '_' || c == '+' {
			if i > start {
				parts = append(parts, version[start:i])
			}
			start = i + 1
			continue
		}
		if i > start && isVersionDigit(version[i-1]) != isVersionDigit(c) {
			parts = append(parts, version[start:i])
			start = i
		}
	}
	if start < len(version) {
		parts = append(parts, version[start:])
	}
	return parts
}

func isVersionDigit(c byte) bool { return c >= '0' && c <= '9' }

// wholeString is the limit the unbounded comparisons pass, letting length break a tie.
const wholeString = -1

func clampLength(length int64) int {
	if length < 0 {
		return 0
	}
	// A length wider than any string this process holds clamps to that width;
	// the caller's own lengths bound the loop below.
	if length > int64(int(^uint(0)>>1)) {
		return int(^uint(0) >> 1)
	}
	return int(length)
}

func compareBytes(string1, string2 string, limit int, fold bool) int64 {
	n := len(string1)
	if len(string2) < n {
		n = len(string2)
	}

	bounded := limit != wholeString && limit < n
	if bounded {
		n = limit
	}

	for i := 0; i < n; i++ {
		a := string1[i]
		b := string2[i]
		if fold {
			a = lowerASCII(a)
			b = lowerASCII(b)
		}
		if a != b {
			return int64(a) - int64(b)
		}
	}

	// The compared run agreed. A strncmp that stopped at its limit compares
	// no further, whatever the strings do after it.
	if bounded {
		return 0
	}

	switch {
	case len(string1) < len(string2):
		return -1
	case len(string1) > len(string2):
		return 1
	}
	return 0
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

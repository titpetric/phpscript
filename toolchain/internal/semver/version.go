// Package semver orders release tags.
package semver

import (
	"strconv"
)

// Version is a MAJOR.MINOR.PATCH release.
type Version struct {
	Major int
	Minor int
	Patch int
}

// Parse reads a release tag such as v1.2.3, refusing a prerelease suffix.
func Parse(tag string) (Version, bool) {
	tag = trimV(tag)
	parts := splitDots(tag)
	if len(parts) != 3 {
		return Version{}, false
	}
	values := [3]int{}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || part[0] == '+' || part[0] == '-' {
			return Version{}, false
		}
		values[i] = n
	}
	return Version{Major: values[0], Minor: values[1], Patch: values[2]}, true
}

// Compare orders v against other, answering -1, 0 or 1.
func (v Version) Compare(other Version) int {
	for _, pair := range [][2]int{
		{v.Major, other.Major},
		{v.Minor, other.Minor},
		{v.Patch, other.Patch},
	} {
		if pair[0] < pair[1] {
			return -1
		}
		if pair[0] > pair[1] {
			return 1
		}
	}
	return 0
}

func trimV(tag string) string {
	if tag != "" && (tag[0] == 'v' || tag[0] == 'V') {
		return tag[1:]
	}
	return tag
}

func splitDots(tag string) []string {
	parts := make([]string, 0, 3)
	start := 0
	for i := 0; i < len(tag); i++ {
		if tag[i] == '.' {
			parts = append(parts, tag[start:i])
			start = i + 1
		}
	}
	return append(parts, tag[start:])
}

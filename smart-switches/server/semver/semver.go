// Package semver parses and compares firmware versions of the form
// vMAJOR.MINOR.PATCH (ARCH-005). Pre-release and build suffixes are not part
// of the firmware release scheme and are rejected.
package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a parsed vMAJOR.MINOR.PATCH. The zero value is "unknown".
type Version struct {
	Major, Minor, Patch int
}

// Parse accepts "v1.2.3" or "1.2.3", ignoring surrounding whitespace. It
// returns an error for anything else, including "v1.2" and "1.2.3-rc1".
func Parse(s string) (Version, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")

	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("version %q: want vMAJOR.MINOR.PATCH", s)
	}

	var nums [3]int

	for i, p := range parts {
		if p == "" || strings.TrimLeft(p, "0123456789") != "" {
			return Version{}, fmt.Errorf("version %q: %q is not a number", s, p)
		}

		n, err := strconv.Atoi(p)
		if err != nil {
			return Version{}, fmt.Errorf("version %q: %w", s, err)
		}

		nums[i] = n
	}

	return Version{Major: nums[0], Minor: nums[1], Patch: nums[2]}, nil
}

// Known reports whether v is a real version. An empty, malformed or 0.0.0
// version means unknown.
func (v Version) Known() bool {
	return v != Version{}
}

func (v Version) String() string {
	return fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare returns -1, 0 or 1 as v is less than, equal to or greater than o.
func (v Version) Compare(o Version) int {
	for _, d := range [3]int{v.Major - o.Major, v.Minor - o.Minor, v.Patch - o.Patch} {
		if d < 0 {
			return -1
		}

		if d > 0 {
			return 1
		}
	}

	return 0
}

// Newer reports whether latest is a newer version than installed. It is false
// when either is unknown, so an update is never offered on a guess.
func Newer(latest, installed string) bool {
	l, err := Parse(latest)
	if err != nil || !l.Known() {
		return false
	}

	i, err := Parse(installed)
	if err != nil || !i.Known() {
		return false
	}

	return l.Compare(i) > 0
}

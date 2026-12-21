package update

import (
	"strconv"
	"strings"
)

// The versions of the releases: three numbers, major.minor.patch, with or
// without a "v" before them ("v1.2.0"). A pre-release ("1.2.0-rc1") or
// any other form is not a version a release is offered at (board 120,
// rule 5).

// version is a parsed release version.
type version [3]int

// parseVersion reads "1.2.3" or "v1.2.3"; false for any other form.
func parseVersion(s string) (version, bool) {
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(s), "v"), ".")
	var v version
	if len(parts) != len(v) {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || p[0] == '-' || p[0] == '+' || (len(p) > 1 && p[0] == '0') {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// Clean is a version as the app shows it, "1.2.3"; "" when s is not one.
func Clean(s string) string {
	v, ok := parseVersion(s)
	if !ok {
		return ""
	}
	return strconv.Itoa(v[0]) + "." + strconv.Itoa(v[1]) + "." + strconv.Itoa(v[2])
}

// Newer says whether candidate is a version above current. A candidate
// that is not a version is never newer; a current that is not one (a
// development build) is older than any version.
func Newer(candidate, current string) bool {
	c, ok := parseVersion(candidate)
	if !ok {
		return false
	}
	have, ok := parseVersion(current)
	if !ok {
		return true
	}
	for i := range c {
		if c[i] != have[i] {
			return c[i] > have[i]
		}
	}
	return false
}

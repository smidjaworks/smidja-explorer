package pack

import (
	"strings"
)

// semantic says whether v is a semantic version as the family's packages
// need one (smidja-marketplace's internal/semver): MAJOR.MINOR.PATCH, numbers
// without leading zeros, an optional pre-release of [0-9A-Za-z-] parts, no
// build metadata. Versions side by side and updates compare them.
func semantic(v string) bool {
	if strings.Contains(v, "+") {
		return false
	}
	core, pre, hasPre := strings.Cut(v, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if !number(p) {
			return false
		}
	}
	return !hasPre || preRelease(pre)
}

// number: digits, no leading zero.
func number(p string) bool {
	if p == "" || len(p) > 1 && p[0] == '0' {
		return false
	}
	return strings.Trim(p, "0123456789") == ""
}

// preRelease: dot-separated parts, none empty, of [0-9A-Za-z-].
func preRelease(pre string) bool {
	for _, id := range strings.Split(pre, ".") {
		if id == "" {
			return false
		}
		for _, r := range id {
			if r != '-' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
				return false
			}
		}
	}
	return true
}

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

// Semantic says whether v is a semantic version as a package's manifest
// needs one.
func Semantic(v string) bool { return semantic(v) }

// Older says whether version a is before b: semantic versions (the
// package's), their numbers compared as numbers, a pre-release before its
// release. ok is false when either is not semantic: neither is older.
func Older(a, b string) (older, ok bool) {
	if !semantic(a) || !semantic(b) {
		return false, false
	}
	return compareVersions(a, b) < 0, true
}

// compareVersions orders two semantic versions.
func compareVersions(a, b string) int {
	coreA, preA, _ := strings.Cut(a, "-")
	coreB, preB, _ := strings.Cut(b, "-")
	if c := compareDotted(coreA, coreB); c != 0 {
		return c
	}
	switch {
	case preA == preB:
		return 0
	case preA == "":
		return 1
	case preB == "":
		return -1
	}
	return compareDotted(preA, preB)
}

// compareDotted orders dotted parts: numbers by value, before words.
func compareDotted(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(pa), len(pb)) {
		if c := comparePart(pa[i], pb[i]); c != 0 {
			return c
		}
	}
	return len(pa) - len(pb)
}

// comparePart orders one part: numbers by value, before words; words by
// their bytes.
func comparePart(a, b string) int {
	na, nb := number(a), number(b)
	switch {
	case na && nb:
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	case na:
		return -1
	case nb:
		return 1
	}
	return strings.Compare(a, b)
}

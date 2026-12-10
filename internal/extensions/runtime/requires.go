package runtime

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadRequires: a requires that is not bounds on dotted numbers.
var ErrBadRequires = errors.New("runtime: requires is not bounds on dotted numbers")

// Version is a dotted number, "20.11.0" as [20 11 0]. Missing parts count
// as 0: 18 is 18.0.0.
type Version []int

// ParseVersion reads a dotted number; not ok for anything else.
func ParseVersion(s string) (Version, bool) {
	parts := strings.Split(s, ".")
	v := make(Version, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p == "" || p[0] == '+' {
			return nil, false
		}
		v[i] = n
	}
	return v, true
}

// Compare is -1, 0 or 1 as v is below, equal to or above w.
func (v Version) Compare(w Version) int {
	for i := range max(len(v), len(w)) {
		a, b := part(v, i), part(w, i)
		if a != b {
			if a < b {
				return -1
			}
			return 1
		}
	}
	return 0
}

func part(v Version, i int) int {
	if i < len(v) {
		return v[i]
	}
	return 0
}

func (v Version) String() string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ".")
}

// bound is one comparison of a requires: ">=", ">", "<=", "<" or "=".
type bound struct {
	op string
	v  Version
}

// Requires are the bounds a version must meet, all of them.
type Requires []bound

// ops are the comparisons, the two-letter ones first so ">=" is not read
// as ">".
var ops = []string{">=", "<=", "==", ">", "<", "="}

// ParseRequires reads bounds separated by spaces or commas: ">=18",
// ">=3.10 <4", ">=1.2,<2". Empty is no bound.
func ParseRequires(s string) (Requires, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' })
	var out Requires
	for _, f := range fields {
		b, ok := parseBound(f)
		if !ok {
			return nil, ErrBadRequires
		}
		out = append(out, b)
	}
	return out, nil
}

func parseBound(f string) (bound, bool) {
	for _, op := range ops {
		if rest, ok := strings.CutPrefix(f, op); ok {
			v, ok := ParseVersion(rest)
			return bound{op: op, v: v}, ok
		}
	}
	return bound{}, false
}

// Within says whether v meets every bound; when it does not, low says
// whether it is too old (below a bound) rather than too new.
func (r Requires) Within(v Version) (ok, low bool) {
	for _, b := range r {
		c := v.Compare(b.v)
		if !b.holds(c) {
			return false, c < 0 || (c == 0 && b.op == ">")
		}
	}
	return true, false
}

func (b bound) holds(c int) bool {
	switch b.op {
	case ">=":
		return c >= 0
	case ">":
		return c > 0
	case "<=":
		return c <= 0
	case "<":
		return c < 0
	default: // "=" and "=="
		return c == 0
	}
}

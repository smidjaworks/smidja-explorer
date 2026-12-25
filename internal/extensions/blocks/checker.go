package blocks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"reflib/internal/extensions"
)

// refVerdict is what the library said of a ref.
type refVerdict byte

const (
	refAbsent refVerdict = iota
	refShown
	refOutside
)

// answers are the library's answers to the first pass's questions.
type answers struct {
	refs map[int64]refVerdict
	tags map[string]bool
}

// checker checks one view. Without answers it is the first pass: every ref
// passes and is gathered, as is every tag name.
type checker struct {
	env      Env
	answers  *answers
	refs     map[int64]bool
	tags     map[string]bool
	problems []extensions.Problem
	ids      map[string]bool
	count    int
	primary  bool // the view has its one primary button
	notices  int  // the tool's notices, those of the app's own apart
	apart    int  // the bytes counted apart from the view's (wireSize)
	images   int
}

func newChecker(env Env, a *answers) *checker {
	return &checker{env: env, answers: a, refs: map[int64]bool{}, tags: map[string]bool{}, ids: map[string]bool{}}
}

// resolve asks the library once about every ref and tag name gathered.
func (c *checker) resolve() *answers {
	refs := slices.Sorted(maps.Keys(c.refs))
	lib, scope := ask(c.env.Library, refs), ask(c.env.Scope, refs)
	a := &answers{refs: map[int64]refVerdict{}, tags: ask(c.env.Tags, slices.Sorted(maps.Keys(c.tags)))}
	for _, r := range refs {
		switch {
		case !lib[r]:
			a.refs[r] = refAbsent
		case !scope[r]:
			a.refs[r] = refOutside
		default:
			a.refs[r] = refShown
		}
	}
	return a
}

// ask calls f, a nil f answering no to all.
func ask[K comparable](f func([]K) map[K]bool, keys []K) map[K]bool {
	if f == nil || len(keys) == 0 {
		return map[K]bool{}
	}
	return f(keys)
}

// maxProblems is the most problems kept of a view: a reply full of junk
// would otherwise weigh many times itself in them.
const maxProblems = 1000

// problem notes one thing left out or mended.
func (c *checker) problem(path, format string, args ...any) {
	if len(c.problems) >= maxProblems {
		return
	}
	c.problems = append(c.problems, extensions.Problem{Path: path, Message: fmt.Sprintf(format, args...)})
}

// at is the path of a list's i-th element.
func at(path string, i int) string { return fmt.Sprintf("%s[%d]", path, i) }

// decode reads raw into a T, strictly; a field the app does not know is
// named and ignored, a wrong type leaves the whole out.
func decode[T any](c *checker, path string, raw json.RawMessage) (T, bool) {
	var v T
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	err := d.Decode(&v)
	if err == nil {
		return v, true
	}
	var lenient T
	if json.Unmarshal(raw, &lenient) == nil {
		c.problem(path, "%v; ignored", err)
		return lenient, true
	}
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) && te.Field != "" {
		c.problem(path+"."+te.Field, "got %s, want %s; left out", te.Value, te.Type)
		return v, false
	}
	c.problem(path, "%v; left out", err)
	return v, false
}

// text cleans s: control characters dropped (a line break kept where lines
// says so), cut past max characters with "…".
func (c *checker) text(path, s string, maxLen int, lines bool) string {
	s = clean(s, lines)
	if n := utf8.RuneCountInString(s); n > maxLen {
		c.problem(path, "%d characters, at most %d; cut", n, maxLen)
		s = string([]rune(s)[:maxLen-1]) + "…"
	}
	return s
}

// clean drops control characters; with lines a line break stays.
func clean(s string, lines bool) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\r':
			if lines {
				return '\n'
			}
			return ' '
		case r == '\t':
			return ' '
		case r < 0x20 || (r >= 0x7f && r < 0xa0):
			return -1
		}
		return r
	}, s)
	if !lines {
		s = strings.TrimSpace(s)
	}
	return s
}

// need reports a required text present.
func (c *checker) need(path, s string) bool {
	if s == "" {
		c.problem(path, "required; left out")
		return false
	}
	return true
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

func isID(s string) bool { return idPattern.MatchString(s) }

// id reports a required id well formed.
func (c *checker) id(path, s string) bool {
	if !isID(s) {
		c.problem(path, "%q is not an id; left out", s)
		return false
	}
	return true
}

// optID is an optional id, "" when it is not one.
func (c *checker) optID(path, s string) string {
	if s == "" || isID(s) {
		return s
	}
	c.problem(path, "%q is not an id; dropped", s)
	return ""
}

// enum is s when allowed, else the default ("").
func (c *checker) enum(path, s string, allowed ...string) string {
	if s == "" || slices.Contains(allowed, s) {
		return s
	}
	c.problem(path, "%q is not one of %s; the default is used", s, strings.Join(allowed, ", "))
	return ""
}

// icon is s when the design system has it, else "".
func (c *checker) icon(path, s string) string {
	if s == "" || isIcon(s) {
		return s
	}
	c.problem(path, "no icon %q; drawn without it", s)
	return ""
}

// ref reports a ref shown in this place: in the library, inside the scope.
func (c *checker) ref(path string, r int64) bool {
	if c.answers == nil {
		c.refs[r] = true
		return true
	}
	switch c.answers.refs[r] {
	case refShown:
		return true
	case refOutside:
		c.problem(path, "file %d lies outside the extension's folders; left out", r)
	default:
		c.problem(path, "file %d is not in the library; left out", r)
	}
	return false
}

// optRef is a ref kept when shown, else nil.
func (c *checker) optRef(path string, r *int64) *int64 {
	if r == nil || c.ref(path, *r) {
		return r
	}
	return nil
}

// tag notes a tag name and reports the library has it.
func (c *checker) tag(name string) bool {
	if c.answers == nil {
		c.tags[name] = true
		return true
	}
	return c.answers.tags[name]
}

// cut keeps the first maxLen of xs.
func cut[T any](c *checker, path string, xs []T, maxLen int) []T {
	if len(xs) <= maxLen {
		return xs
	}
	c.problem(path, "%d items, at most %d; the rest left out", len(xs), maxLen)
	return xs[:maxLen]
}

// keep filters xs in place by ok, given each element's first index. It is
// never nil: a list the tool left out reaches the interface as an empty one.
func keep[T any](xs []T, ok func(i int, x *T) bool) []T {
	if xs == nil {
		return []T{}
	}
	out := xs[:0]
	for i := range xs {
		if ok(i, &xs[i]) {
			out = append(out, xs[i])
		}
	}
	return out
}

// unique is a check that each id is met once, named for the problems.
func (c *checker) unique() func(path, id string) bool {
	seen := map[string]bool{}
	return func(path, id string) bool {
		if seen[id] {
			c.problem(path, "%q used twice; left out", id)
			return false
		}
		seen[id] = true
		return true
	}
}

// clamp brings v into [lo, hi], noting a change.
func clamp[T int | float64](c *checker, path string, v, lo, hi T) T {
	if v < lo || v > hi {
		nv := min(max(v, lo), hi)
		c.problem(path, "%v is outside %v to %v; %v used", v, lo, hi, nv)
		return nv
	}
	return v
}

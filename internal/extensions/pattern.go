package extensions

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// compilePattern compiles a pattern of the schema. JSON Schema's patterns
// are ECMA-262; Go's regexp has no lookahead. The schema uses one form of it,
// negative lookaheads at the start (^(?!/)(?!…)…, an icon file that may not
// climb out), so a pattern Go cannot compile is read as that form: it
// matches when the rest does and none of the lookaheads does at the start.
func compilePattern(s string) (jsonschema.Regexp, error) {
	re, err := regexp.Compile(s)
	if err == nil {
		return re, nil
	}
	rest, nots, ok := splitLookaheads(s)
	if !ok {
		return nil, err
	}
	out := &lookahead{src: s}
	if out.rest, err = regexp.Compile("^" + rest); err != nil {
		return nil, err
	}
	for _, n := range nots {
		re, err := regexp.Compile("^(?:" + n + ")")
		if err != nil {
			return nil, err
		}
		out.not = append(out.not, re)
	}
	return out, nil
}

// lookahead is ^(?!A)(?!B)rest: rest matches and neither A nor B at the start.
type lookahead struct {
	src  string
	rest *regexp.Regexp
	not  []*regexp.Regexp
}

func (l *lookahead) String() string { return l.src }

// MatchString says whether s matches.
func (l *lookahead) MatchString(s string) bool {
	for _, n := range l.not {
		if n.MatchString(s) {
			return false
		}
	}
	return l.rest.MatchString(s)
}

// splitLookaheads takes ^(?!A)(?!B)rest apart into rest and [A, B]; ok is
// false for any other form.
func splitLookaheads(s string) (rest string, nots []string, ok bool) {
	rest, ok = strings.CutPrefix(s, "^")
	if !ok {
		return "", nil, false
	}
	for strings.HasPrefix(rest, "(?!") {
		end, err := closingParen(rest)
		if err != nil {
			return "", nil, false
		}
		nots = append(nots, rest[len("(?!"):end])
		rest = rest[end+1:]
	}
	return rest, nots, len(nots) > 0
}

// closingParen is the index of the parenthesis that closes the group s
// starts with, past escapes and character classes.
func closingParen(s string) (int, error) {
	depth, inClass := 0, false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\':
			i++
		case inClass:
			inClass = c != ']'
		case c == '[':
			inClass = true
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return i, nil
			}
		}
	}
	return 0, fmt.Errorf("an unclosed group in %q", s)
}

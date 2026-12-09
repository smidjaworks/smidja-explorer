// Package suite runs a shared test suite over one implementation: the
// library, thumbnail and vector stores' suites and the Files suite each give
// their tests by name and how to open a fresh subject. It imports nothing
// from this module.
//
// The suites are libtest, thumbtest, vectest and filestest; Run runs their
// tests in order of name.
package suite

import (
	"maps"
	"slices"
	"testing"
)

// Tests are a suite's tests by name, each given a fresh subject.
type Tests[S any] map[string]func(t *testing.T, s S)

// Run runs every test of the parts, in order of name and side by side, each
// on a subject of its own from open. A name given twice fails the suite.
func Run[S any](t *testing.T, open func(t *testing.T) S, parts ...Tests[S]) {
	t.Helper()
	run(t, true, open, parts)
}

// RunInOrder is Run one test after another, for a suite that looks at what
// the whole process holds (its goroutines), which tests side by side would
// change under it.
func RunInOrder[S any](t *testing.T, open func(t *testing.T) S, parts ...Tests[S]) {
	t.Helper()
	run(t, false, open, parts)
}

func run[S any](t *testing.T, parallel bool, open func(t *testing.T) S, parts []Tests[S]) {
	t.Helper()
	all := Tests[S]{}
	for _, part := range parts {
		for name, test := range part {
			if _, ok := all[name]; ok {
				t.Fatalf("the test %q is given twice", name)
			}
			all[name] = test
		}
	}
	for _, name := range slices.Sorted(maps.Keys(all)) {
		t.Run(name, func(t *testing.T) {
			if parallel {
				t.Parallel()
			}
			all[name](t, open(t))
		})
	}
}

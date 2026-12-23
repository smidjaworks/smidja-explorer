// Package testkit holds the small helpers the tests of every package
// share, standard library and contracts only: a context with a test's
// actor and one with a bound (testkit.go), the check of an error and the
// comparison of two values with empty equal to nil (testkit.go), a wait
// for a condition with an explicit bound (wait.go), the events a test is
// sent (events.go), the mark of a test that holds only on Windows
// (windows.go), and a constant of the UI's to compare with Go's
// (tsconst.go). Only a _test file or a package of test support
// imports it (depguard test-support); the packages of internal/app below
// apptest (job, scans, counts, event) use it for the helpers apptest
// cannot give them. golden/ compares a test's output with its golden file.
package testkit

import (
	"context"
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// Ctx names an actor, as every caller does: the fakes refuse a call of
// Files without one (ADR 0050 §12).
var Ctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a0-1"})

// CtxWithin is a context that ends after d or with the test, whichever
// comes first: a call that hangs fails the test instead of holding it.
func CtxWithin(t testing.TB, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx
}

// Must fails the test at once on an error.
func Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Same fails unless got and want are deeply equal; an empty slice or map
// is the same as nil.
func Same[T any](t testing.TB, what string, got, want T) {
	t.Helper()
	if empty(got) && empty(want) {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

// empty says v is a slice or a map with nothing in it, or nil.
func empty(v any) bool {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Slice, reflect.Map:
		return r.Len() == 0
	case reflect.Invalid:
		return true
	default:
		return false
	}
}

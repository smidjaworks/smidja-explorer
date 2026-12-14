package testkit

import (
	"testing"
	"time"
)

// poll is how often a wait asks again.
const poll = 5 * time.Millisecond

// Eventually fails unless ok says true within three seconds.
func Eventually(t testing.TB, what string, ok func() bool) {
	t.Helper()
	EventuallyWithin(t, 3*time.Second, what, ok)
}

// EventuallyWithin is Eventually with a wait of its own: a test whose
// condition takes a program's start waits longer. The bound is explicit:
// with no -timeout set, a failing test would otherwise hang for minutes.
func EventuallyWithin(t testing.TB, wait time.Duration, what string, ok func() bool) {
	t.Helper()
	WaitFor(t, wait, what, func() (struct{}, bool) { return struct{}{}, ok() })
}

// WaitFor asks get until it says ok and returns its value, or fails the
// test once wait has passed.
func WaitFor[T any](t testing.TB, wait time.Duration, what string, get func() (T, bool)) T {
	t.Helper()
	for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(poll) {
		if v, ok := get(); ok {
			return v
		}
	}
	t.Fatalf("never: %s", what)
	var zero T
	return zero
}

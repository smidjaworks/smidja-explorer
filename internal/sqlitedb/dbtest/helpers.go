package dbtest

import (
	"context"
	"io"
	"testing"
	"time"
)

// Must fails the test on an error.
func Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Opened opens a store's file with open and closes it when the test ends.
func Opened[S io.Closer](t testing.TB, open func(context.Context, string) (S, error), path string) S {
	t.Helper()
	s, err := open(ctx, path)
	Must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// Timed runs fn and logs how long it took and, when each is more than
// zero, how long that is for each of that many items. The scale tests print
// timings; they do not judge them.
func Timed(t testing.TB, what string, each int, fn func()) {
	t.Helper()
	start := time.Now()
	fn()
	took := time.Since(start)
	if each <= 0 {
		t.Logf("%-36s %8v", what, took.Round(time.Millisecond))
		return
	}
	t.Logf("%-36s %8v  (%v each)", what, took.Round(time.Millisecond), (took / time.Duration(each)).Round(100*time.Nanosecond))
}

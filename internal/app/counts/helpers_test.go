package counts

import (
	"testing"
	"time"
)

// The tests of this package take the shared helpers of internal/testkit:
// depguard (app-job) keeps them from importing apptest (ADR 0069 §3).

// returnsWithin fails the test when f has not returned after d.
func returnsWithin(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not return within %s", what, d)
	}
}

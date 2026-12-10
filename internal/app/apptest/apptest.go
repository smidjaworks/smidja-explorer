// Package apptest holds what the tests of internal/app share (ADR 0069
// §3): a context with an actor, the check of an error, a run of the app,
// the code and reason of the UI's error, the events a test is sent, a wait
// for a condition, and two looks at the disk. Only a _test file imports
// it (depguard test-support); a test inside job, scans or counts, which it
// may come to import, keeps small helpers of its own.
package apptest

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"testing"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Ctx names an actor, as every caller does: the fakes refuse a call of
// Files without one (ADR 0050 §12).
var Ctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a0-1"})

// Must fails the test at once on an error.
func Must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// ARun is a run of the app of its own, started now.
func ARun() *c.Run { return c.NewRun(time.Now()) }

// Code is the code of the UI's error, "" for another error or none.
func Code(err error) string {
	var e *api.APIError
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// Reason is the reason of the UI's error, "" for another error or none.
func Reason(err error) string {
	var e *api.APIError
	if errors.As(err, &e) {
		return e.Reason
	}
	return ""
}

// WantReason fails unless err is an API error with this reason.
func WantReason(t *testing.T, what string, err error, want string) {
	t.Helper()
	if Reason(err) != want {
		t.Errorf("%s: %v, want %s", what, err, want)
	}
}

// Exists reports whether something is at path, read straight from the disk.
func Exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Free says nothing is at path.
func Free(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, fs.ErrNotExist)
}

// Eventually fails unless ok says true within three seconds.
func Eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	EventuallyWithin(t, 3*time.Second, what, ok)
}

// EventuallyWithin is Eventually with a wait of its own: a test whose
// condition takes a program's start waits longer.
func EventuallyWithin(t *testing.T, wait time.Duration, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}

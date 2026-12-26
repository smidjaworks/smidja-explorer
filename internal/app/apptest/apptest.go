// Package apptest holds what the tests of internal/app share (ADR 0069
// §3): a context with an actor, the check of an error, a run of the app,
// a base on the fakes (base.go), the code, reason and values of the UI's
// error, the events a test is sent, a wait for a condition, and two looks
// at the disk. The first, the events and the wait are internal/testkit's,
// named here as the tests of internal/app call them. Only a _test file
// imports it (depguard test-support); a test inside job, scans, counts or
// event, which depguard keeps from importing it (app-job, app-leaves),
// uses internal/testkit.
package apptest

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Ctx names an actor, as every caller does: the fakes refuse a call of
// Files without one (ADR 0050 §12).
var Ctx = testkit.Ctx

// Must fails the test at once on an error.
var Must = testkit.Must

// Eventually fails unless ok says true within testkit.Patience.
var Eventually = testkit.Eventually

// EventuallyWithin is Eventually with a wait of its own: a test whose
// condition takes a program's start waits longer.
var EventuallyWithin = testkit.EventuallyWithin

// ARun is a run of the app of its own, started now.
func ARun() *c.Run { return c.NewRun(time.Now()) }

// APIError is the UI's error in err, nil for another error or none.
func APIError(err error) *api.APIError {
	if e, ok := errors.AsType[*api.APIError](err); ok {
		return e
	}
	return nil
}

// Code is the code of the UI's error, "" for another error or none.
func Code(err error) string {
	if e := APIError(err); e != nil {
		return e.Code
	}
	return ""
}

// Reason is the reason of the UI's error, "" for another error or none.
func Reason(err error) string {
	if e := APIError(err); e != nil {
		return e.Reason
	}
	return ""
}

// Value is the value under name of the UI's error, "" for another error
// or none.
func Value(err error, name string) string {
	if e := APIError(err); e != nil {
		return e.Values[name]
	}
	return ""
}

// Refusal is the reason of the UI's error, or what the error was instead,
// for a message that says which.
func Refusal(err error) string {
	if e := APIError(err); e != nil {
		return e.Reason
	}
	if err == nil {
		return "not an API error: " + strconv.Quote("<nil>")
	}
	return "not an API error: " + strconv.Quote(err.Error())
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

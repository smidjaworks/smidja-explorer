package app

import "reflib/internal/app/apptest"

// The shared test helpers as the tests of this package have always called
// them (ADR 0069 step 5): a test file drops them when it moves to its
// feature's package.

// events keeps what a test is sent, by name.
type events = apptest.Events

var (
	tctx       = apptest.Ctx
	must       = apptest.Must
	aRun       = apptest.ARun
	code       = apptest.Code
	reason     = apptest.Reason
	exists     = apptest.Exists
	free       = apptest.Free
	eventually = apptest.Eventually
)

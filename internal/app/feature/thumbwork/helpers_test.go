package thumbwork

import "reflib/internal/app/apptest"

// The shared test helpers, as the tests of internal/app name them.
type fakeMaker = apptest.FakeMaker

var (
	tctx       = apptest.Ctx
	must       = apptest.Must
	aRun       = apptest.ARun
	code       = apptest.Code
	reason     = apptest.Reason
	eventually = apptest.Eventually
	sweepLib   = apptest.SweepLib
	putThumbs  = apptest.PutThumbs
	storedIDs  = apptest.StoredIDs
	putVectors = apptest.PutVectors
)

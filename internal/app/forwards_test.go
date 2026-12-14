package app

import (
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/governor"
	appwindow "reflib/internal/app/feature/window"
	"reflib/internal/app/job"
)

// The shared test helpers as the tests of this package have always called
// them (ADR 0069 step 5): a test file drops them when it moves to its
// feature's package.

// events keeps what a test is sent, by name.
type (
	events    = apptest.Events
	fakeMaker = apptest.FakeMaker
)

var (
	tctx       = apptest.Ctx
	must       = apptest.Must
	aRun       = apptest.ARun
	code       = apptest.Code
	reason     = apptest.Reason
	refusal    = apptest.Refusal
	exists     = apptest.Exists
	free       = apptest.Free
	eventually = apptest.Eventually
	wantReason = apptest.WantReason
	sweepLib   = apptest.SweepLib
	putThumbs  = apptest.PutThumbs
	storedIDs  = apptest.StoredIDs
	putVectors = apptest.PutVectors
)

// The governor's times and reasons, as the tests of the work it holds name
// them (ADR 0069 step 11).
const (
	governorEvery     = governor.Every
	governorQuiet     = governor.Quiet
	runNowAtMost      = governor.RunNowAtMost
	gpuWindow         = governor.GPUWindow
	gpuCheckEvery     = governor.GPUCheckEvery
	gpuCheckFor       = governor.GPUCheckFor
	ownEvery          = governor.OwnEvery
	reasonGPU         = governor.ReasonGPU
	reasonGPUCheck    = governor.ReasonGPUCheck
	reasonHours       = governor.ReasonHours
	reasonManual      = governor.ReasonManual
	reasonModelMemory = governor.ReasonModelMemory
	reasonProgram     = governor.ReasonProgram
)

// The names only the tests of this package read.
const (
	StepBy          = base.StepBy
	StepByMCP       = base.StepByMCP
	StepByClient    = base.StepByClient
	scratchPattern  = base.ScratchPattern
	pastedPattern   = base.PastedPattern
	standInsFolder  = base.StandInsFolder
	WindowPlaceName = appwindow.WindowPlaceName
)

var pausableKinds = job.PausableKinds

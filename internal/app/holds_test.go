package app

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// heldJob is a job of a kind that takes its hold and its line from the
// runner, and does nothing.
type heldJob struct {
	kind string
	jobParts
}

func (j *heldJob) Kind() string { return j.kind }
func (j *heldJob) Start()       {}
func (j *heldJob) Stop()        {}
func (j *heldJob) Kick()        {}

// A job has its line and its hold from the runner: the backlog's hold of
// its kind, and for heavy work the governor's, whichever was made first
// or after the job registered; with no backlog, the hold it had.
func TestTheRunnerGivesTheHoldAndTheLine(t *testing.T) {
	t.Parallel()
	var backlog *thumbwork.Backlog
	gov := &fakeGovernor{}
	var governor c.Governor
	board := NewJobBoard(memlib.New())
	r := newJobRunner(board, func() (func(string) func() bool, c.Governor) {
		if backlog == nil {
			return nil, governor
		}
		return backlog.HeldFor, governor
	})
	own := false
	light := &heldJob{kind: api.JobMerge}
	light.Held = func() bool { return own }
	heavy := &heldJob{kind: api.JobClassify}
	r.Add(light)
	r.Add(heavy)
	if light.Line != board.Line(api.JobMerge, "") || heavy.Line != board.Line(api.JobClassify, "") {
		t.Error("a job did not get the line of its kind")
	}
	if light.Held() || heavy.Held() {
		t.Fatal("held with no backlog, no governor and no hold of its own")
	}
	own = true
	if !light.Held() {
		t.Error("with no backlog, the hold the job had is not kept")
	}
	backlog = thumbwork.NewBacklog(memlib.New(), nil, func() bool { return true }, aRun()) // made after the jobs registered
	if light.Held() {
		t.Error("with a backlog, the hold the job had still holds")
	}
	backlog.PauseKind(api.JobMerge, true)
	if !light.Held() || heavy.Held() {
		t.Errorf("the pause of the merge: the merge held %v, the classifier %v", light.Held(), heavy.Held())
	}
	governor = gov
	gov.hold()
	if !heavy.Held() {
		t.Error("the governor's hold of heavy work does not hold a heavy job")
	}
	backlog.PauseKind(api.JobMerge, false)
	if light.Held() {
		t.Error("the governor's hold of heavy work holds a light job")
	}
}

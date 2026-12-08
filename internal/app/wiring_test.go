package app

import (
	"testing"

	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
)

// A job wired before the core has its emitter still sends through it: the
// core hands each job its Send, which reads the emitter at the time of
// each call, never a copy of it (the order trap: seven
// setters once copied the emitter when a job was wired).
func TestAJobWiredBeforeTheEventsStillSendsThem(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	k := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	u := thumbwork.NewCleanup(lib, thumbs.NewMemory(), nil)
	x := browse.NewSearchIndexer(lib)
	k.UseCleanup(u)
	k.UseSearchIndex(x)
	ev := &events{}
	k.UseEvents(ev.Add)
	u.Emit("cleanup.test", 1)
	x.Emit("index.test", 2)
	if ev.Count("cleanup.test") != 1 || ev.Count("index.test") != 1 {
		t.Errorf("events sent: %v; want one from the clean-up and one from the index", ev.Names())
	}
}

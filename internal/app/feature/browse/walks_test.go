package browse

import (
	"testing"

	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

func TestAWalkAskedForWhileItStopsRunsOnceMore(t *testing.T) {
	t.Parallel()
	k, _ := newBrowser(t, memlib.New())
	w := k.Walks
	w.running[7] = walking{path: "x", cancel: func() {}}
	w.Start(c.Dir{ID: 7, Path: "x"}) // under way: nothing more
	if _, again := w.restart(7); again || w.Running(7) {
		t.Fatalf("a walk that was not stopped ends at its end")
	}
	w.running[7] = walking{path: "x", cancel: func() {}}
	w.Stop(7)
	w.Start(c.Dir{ID: 7, Path: "x"})
	if _, again := w.restart(7); !again || !w.Running(7) {
		t.Fatalf("a walk asked for while it stopped must run once more")
	}
	if _, again := w.restart(7); again || w.Running(7) {
		t.Errorf("the second turn ends the walk")
	}
}

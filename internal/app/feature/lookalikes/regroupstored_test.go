package lookalikes

import (
	"testing"

	"reflib/internal/lookalike"

	c "reflib/internal/contracts"
)

// restarted is the library as the app finds it at its next start: the
// lists and the groups stored, the grouping they were made of gone.
func restarted(t *testing.T) *lookalikeLib {
	t.Helper()
	l := newLookalikeLib(t)
	must(t, l.look.Refresh(tctx))
	b := newBase(l.Lib)
	b.Held, b.Vectors = l.Held, l.Vectors
	l.look = NewLookalikes(b)
	return l
}

// Tighter and the owner's answers work before the job has run since the
// start: the groups are made from the stored lists, as grouping anew would
// make them, and a change after that goes on from there.
func TestTheGroupsMoveBeforeTheJobRunsAgain(t *testing.T) {
	t.Parallel()
	t.Run("tighter", func(t *testing.T) {
		t.Parallel()
		l := restarted(t)
		want := lookalike.DefaultTau
		for range 2 { // the first from the stored lists, the second from the grouping they gave
			want = lookalike.Tighter(want)
			tau, err := l.look.MoveTau(tctx, lookalike.Tighter)
			must(t, err)
			if kept, err := l.look.Tau(tctx); err != nil || tau != want || kept != want {
				t.Errorf("τ %v, kept %v (%v); want %v", tau, kept, err, want)
			}
			sameGroups(t, l, "tighter")
		}
	})
	t.Run("an answer", func(t *testing.T) {
		t.Parallel()
		l := restarted(t)
		svc := NewLookalikeService(l.look)
		before := groupsOf(t, svc)
		must(t, svc.NotAlike(before.Groups[0].ID))
		if page := groupsOf(t, svc); page.Total != before.Total-1 {
			t.Errorf("%d groups after Not alike, of %d", page.Total, before.Total)
		}
		sameGroups(t, l, "Not alike")
	})
}

// A change after the embedding model was changed makes no groups of the
// new model's from the old one's: it has no lists yet, and the old model's
// groups stay as they were.
func TestAChangeAfterAnotherModelLeavesTheOldGroups(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	must(t, l.look.Refresh(tctx))
	old := len(storedGroups(t, l))
	must(t, l.Lib.PutModel(tctx, c.InstalledModel{ID: "n", Role: c.RoleEmbedderImage, Manifest: []byte(`{}`)}))
	must(t, l.Lib.SetActive(tctx, c.RoleEmbedderImage, "n"))
	_, err := l.look.MoveTau(tctx, lookalike.Tighter)
	must(t, err)
	made, err := l.Vectors.Groups(tctx, "n", 0, -1)
	must(t, err)
	if len(made) != 0 || old == 0 || len(storedGroups(t, l)) != old {
		t.Errorf("%d groups of the new model, %d of the old one's %d", len(made), len(storedGroups(t, l)), old)
	}
}

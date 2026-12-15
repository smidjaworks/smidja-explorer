package app

import (
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/conv"
	"reflib/internal/lookalike"
	"reflib/internal/models"
	"reflib/internal/platform/platformtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The look-alikes as the assembly puts them together: the undo of an
// answer, the job run after the embedder, the models' names, and the
// copies of the duplicates groups (lookalike_copies_test.go). The
// feature's own tests are in feature/lookalikes.

// lookalikeLib is apptest's LikeLib on a core, with the look-alikes
// handed what UseLookalikes hands them.
type lookalikeLib struct {
	*apptest.LikeLib
	core *Core
}

func newLookalikeLib(t *testing.T) *lookalikeLib {
	t.Helper()
	l := apptest.NewLikeLib(t)
	core := NewCore(l.Lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	core.Held, core.Vectors = l.Held, l.Vectors
	core.UseLookalikes(lookalikes.NewLookalikes(core.Base))
	return &lookalikeLib{LikeLib: l, core: core}
}

func groupsOf(t *testing.T, svc *lookalikes.LookalikeService) api.LookalikePage {
	t.Helper()
	page, err := svc.LookalikeGroups(tctx, api.LookalikesLargest, 0, 100)
	must(t, err)
	return page
}

func memberIDs(members []api.LookalikeMember) []c.FileID {
	return conv.Map(members, func(m api.LookalikeMember) c.FileID { return c.FileID(m.File.ID) })
}

func TestNotAlikeHidesAGroupAndUndoBringsItBack(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := lookalikes.NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
	first := groupsOf(t, svc).Groups[0]
	must(t, svc.NotAlike(first.ID))
	if page := groupsOf(t, svc); page.Total != 2 {
		t.Fatalf("after not alike: %d groups; want 2", page.Total)
	}
	if _, err := newUndo(l.core).Undo(); err != nil {
		t.Fatal(err)
	}
	l.core.Life.Wait()
	if page := groupsOf(t, svc); page.Total != 3 {
		t.Errorf("after undo: %d groups; want 3", page.Total)
	}
}

func TestTheJobRunsAfterTheEmbedderAndWaitsWhileHeld(t *testing.T) {
	t.Parallel()
	ctx := tctx
	r := newModelRig(t, 6)
	r.core.Held = vectors.NewLoader(r.vecs)
	r.core.Vectors = r.vecs
	r.core.UseClassifier(NewClassifier(r.lib, r.vecs, r.core.Held))
	look := lookalikes.NewLookalikes(r.core.Base)
	look.Settle = 0
	var held atomic.Bool
	held.Store(true)
	look.Held = held.Load
	r.core.UseLookalikes(look)
	look.Start()
	t.Cleanup(look.Stop)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.drain(t)
	cells := func() int {
		got, err := r.vecs.Cells(ctx, siglipID)
		must(t, err)
		return len(got)
	}
	time.Sleep(100 * time.Millisecond) // a chance to run, were it not held
	if n := cells(); n != 0 {
		t.Fatalf("%d cells made while heavy work was held", n)
	}
	held.Store(false)
	deadline := time.Now().Add(testkit.Patience)
	for cells() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the job did not run after the embedder wrote vectors")
		}
		time.Sleep(20 * time.Millisecond)
	}
	var lists int
	for {
		lists = 0
		must(t, r.vecs.EachNeighbours(ctx, siglipID, func(c.Neighbours) error { lists++; return nil }))
		if lists == len(r.files) || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if lists != len(r.files) {
		t.Errorf("%d neighbour lists; want one for each of the %d files embedded", lists, len(r.files))
	}
}

func useCatalogueName(t *testing.T, l *lookalikeLib, name string) {
	t.Helper()
	read := func(m c.InstalledModel) (models.Installed, error) {
		return models.Installed{Entry: models.Entry{Info: c.ModelInfo{ID: m.ID, Name: name, Producer: c.ProducerEmbedder}}}, nil
	}
	l.core.Models = NewModelRoles(l.core.Lib, read, models.Runners{})
	must(t, l.core.Models.Rebuild(tctx))
}

func TestAGroupSaysItsModelAndTau(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := lookalikes.NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
	if g := groupsOf(t, svc).Groups[0]; g.Model != "m" || g.ModelName != "m" {
		t.Errorf("without the catalogue: model %q named %q; want the ID for both", g.Model, g.ModelName)
	}
	useCatalogueName(t, l, "SigLIP 2 test")
	for _, g := range groupsOf(t, svc).Groups {
		if g.Model != "m" || g.ModelName != "SigLIP 2 test" || float32(g.Tau) != lookalike.DefaultTau {
			t.Errorf("group %d: model %q named %q at τ %v; want m, SigLIP 2 test, %v", g.ID, g.Model, g.ModelName, g.Tau, lookalike.DefaultTau)
		}
	}
}

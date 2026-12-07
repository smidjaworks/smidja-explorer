package app

import (
	"math"
	"testing"

	"reflib/internal/api"
	"reflib/internal/lookalike"
	"reflib/internal/models"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// useCatalogueName gives the embedder "m" a name, as its catalogue entry
// would.
func useCatalogueName(t *testing.T, l *lookalikeLib, name string) {
	t.Helper()
	read := func(m c.InstalledModel) (models.Installed, error) {
		return models.Installed{Entry: models.Entry{Info: c.ModelInfo{ID: m.ID, Name: name, Producer: c.ProducerEmbedder}}}, nil
	}
	l.core.Models = NewModelRoles(l.core.Lib, read, models.Runners{})
	must(t, l.core.Models.Rebuild(tctx))
}

// cosineTo is the cosine of two files' stored vectors.
func cosineTo(t *testing.T, k *Core, a, b c.FileID) float64 {
	t.Helper()
	got, err := k.Vectors.GetVectors(tctx, "m", []c.FileID{a, b})
	must(t, err)
	va, _ := vectors.Normalised(got[a][0].Vec)
	vb, _ := vectors.Normalised(got[b][0].Vec)
	var sum float64
	for i := range va {
		sum += float64(va[i]) * float64(vb[i])
	}
	return sum
}

func TestAGroupSaysItsModelAndTau(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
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

func TestAGroupsFilesSayWhyTheyAreInIt(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
	for _, g := range groupsOf(t, svc).Groups {
		files, err := svc.LookalikeGroupFiles(g.ID)
		must(t, err)
		for _, m := range files {
			want := api.LookalikeMember{File: m.File, Similarity: 1, Reason: api.LookalikeNamed}
			if m.File.ID != g.ID {
				want.Similarity = cosineTo(t, l.core, c.FileID(m.File.ID), c.FileID(g.ID))
				want.Mutual, want.Reason = true, api.LookalikeMutual
			}
			if m.Reason != want.Reason || m.Mutual != want.Mutual || math.Abs(m.Similarity-want.Similarity) > 1e-5 {
				t.Errorf("file %d of group %d: %+v; want %+v", m.File.ID, g.ID, m, want)
			}
		}
	}
}

// A group split from a larger one says so; a file the medoid's list does
// not name is not mutual with it; a group stored before its τ was kept
// takes the owner's.
func TestASplitGroupAndAPairNotMutual(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
	split, old := l.clusters[0], l.clusters[1]
	must(t, l.core.Vectors.ReplaceGroups(tctx, "m", []c.LookalikeGroup{
		{Medoid: split[0], Members: split, Alike: 0.9, Tau: lookalike.DefaultTau + lookalike.SplitStep},
		{Medoid: old[0], Members: old, Alike: 0.9},
	}))
	lists, err := l.core.Vectors.NeighboursOf(tctx, "m", []c.FileID{split[1]})
	must(t, err)
	lists[0].List = nil
	must(t, l.core.Vectors.PutNeighbours(tctx, "m", lists))

	files, err := svc.LookalikeGroupFiles(int64(split[0]))
	must(t, err)
	for _, m := range files {
		reason, mutual := api.LookalikeSplit, c.FileID(m.File.ID) != split[1]
		if c.FileID(m.File.ID) == split[0] {
			reason, mutual = api.LookalikeNamed, false
		}
		if m.Reason != reason || m.Mutual != mutual {
			t.Errorf("file %d of the split group: %+v; want %s, mutual %v", m.File.ID, m, reason, mutual)
		}
	}
	files, err = svc.LookalikeGroupFiles(int64(old[0]))
	must(t, err)
	if m := files[1]; m.Reason != api.LookalikeMutual || !m.Mutual {
		t.Errorf("a file of a group stored without its τ: %+v; want mutual at the owner's τ", m)
	}
	for _, g := range groupsOf(t, svc).Groups {
		if want := lookalike.DefaultTau + lookalike.SplitStep; g.ID == int64(split[0]) && float32(g.Tau) != want {
			t.Errorf("the split group's τ: %v; want %v", g.Tau, want)
		}
		if g.ID == int64(old[0]) && float32(g.Tau) != lookalike.DefaultTau {
			t.Errorf("a group stored without its τ: %v; want the owner's", g.Tau)
		}
	}
}

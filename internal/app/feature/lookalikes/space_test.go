package lookalikes

import (
	"encoding/json"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/lookalike"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// descriptionLib is the look-alikes' library with its vectors read as the
// descriptions' of the text model "t", in a store of their own, and the
// groups of that space.
type descriptionLib struct {
	*lookalikeLib
	texts  c.VectorStore
	groups *Lookalikes
}

func newDescriptionLib(t *testing.T) *descriptionLib {
	t.Helper()
	l := newLookalikeLib(t)
	store := vectors.NewMemory()
	held := vectors.NewLoader(store)
	texts := held.Watch(store)
	must(t, l.Vectors.EachVector(tctx, "m", func(f c.FileID, _ c.ViewRef, vec []float32) error {
		return texts.PutVector(tctx, "t", f, c.ViewRef{Kind: c.ViewText}, vec)
	}))
	must(t, l.Lib.PutModel(tctx, c.InstalledModel{ID: "t", Role: c.RoleEmbedderText, Manifest: json.RawMessage(`{}`)}))
	must(t, l.Lib.SetActive(tctx, c.RoleEmbedderText, "t"))
	return &descriptionLib{lookalikeLib: l, texts: texts, groups: NewDescriptionGroups(l.look.base, texts, held)}
}

func TestWithoutATextModelThereAreNoDescriptionGroups(t *testing.T) {
	t.Parallel()
	g := NewDescriptionGroups(newBase(memlib.New()), nil, nil)
	if _, err := g.Page(tctx, "", 0, 10); reason(err) != api.ReasonNoTextModel {
		t.Errorf("groups without a text model: %v", err)
	}
	if _, _, err := g.Members(tctx, 1); reason(err) != api.ReasonNoTextModel {
		t.Errorf("a group without a text model: %v", err)
	}
	must(t, g.Refresh(tctx)) // nothing to do, no failure
}

// The description groups are made by the look-alikes' method from the
// text store alone, kept there under the text model, with a τ of their
// own: the pictures' groups and τ stay as they were.
func TestDescriptionGroupsAreMadeInTheirOwnSpace(t *testing.T) {
	t.Parallel()
	l := newDescriptionLib(t)
	must(t, l.groups.Refresh(tctx))
	page, err := l.groups.Page(tctx, api.LookalikesLargest, 0, 100)
	must(t, err)
	if page.Total != 3 || page.Tau != float64(DescriptionTau) {
		t.Fatalf("description groups: %+v; want the three clusters at %v", page, DescriptionTau)
	}
	for _, g := range page.Groups {
		members, ok, err := l.groups.Members(tctx, c.FileID(g.ID))
		must(t, err)
		if !ok || !slices.ContainsFunc(l.Clusters, func(cl []c.FileID) bool { return slices.Equal(cl, members) }) {
			t.Errorf("group %d: %v, not a cluster", g.ID, members)
		}
	}
	if pics, err := l.Vectors.Groups(tctx, "m", 0, -1); err != nil || len(pics) != 0 {
		t.Errorf("the pictures' groups: %v, %v; want none made by the descriptions'", pics, err)
	}
	tau, err := l.groups.Move(lookalike.Tighter)
	must(t, err)
	if want := float64(lookalike.Tighter(DescriptionTau)); tau != want {
		t.Errorf("tighter: %v; want %v", tau, want)
	}
	if pics, err := l.look.Tau(tctx); err != nil || pics != lookalike.DefaultTau {
		t.Errorf("the pictures' τ: %v, %v; want it unmoved", pics, err)
	}
	if _, ok, err := l.groups.Members(tctx, 424242); err != nil || ok {
		t.Errorf("an unknown group: %v, %v", ok, err)
	}
}

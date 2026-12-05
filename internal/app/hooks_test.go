package app

import (
	"context"
	"slices"
	"testing"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

func TestHooksTellEveryOneAddedInOrder(t *testing.T) {
	var h hooks[int]
	var got []string
	h.Add(func(n int) { got = append(got, "a") })
	h.Add(func(n int) {
		got = append(got, "b")
		h.Add(func(int) { got = append(got, "late") }) // told from the next call
	})
	h.Call(1)
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("first call told %v", got)
	}
	got = nil
	h.Call(2)
	if !slices.Equal(got, []string{"a", "b", "late"}) {
		t.Errorf("second call told %v", got)
	}
}

// woken says whether a job's wake channel holds a kick, and takes it.
func woken(wake chan struct{}) bool {
	select {
	case <-wake:
		return true
	default:
		return false
	}
}

// What a walk lists reaches the hasher, the search index and the sources,
// and what the sources read reaches the merge, whatever order the jobs
// were set up in: the backlog's hook, once assigned over the others, is
// added among them.
func TestEveryJobIsToldWhateverOrderItWasSetUpIn(t *testing.T) {
	orders := map[string][]string{
		"backlog first": {"backlog", "hasher", "search", "sources", "merge"},
		"backlog last":  {"merge", "sources", "search", "hasher", "backlog"},
		"mixed":         {"sources", "backlog", "merge", "hasher", "search"},
	}
	for name, order := range orders {
		t.Run(name, func(t *testing.T) {
			lib := memlib.New()
			k := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
			h, x := NewHasher(lib, k.Files, aRun()), NewSearchIndexer(lib)
			s, m := NewSources(lib, k.Files, aRun()), NewMerge(lib)
			use := map[string]func(){
				"backlog": func() {
					k.UseBacklog(NewBacklog(lib, NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, platformtest.NewFake()), func() bool { return true }, aRun()))
				},
				"hasher":  func() { k.UseHasher(h) },
				"search":  func() { k.UseSearchIndex(x) },
				"sources": func() { k.UseSources(s) },
				"merge":   func() { k.UseMerge(m) },
			}
			for _, job := range order {
				use[job]()
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel() // the backlog's queueing stops at once
			k.Scans.found(ctx, t.TempDir(), []c.DirID{1})
			if !woken(h.wake) || !woken(x.wake) || !woken(s.wake) {
				t.Errorf("a walk woke the hasher %v, the index %v, the sources %v", len(h.wake), len(x.wake), len(s.wake))
			}
			s.changed.Call(struct{}{})
			if !woken(m.wake) {
				t.Error("a pass of the sources did not wake the merge")
			}
		})
	}
}

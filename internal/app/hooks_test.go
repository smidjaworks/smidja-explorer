package app

import (
	"testing"

	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
)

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
	t.Parallel()
	orders := map[string][]string{
		"backlog first": {"backlog", "hasher", "search", "sources", "merge"},
		"backlog last":  {"merge", "sources", "search", "hasher", "backlog"},
		"mixed":         {"sources", "backlog", "merge", "hasher", "search"},
	}
	for name, order := range orders {
		t.Run(name, func(t *testing.T) {
			lib := memlib.New()
			k := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
			h, x := thumbwork.NewHasher(lib, k.Files, aRun()), browse.NewSearchIndexer(lib)
			s, m := origins.NewSources(lib, k.Files, aRun()), NewMerge(lib)
			use := map[string]func(){
				"backlog": func() {
					k.UseBacklog(thumbwork.NewBacklog(lib, thumbwork.NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, platformtest.NewFake()), func() bool { return true }, aRun()))
				},
				"hasher":  func() { k.UseHasher(h) },
				"search":  func() { k.UseSearchIndex(x) },
				"sources": func() { k.UseSources(s) },
				"merge":   func() { k.UseMerge(m) },
			}
			for _, job := range order {
				use[job]()
			}
			k.Scans.Queue(t.TempDir()) // a walk of an empty folder, which tells every hook
			k.Scans.Wait()
			if !woken(h.Wake) || !woken(x.Wake) || !woken(s.Wake) {
				t.Errorf("a walk woke the hasher %v, the index %v, the sources %v", len(h.Wake), len(x.Wake), len(s.Wake))
			}
			s.Changed.Call(struct{}{})
			if !woken(m.Wake) {
				t.Error("a pass of the sources did not wake the merge")
			}
		})
	}
}

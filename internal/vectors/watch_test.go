package vectors_test

import (
	"context"
	"slices"
	"sync"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// heldVector is one current vector of a Loaded, by its file and view.
type heldVector struct {
	file c.FileID
	view c.ViewRef
}

// current is every current vector of l, by file and view; a file's view
// current twice is an error.
func current(t *testing.T, l *vectors.Loaded) map[heldVector][]float32 {
	t.Helper()
	out := map[heldVector][]float32{}
	for i := range l.Len() {
		if !l.Alive(i) {
			continue
		}
		key := heldVector{l.Files[i], l.Views[i]}
		if _, twice := out[key]; twice {
			t.Errorf("file %d view %+v is current twice", key.file, key.view)
		}
		out[key] = l.Vector(i)
	}
	return out
}

func sameVectors(a, b map[heldVector][]float32) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || !slices.Equal(v, w) {
			return false
		}
	}
	return true
}

// snapshot is what a Loaded shows, copied.
type snapshot struct {
	files  []c.FileID
	views  []c.ViewRef
	halves []uint16
	alive  []bool
	hits   []vectors.Hit
}

func snap(t *testing.T, l *vectors.Loaded, query []float32) snapshot {
	t.Helper()
	hits, err := l.Similar(context.Background(), query, 100, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := snapshot{files: slices.Clone(l.Files), views: slices.Clone(l.Views), halves: slices.Clone(l.Halves), hits: hits}
	for i := range l.Len() {
		s.alive = append(s.alive, l.Alive(i))
	}
	return s
}

// writes is a run of writes through the watched store: new files, views
// written again, a frame, files deleted, a picture's faces put again.
func writes(t *testing.T, store c.VectorStore, from c.FileID) {
	t.Helper()
	ctx := context.Background()
	whole, frame, face := c.ViewRef{Kind: c.ViewImage}, c.ViewRef{Kind: c.ViewImage, Index: 1}, c.ViewRef{Kind: c.ViewFace, Index: 1}
	for f := from; f < from+20; f++ {
		must(t, store.PutVector(ctx, "m", f, whole, []float32{float32(f), 1, 0.5, 0.25}))
	}
	for f := c.FileID(1); f <= 5; f++ {
		must(t, store.PutVector(ctx, "m", f, whole, []float32{1, float32(f), 0.5, 0.25}))
		must(t, store.PutVector(ctx, "m", f, frame, []float32{0.5, 1, float32(f), 0.25}))
	}
	must(t, store.PutVector(ctx, "m", 6, face, []float32{0.25, 0.5, 1, float32(from)}))
	must(t, store.DeleteFileVectors(ctx, []c.FileID{7, 8, from + 1}))
	must(t, store.PutFaces(ctx, "det", 6, c.FileFaces{Width: 10, Height: 10}))
	must(t, store.PutVector(ctx, "m", 9, whole, []float32{0.3, 0.3, 0.3, 0.3}))
}

// must reports an error; it never stops the test, so a writer's goroutine
// may call it.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Error(err)
	}
}

func watchedLoader(t *testing.T, n int) (*vectors.Loader, *vectors.Memory, c.VectorStore) {
	t.Helper()
	mem := vectors.NewMemory()
	loader := vectors.NewLoader(mem)
	store := loader.Watch(mem)
	for f := c.FileID(1); f <= c.FileID(n); f++ {
		must(t, store.PutVector(context.Background(), "m", f, c.ViewRef{Kind: c.ViewImage}, []float32{1, 0, float32(f) / 10, 0}))
	}
	return loader, mem, store
}

// What Get gave out stays as it was through every kind of write after,
// and the vectors held after them are those a fresh read gives: the writes
// before the next Get change the held vectors in place, those after a Get
// make new ones.
func TestWhatGetGaveOutIsNotChangedByLaterWrites(t *testing.T) {
	ctx := context.Background()
	loader, mem, store := watchedLoader(t, 30)
	query := []float32{1, 0.5, 0.25, 0}
	first, err := loader.Get(ctx, "m")
	must(t, err)
	was := snap(t, first, query)
	writes(t, store, 100) // the first makes a new Loaded, the rest change it
	second, err := loader.Get(ctx, "m")
	must(t, err)
	if second == first {
		t.Fatal("a write after Get changed what Get gave out")
	}
	was2 := snap(t, second, query)
	writes(t, store, 200)
	if now := snap(t, first, query); !sameSnapshot(now, was) {
		t.Error("the first Get's vectors changed")
	}
	if now := snap(t, second, query); !sameSnapshot(now, was2) {
		t.Error("the second Get's vectors changed")
	}
	held, err := loader.Get(ctx, "m")
	must(t, err)
	fresh, err := vectors.NewLoader(mem).Get(ctx, "m")
	must(t, err)
	if !sameVectors(current(t, held), current(t, fresh)) {
		t.Errorf("the held vectors differ from a fresh read:\n held %v\nfresh %v", current(t, held), current(t, fresh))
	}
	heldHits, _ := held.Similar(ctx, query, 100, nil)
	freshHits, _ := fresh.Similar(ctx, query, 100, nil)
	if !slices.Equal(heldHits, freshHits) {
		t.Errorf("hits held %v; fresh %v", heldHits, freshHits)
	}
}

func sameSnapshot(a, b snapshot) bool {
	return slices.Equal(a.files, b.files) && slices.Equal(a.views, b.views) &&
		slices.Equal(a.halves, b.halves) && slices.Equal(a.alive, b.alive) && slices.Equal(a.hits, b.hits)
}

// A search while vectors are written sees one consistent set: each file's
// view current once, and the same hits when it scans again.
func TestASearchDuringWritesSeesAConsistentSet(t *testing.T) {
	ctx := context.Background()
	loader, _, store := watchedLoader(t, 50)
	query := []float32{1, 0.5, 0.25, 0}
	var wg sync.WaitGroup
	done := make(chan struct{})
	wg.Go(func() {
		defer close(done)
		for round := range 40 {
			writes(t, store, c.FileID(1000+round*100))
		}
	})
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				l, err := loader.Get(ctx, "m")
				if err != nil {
					t.Error(err)
					return
				}
				vecs := current(t, l)
				a, _ := l.Similar(ctx, query, 1000, nil)
				b, _ := l.Similar(ctx, query, 1000, nil)
				files, _ := l.PerFile()
				if !slices.Equal(a, b) || len(a) != len(files) || len(vecs) < len(files) {
					t.Errorf("an inconsistent set: %d and %d hits, %d files, %d vectors", len(a), len(b), len(files), len(vecs))
					return
				}
			}
		})
	}
	wg.Wait()
}

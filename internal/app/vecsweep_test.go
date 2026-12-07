package app

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/app/base"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/vectors"
	"reflib/internal/vectors/sqlitevec"

	c "reflib/internal/contracts"
)

// vectorCleanup is a clean-up of lib with an empty thumbs.db and store as
// vectors.db, keeping the models keep names.
func vectorCleanup(lib c.Library, store c.VectorStore, keep KeepModels) *Cleanup {
	u := NewCleanup(lib, thumbs.NewMemory(), nil)
	u.UseVectors(store, keep)
	return u
}

func TestTheSweepDeletesTheVectorsOfFilesThatAreGone(t *testing.T) {
	ctx := tctx
	lib, ids := sweepLib(t)
	store := vectors.NewMemory()
	putVectors(t, store, "m", append(slices.Clone(ids), 9001, 9002)...)
	if err := store.ReplaceGroups(ctx, "m", []c.LookalikeGroup{{Medoid: 9003, Members: []c.FileID{9003, ids[0]}}}); err != nil {
		t.Fatal(err)
	}
	vectorCleanup(lib, store, nil).sweepVectors(ctx)
	if got, _ := store.FileIDs(ctx, 0, -1); !slices.Equal(got, ids) {
		t.Errorf("files left in vectors.db: %v; want %v (the missing one kept)", got, ids)
	}
}

// During a re-embed both models hold a role and both keep their vectors;
// once the new one is promoted, the old one's go at the next clean-up
// (ADR 0027, 0047 §6).
func TestAModelLeavingItsRoleLosesItsDataAtTheNextCleanup(t *testing.T) {
	ctx := tctx
	lib, ids := sweepLib(t)
	store := vectors.NewMemory()
	putVectors(t, store, "old", ids...)
	putVectors(t, store, "new", ids[0])
	roles := []string{"old", "new"}
	u := vectorCleanup(lib, store, func(context.Context) ([]string, error) { return roles, nil })
	u.sweepVectors(ctx)
	if n, _ := store.CountVectors(ctx, "old"); n != 3 {
		t.Fatalf("the old model has %d vectors during the switch; want 3", n)
	}
	roles = []string{"new"}
	u.sweepVectors(ctx)
	if models, _ := store.Models(ctx); !slices.Equal(models, []string{"new"}) {
		t.Errorf("models after the switch: %v; want new alone", models)
	}
}

func TestWithoutRolesEveryModelIsKept(t *testing.T) {
	lib, ids := sweepLib(t)
	store := vectors.NewMemory()
	putVectors(t, store, "a", ids...)
	vectorCleanup(lib, store, nil).sweepVectors(tctx)
	if n, _ := store.CountVectors(tctx, "a"); n != 3 {
		t.Errorf("%d vectors kept; want 3", n)
	}
}

// After a model's rows go, vectors.db gives the room back.
func TestTheSweepCompactsVectorsDB(t *testing.T) {
	ctx := tctx
	lib, ids := sweepLib(t)
	store, err := sqlitevec.Open(ctx, filepath.Join(t.TempDir(), sqlitevec.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	big := make([]float32, 8_000) // 16 KB a vector
	for f := c.FileID(1); f <= 400; f++ {
		if err := store.PutVector(ctx, "old", f, c.ViewRef{Kind: c.ViewImage}, big); err != nil {
			t.Fatal(err)
		}
	}
	putVectors(t, store, "new", ids...)
	full, _ := store.Space(ctx)
	vectorCleanup(lib, store, func(context.Context) ([]string, error) { return []string{"new"}, nil }).sweepVectors(ctx)
	got, _ := store.Space(ctx)
	if got.Free != 0 || got.Bytes > full.Bytes-400*16_000 {
		t.Errorf("vectors.db after: %d bytes, %d free; was %d", got.Bytes, got.Free, full.Bytes)
	}
	if n, _ := store.CountVectors(ctx, "new"); n != 3 {
		t.Errorf("the kept model has %d vectors; want 3", n)
	}
}

func TestDroppedFilesLoseTheirVectors(t *testing.T) {
	ctx := tctx
	lib, ids := sweepLib(t)
	core := &Core{Base: &base.Base{Lib: lib, Files: platformtest.NewFake(), Run: aRun(), Vectors: vectors.NewMemory()}}
	putVectors(t, core.Vectors, "m", ids...)
	if _, err := NewLibraryService(core).RemoveMissing([]int64{int64(ids[1])}); err != nil {
		t.Fatal(err)
	}
	if got, _ := core.Vectors.FileIDs(ctx, 0, -1); !slices.Equal(got, []c.FileID{ids[0], ids[2]}) {
		t.Errorf("vectors left: %v; want %v", got, []c.FileID{ids[0], ids[2]})
	}
}

// textvectors.db is swept after vectors.db, and a text model that left its
// role loses its vectors there (ADR 0027): the model changed.
func TestTheDescriptionsVectorsAreSweptToo(t *testing.T) {
	lib, ids := sweepLib(t)
	images, texts := vectors.NewMemory(), vectors.NewMemory()
	putVectors(t, texts, "old-text", ids...)
	putVectors(t, texts, "text", append(slices.Clone(ids), 9001)...)
	keep := func(context.Context) ([]string, error) { return []string{"image", "text"}, nil }
	u := vectorCleanup(lib, images, keep)
	u.UseVectorFile("textvectors.db", texts, keep)
	u.sweepVectors(tctx)
	if models, _ := texts.Models(tctx); !slices.Equal(models, []string{"text"}) {
		t.Errorf("models left %v", models)
	}
	if got, _ := texts.FileIDs(tctx, 0, -1); !slices.Equal(got, ids) {
		t.Errorf("files left %v; want %v", got, ids)
	}
}

package sqlitevec

import (
	"context"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/vectors"
	"reflib/internal/vectors/vectest"
)

var ctx = context.Background()

var must = dbtest.Must

func open(t *testing.T, path string) *Store {
	t.Helper()
	return dbtest.Opened(t, Open, path)
}

func TestConformance(t *testing.T) {
	vectest.Run(t, func(t *testing.T) c.VectorStore {
		return open(t, filepath.Join(t.TempDir(), FileName))
	})
}

func TestSchema(t *testing.T) {
	dbtest.Run(t, Schema, "vectors", "faces", "faces_seen")
}

func TestWhatWasStoredIsThereAfterReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	s := open(t, path)
	frame := c.ViewRef{Kind: c.ViewImage, Index: 3, TimeMs: 4500}
	must(t, s.PutVector(ctx, "m", 7, frame, []float32{0.25, -1, 0.1}))
	must(t, s.Close())

	s = open(t, path)
	calls := 0
	must(t, s.EachVector(ctx, "m", func(file c.FileID, view c.ViewRef, vec []float32) error {
		calls++
		if file != 7 || view != frame || len(vec) != 3 || vec[0] != 0.25 || vec[1] != -1 || vec[2] != vectors.FromHalf(vectors.ToHalf(0.1)) {
			t.Errorf("after reopening: file %d, view %+v, vector %v", file, view, vec)
		}
		return nil
	}))
	if calls != 1 {
		t.Errorf("%d vectors after reopening, want 1", calls)
	}
	if b, _ := sqlitedb.NewestBackup(path); b != "" {
		t.Errorf("vectors.db was copied; it can be made again and is not to be")
	}
}

func TestAVectorTakesTwoBytesPerNumber(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	must(t, s.PutVector(ctx, "m", 1, c.ViewRef{Kind: c.ViewImage}, make([]float32, 768)))
	var size int
	must(t, s.DB.NewSelect().Model((*vectorRow)(nil)).ColumnExpr("LENGTH(vec)").Scan(ctx, &size))
	if size != 768*vectors.BytesPerDim {
		t.Errorf("a vector of 768 numbers is stored in %d bytes", size)
	}
}

// A stored value that is not a whole number of halves is reported, not
// passed on as a shorter vector.
func TestADamagedVectorIsAnError(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	must(t, s.PutVector(ctx, "m", 1, c.ViewRef{Kind: c.ViewImage}, []float32{1, 2}))
	_, err := s.DB.NewUpdate().Model((*vectorRow)(nil)).Set("vec = ?", []byte{1, 2, 3}).Where("file_id = 1").Exec(ctx)
	must(t, err)
	err = s.EachVector(ctx, "m", func(c.FileID, c.ViewRef, []float32) error { return nil })
	if err == nil {
		t.Errorf("a vector of three bytes was read without an error")
	}
}

// Stored points that are not five pairs of numbers are reported, not read
// as a face.
func TestDamagedPointsAreAnError(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	must(t, s.PutFaces(ctx, "d", 1, c.FileFaces{Width: 8, Height: 8, Faces: []c.Face{{W: 0.5, H: 0.5, Score: 0.9}}}))
	_, err := s.DB.NewUpdate().Model((*faceRow)(nil)).Set("points = ?", []byte{1, 2, 3}).Where("file_id = 1").Exec(ctx)
	must(t, err)
	if got, err := s.Faces(ctx, "d", []c.FileID{1}); err == nil {
		t.Errorf("points of three bytes were read without an error: %+v", got)
	}
}

// The text model's file has the same schema: its faces' tables are there
// and stay empty.
func TestTheTextVectorsFileHasTheFacesTablesEmpty(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), TextFileName))
	if n, err := s.CountFaces(ctx, "d"); err != nil || n != (c.FaceCounts{}) {
		t.Errorf("counts in a new %s: %+v, %v", TextFileName, n, err)
	}
	if got, err := s.Faces(ctx, "d", []c.FileID{1}); err != nil || len(got) != 0 {
		t.Errorf("faces in a new %s: %+v, %v", TextFileName, got, err)
	}
}

// heap is the memory in use after a collection, in MB.
func heap() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

// The numbers the plan cares about: the whole library embedded by one model.
// 150,000 vectors of 768 numbers are written one by one, as the pipeline
// does, and read back in one pass, as the index is built at start. It prints
// timings, the file's size and the memory the pass held; it judges only
// that the pass did not hold the table.
func TestAWholeLibraryOfVectors(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	const n, dim, model = 150_000, 768, "siglip2-base-patch16-384"
	path := filepath.Join(t.TempDir(), FileName)
	s := open(t, path)
	rng := rand.New(rand.NewSource(1))
	vec := make([]float32, dim)
	for i := range vec {
		vec[i] = float32(rng.NormFloat64() / 28) // about the size of a unit vector's numbers
	}
	whole := c.ViewRef{Kind: c.ViewImage}

	timed := func(what string, fn func()) { dbtest.Timed(t, what, n, fn) }
	timed("write, one PutVector per file", func() {
		for file := c.FileID(1); file <= n; file++ {
			vec[0] = float32(file%1024) / 1024 // exact as a half; tells the rows apart
			must(t, s.PutVector(ctx, model, file, whole, vec))
		}
	})
	before := heap()
	var seen int
	var peak float64
	timed("read, every vector of the model", func() {
		must(t, s.EachVector(ctx, model, func(file c.FileID, _ c.ViewRef, got []float32) error {
			if len(got) != dim || got[0] != float32(file%1024)/1024 {
				t.Fatalf("file %d: %d numbers, first %g", file, len(got), got[0])
			}
			if seen++; seen%50_000 == 0 {
				peak = max(peak, heap()-before)
			}
			return nil
		}))
	})
	if seen != n {
		t.Fatalf("read %d vectors, want %d", seen, n)
	}
	t.Logf("memory held during the read: %.1f MB more than before it (the vectors are %d MB stored)", peak, n*dim*vectors.BytesPerDim>>20)
	if peak > 50 {
		t.Errorf("reading held %.0f MB: the table was loaded, not streamed", peak)
	}
	ids := make([]c.FileID, n)
	for i := range ids {
		ids[i] = c.FileID(i + 1)
	}
	timed("count", func() {
		if got, err := s.CountVectors(ctx, model); err != nil || got != n {
			t.Errorf("count: %d, %v", got, err)
		}
	})
	timed("which of 150,000 files have one", func() {
		if has, err := s.HasVectors(ctx, model, ids); err != nil || len(has) != n {
			t.Errorf("has: %d, %v", len(has), err)
		}
	})
	timed("count the files of 150,000 that have one", func() {
		if got, err := s.CountFilesWithVectors(ctx, model, ids); err != nil || got != n {
			t.Errorf("count of files: %d, %v", got, err)
		}
	})
	timed("delete the vectors of 1,000 files", func() { must(t, s.DeleteFileVectors(ctx, ids[:1000])) })
	timed("delete the model", func() { must(t, s.DeleteModelData(ctx, model)) })
	must(t, s.Close()) // folds the write-ahead log into the file
	info, err := os.Stat(path)
	must(t, err)
	t.Logf("file: %.0f MB after %d vectors of %d numbers were written (deleting leaves the pages in the file)",
		float64(info.Size())/(1<<20), n, dim)
}

// A look-alike group's members are read from its index alone, in order,
// never through every grouped file of the model.
func TestAGroupsMembersAreReadFromItsIndex(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	var plan []string
	q := groupMembers(s.DB, "m", 1).String()
	rows, err := s.DB.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+q)
	must(t, err)
	for rows.Next() {
		var id, parent, unused int
		var detail string
		must(t, rows.Scan(&id, &parent, &unused, &detail))
		plan = append(plan, detail)
	}
	must(t, rows.Close())
	if got := strings.Join(plan, "\n"); got != "SEARCH group_row USING COVERING INDEX lookalike_groups_group (model_id=? AND group_id=?)" {
		t.Errorf("the members are read by:\n%s", got)
	}
}

// A kind read is the constant of its name, one string for every vector of
// that kind; a kind the app does not know comes back as it was stored.
func TestAViewKindReadIsTheConstant(t *testing.T) {
	for _, kind := range []c.ViewKind{c.ViewImage, c.ViewText, c.ViewFace} {
		read := strings.Clone(string(kind)) // as a scan makes it: a string of its own
		got := viewKind(read)
		if got != kind || unsafe.StringData(string(got)) != unsafe.StringData(string(kind)) {
			t.Errorf("kind %q is not the constant", kind)
		}
	}
	if got := viewKind("page"); got != "page" {
		t.Errorf("an unknown kind came back as %q", got)
	}
}

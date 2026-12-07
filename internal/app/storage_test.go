package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb"
	"reflib/internal/thumbs"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// writeSizes makes the files below dir, by their slash paths, of these sizes.
func writeSizes(t *testing.T, dir string, sizes map[string]int) {
	t.Helper()
	for name, size := range sizes {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// storageCore is a core with a data folder, a models folder, a library
// folder walked, thumbnails, vectors of two models, one held, and a count
// of storage.measured.
func storageCore(t *testing.T) (*Core, *atomic.Int32) {
	t.Helper()
	core, plat, root := newCore(t)
	plat.FreeBytes, plat.DriveBytes = 100, 2000
	core.DataDir = t.TempDir()
	writeSizes(t, core.DataDir, map[string]int{
		"library.db": 100, "library.db-wal": 20, "library.db-shm": 4,
		sqlitedb.BackupName("library.db", time.UnixMilli(1_700_000_000_000)): 50,
		sqlitedb.BackupName("library.db", time.UnixMilli(1_700_000_100_000)): 60,
		"library.db.damaged-20261201T120000Z":                                7, "thumbs.db": 1000, "vectors.db": 300,
		"logs/files.jsonl": 30, "logs/files.1.jsonl": 10, "logs/reflib.log": 9, "logs/crash.log": 1,
		"data-folder.json": 3, "session.json": 2,
	})
	models := t.TempDir()
	writeSizes(t, models, map[string]int{
		"runtime/gpu-pack-1.32.0/a.dll": 40, "models/m1/model.onnx": 60, "models/m1/labels.csv": 5,
		"models/m2/model.onnx.part": 25,
	})
	core.ModelsDir = func() string { return models }
	store := thumbs.NewMemory()
	core.Thumbs = NewThumbs(store, nil, nil, core.Files)
	for _, put := range []struct {
		size c.ThumbSize
		n    int
	}{{c.ThumbNormal, 200}, {c.ThumbLarge, 300}} {
		if err := store.Put(tctx, 1, put.size, "v", make([]byte, put.n)); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.PutAnimation(tctx, 1, "v", make([]byte, 120)); err != nil {
		t.Fatal(err)
	}
	vecs := vectors.NewMemory()
	core.Vectors = vecs
	for _, model := range []string{"held", "gone"} {
		if err := vecs.PutVector(tctx, model, 1, c.ViewRef{Kind: c.ViewImage}, []float32{1, 0, 0, 0}); err != nil {
			t.Fatal(err)
		}
	}
	core.Cleanup = NewCleanup(core.Lib, store, nil)
	core.Cleanup.UseVectors(vecs, func(context.Context) ([]string, error) { return []string{"held"}, nil })
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	var told atomic.Int32
	core.UseEvents(func(name string, _ any) {
		if name == api.EvStorageMeasured {
			told.Add(1)
		}
	})
	return core, &told
}

// itemOf is the first item of a kind and name.
func itemOf(items []api.StorageItem, kind, name string) (api.StorageItem, bool) {
	i := slices.IndexFunc(items, func(it api.StorageItem) bool { return it.Kind == kind && it.Name == name })
	if i < 0 {
		return api.StorageItem{}, false
	}
	return items[i], true
}

func TestStorageMeasuresTheQuickPartAtOnce(t *testing.T) {
	core, _ := storageCore(t)
	got, err := NewStorageService(core.Data).Storage()
	if err != nil {
		t.Fatal(err)
	}
	if got.MeasuredMs == 0 || got.DataPath != core.DataDir || got.ModelsPath != core.ModelsDir() || got.Tables == nil {
		t.Errorf("the page: %+v", got)
	}
	for _, want := range []api.StorageItem{
		{Kind: api.StorageLibrary, Bytes: 124, Files: 3},
		{Kind: api.StorageBackups, Bytes: 110, Files: 2},
		{Kind: api.StorageSetAside, Bytes: 7, Files: 1},
		{Kind: api.StorageFileLog, Bytes: 40, Files: 2},
		{Kind: api.StorageAppLog, Bytes: 10, Files: 2},
		{Kind: api.StorageOther, Bytes: 5, Files: 2},
	} {
		it, ok := itemOf(got.Data, want.Kind, "")
		if !ok || it.Bytes != want.Bytes || it.Files != want.Files || it.Where == "" {
			t.Errorf("%s: %+v, want %d bytes in %d files", want.Kind, it, want.Bytes, want.Files)
		}
	}
	if b, _ := itemOf(got.Data, api.StorageBackups, ""); b.Spare != 50 {
		t.Errorf("keeping the newest copy only wins %d bytes, want the older 50", b.Spare)
	}
	if !slices.IsSortedFunc(got.Data, func(a, b api.StorageItem) int { return int(b.Bytes - a.Bytes) }) {
		t.Errorf("not largest first: %+v", got.Data)
	}
	for _, want := range []api.StorageItem{
		{Kind: api.StoragePack, Name: "gpu-pack-1.32.0", Bytes: 40},
		{Kind: api.StorageModel, Name: "m1", Bytes: 65},
		{Kind: api.StoragePart, Name: "m2", Bytes: 25},
	} {
		if it, ok := itemOf(got.Models, want.Kind, want.Name); !ok || it.Bytes != want.Bytes {
			t.Errorf("models folder %s %s: %+v", want.Kind, want.Name, got.Models)
		}
	}
	if _, ok := itemOf(got.Models, api.StorageModel, "m2"); ok {
		t.Errorf("an unfinished download is a model: %+v", got.Models)
	}
}

func TestStoragePicturesAreSummedByFolderAndExtension(t *testing.T) {
	core, _ := storageCore(t)
	got, err := NewStorageService(core.Data).Storage()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Folders) != 1 {
		t.Fatalf("folders: %+v", got.Folders)
	}
	f := got.Folders[0]
	// a.png "png-bytes" 9, b.tif 1, notes.txt 1, sub/c.jpg 1
	if f.Files != 4 || f.Bytes != 12 || len(f.Exts) != 4 || f.Exts[0] != (api.StorageFormat{Ext: "png", Files: 1, Bytes: 9}) {
		t.Errorf("the library folder: %+v", f)
	}
	if len(got.Drives) != 1 || got.Drives[0].Free != 100 || got.Drives[0].Total != 2000 ||
		!slices.Equal(got.Drives[0].Holds, []string{api.DriveData, api.DriveModels, api.DriveLibrary}) {
		t.Errorf("one drive holding all three: %+v", got.Drives)
	}
}

func TestStorageSlowPartFillsInAndIsTold(t *testing.T) {
	core, told := storageCore(t)
	svc := NewStorageService(core.Data)
	first, err := svc.MeasureStorage()
	if err != nil {
		t.Fatal(err)
	}
	if !first.Measuring {
		t.Error("the slow part is not said to be under way")
	}
	if it, ok := itemOf(first.Data, api.StorageThumbs, ""); !ok || !it.Pending || it.Bytes != 1000 {
		t.Errorf("thumbs.db while it is measured: %+v", it)
	}
	core.Life.Wait()
	got, _ := svc.Storage()
	if got.Measuring || told.Load() != 1 {
		t.Errorf("measuring %v, told %d times", got.Measuring, told.Load())
	}
	want := map[string]int64{
		api.StorageThumbsNormal: 200, api.StorageThumbsLarge: 300, api.StoragePreviews: 0, api.StorageAnimations: 120,
		api.StorageThumbsRest:  380,
		api.StorageVectorsRest: 300 - 2*4*vectors.BytesPerDim,
	}
	for kind, bytes := range want {
		if it, ok := itemOf(got.Data, kind, ""); !ok || it.Bytes != bytes {
			t.Errorf("%s: %+v, want %d bytes", kind, it, bytes)
		}
	}
	if _, ok := itemOf(got.Data, api.StorageThumbs, ""); ok {
		t.Error("thumbs.db is still one item")
	}
	held, _ := itemOf(got.Data, api.StorageVectors, "held")
	gone, _ := itemOf(got.Data, api.StorageVectors, "gone")
	if !held.Held || gone.Held || gone.Bytes != 4*vectors.BytesPerDim {
		t.Errorf("vectors by model: held %+v, gone %+v", held, gone)
	}
	if !got.Duplicates.Ready || got.Tables == nil {
		t.Errorf("duplicates %+v, tables %v", got.Duplicates, got.Tables)
	}
}

func TestAnOlderMeasurementDoesNotOverwriteANewerOne(t *testing.T) {
	var m storageMeter
	old := m.start(api.Storage{MeasuredMs: 1, Measuring: true})
	m.start(api.Storage{MeasuredMs: 2, Measuring: true})
	m.finish(old, &slowPart{duplicates: &api.StorageDuplicates{Ready: true}})
	if got, _ := m.get(); got.MeasuredMs != 2 || !got.Measuring || got.Duplicates.Ready {
		t.Errorf("the newer measurement changed: %+v", got)
	}
}

func TestStorageCountsExactDuplicatesBeyondOneCopy(t *testing.T) {
	core, _ := storageCore(t)
	ids, err := core.Lib.QueryIDs(tctx, c.Query{WholeLibrary: true, ShowHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := core.Lib.Files(tctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Size == 1 { // b.tif, notes.txt and sub/c.jpg: three copies of one byte
			if err := core.Lib.SetProbe(tctx, f.ID, c.ProbeInfo{Width: 2, Height: 2, MD5: "same", Format: "png"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	var slow slowPart
	if err := core.slowDuplicates(tctx, &slow); err != nil {
		t.Fatal(err)
	}
	if d := slow.duplicates; d == nil || d.Groups != 1 || d.Bytes != 2 {
		t.Errorf("one group of three copies of a byte: %+v", d)
	}
}

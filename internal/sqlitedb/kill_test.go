package sqlitedb_test

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/library/sqlitelib"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/vectors/sqlitevec"

	c "reflib/internal/contracts"
)

// The app killed during a write of each database (phase 4c): a process of
// this test binary writes to one store without end and is killed as the
// system would kill it; the file opened again passes the quick check, and
// every write is there whole or not at all.

// The environment of the writing process.
const (
	killStore = "REFLIB_KILL_STORE"
	killPath  = "REFLIB_KILL_PATH"
)

// Each library write is a scan batch of scanBatch files in one transaction.
const (
	scanBatch = 50
	scanDir   = `C:\killed`
)

// The thumbnails written are thumbSize bytes, the vectors vectorDim numbers.
const (
	thumbSize = 64 << 10
	vectorDim = 768
)

// A writer and a check for each store.
var killed = map[string]struct {
	write func(path string, ready func()) error
	check func(t *testing.T, path string)
}{
	"library": {writeLibrary, checkLibrary},
	"thumbs":  {writeThumbs, checkThumbs},
	"vectors": {writeVectors, checkVectors},
}

func TestAKillDuringWritesLeavesEachDatabaseWhole(t *testing.T) {
	t.Parallel()
	rounds := 3 // each a kill later into the writes
	if testing.Short() {
		rounds = 1
	}
	for _, store := range []string{"library", "thumbs", "vectors"} {
		t.Run(store, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), store+".db")
			for round := range rounds {
				killWriter(t, store, path, time.Duration(30+40*round)*time.Millisecond)
				dbtest.Must(t, sqlitedb.QuickCheck(ctx, path))
				killed[store].check(t, path)
			}
		})
	}
}

// TestKillWriter is the writing process; it runs only when started by
// killWriter.
func TestKillWriter(t *testing.T) {
	t.Parallel()
	store := os.Getenv(killStore)
	if store == "" {
		t.Skip("started by TestAKillDuringWritesLeavesEachDatabaseWhole")
	}
	once := false
	ready := func() {
		if !once {
			once = true
			fmt.Println("writing")
		}
	}
	if err := killed[store].write(os.Getenv(killPath), ready); err != nil {
		t.Fatal(err)
	}
}

// killWriter starts the writing process, lets it write for a while after
// its first write and kills it.
func killWriter(t *testing.T, store, path string, after time.Duration) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestKillWriter$", "-test.count=1")
	cmd.Env = append(os.Environ(), killStore+"="+store, killPath+"="+path)
	out, err := cmd.StdoutPipe()
	dbtest.Must(t, err)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	dbtest.Must(t, cmd.Start())
	lines := bufio.NewScanner(out)
	for lines.Scan() && !strings.Contains(lines.Text(), "writing") {
	}
	time.Sleep(after)
	dbtest.Must(t, cmd.Process.Kill())
	if err := cmd.Wait(); err == nil {
		t.Fatalf("the writer ended by itself: %s", stderr.String())
	}
}

// writeLibrary writes scan batches, numbered on from those there.
func writeLibrary(path string, ready func()) error {
	lib, err := sqlitelib.Open(ctx, path)
	if err != nil {
		return err
	}
	for i := countFiles(path) / scanBatch; ; i++ {
		entries := make([]c.ScanEntry, scanBatch)
		for k := range entries {
			entries[k] = c.ScanEntry{Name: fmt.Sprintf("b%06d-%02d.png", i, k), Kind: c.KindImage, Size: 1, ModifiedAt: time.Now()}
		}
		if err := lib.UpsertScan(ctx, scanDir, entries); err != nil {
			return err
		}
		ready()
	}
}

// countFiles is how many file rows library.db has; 0 for a new file.
func countFiles(path string) int {
	if !sqlitedb.Exists(path) {
		return 0
	}
	db, err := sqlitedb.Connect(path)
	if err != nil {
		return 0
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM files").Scan(&n); err != nil {
		return 0
	}
	return n
}

// checkLibrary: every scan batch is there with all its files.
func checkLibrary(t *testing.T, path string) {
	t.Helper()
	lib, err := sqlitelib.Open(ctx, path) // as the app opens it
	dbtest.Must(t, err)
	dbtest.Must(t, lib.Close())
	db, err := sqlitedb.Connect(path)
	dbtest.Must(t, err)
	defer func() { _ = db.Close() }()
	rows, err := db.QueryContext(ctx, "SELECT substr(name, 1, 7), count(*) FROM files GROUP BY 1")
	dbtest.Must(t, err)
	defer func() { _ = rows.Close() }()
	batches := 0
	for rows.Next() {
		var batch string
		var n int
		dbtest.Must(t, rows.Scan(&batch, &n))
		if n != scanBatch {
			t.Errorf("batch %s has %d of its %d files", batch, n, scanBatch)
		}
		batches++
	}
	dbtest.Must(t, rows.Err())
	if batches == 0 {
		t.Error("no batch was written")
	}
}

// thumbOf is the thumbnail of file id: its number in every byte.
func thumbOf(id int) []byte { return bytes.Repeat([]byte{byte(id)}, thumbSize) }

// storedThumbs is how many thumbnails are stored, from file 1 on.
func storedThumbs(store *sqlitethumbs.Store) (int, error) {
	n := 0
	for {
		_, ok, err := store.Get(ctx, c.FileID(n+1), c.ThumbNormal, "v")
		if err != nil || !ok {
			return n, err
		}
		n++
	}
}

// writeThumbs writes thumbnails, one file after another.
func writeThumbs(path string, ready func()) error {
	store, err := sqlitethumbs.Open(ctx, path)
	if err != nil {
		return err
	}
	n, err := storedThumbs(store)
	if err != nil {
		return err
	}
	for id := n + 1; ; id++ {
		if err := store.Put(ctx, c.FileID(id), c.ThumbNormal, "v", thumbOf(id)); err != nil {
			return err
		}
		ready()
	}
}

// checkThumbs: each thumbnail stored is whole.
func checkThumbs(t *testing.T, path string) {
	t.Helper()
	store, err := sqlitethumbs.Open(ctx, path)
	dbtest.Must(t, err)
	defer func() { dbtest.Must(t, store.Close()) }()
	n, err := storedThumbs(store)
	dbtest.Must(t, err)
	if n == 0 {
		t.Fatal("no thumbnail was written")
	}
	for id := 1; id <= n; id++ {
		got, _, err := store.Get(ctx, c.FileID(id), c.ThumbNormal, "v")
		dbtest.Must(t, err)
		if !bytes.Equal(got, thumbOf(id)) {
			t.Fatalf("the thumbnail of file %d is not the one written (%d bytes)", id, len(got))
		}
	}
}

// vectorOf is the vector of file id: its number, which half precision
// keeps exactly, in every place.
func vectorOf(id int) []float32 {
	v := make([]float32, vectorDim)
	for i := range v {
		v[i] = float32(id % 1000)
	}
	return v
}

// writeVectors writes vectors, one file after another.
func writeVectors(path string, ready func()) error {
	store, err := sqlitevec.Open(ctx, path)
	if err != nil {
		return err
	}
	n, err := store.CountVectors(ctx, "m")
	if err != nil {
		return err
	}
	for id := n + 1; ; id++ {
		if err := store.PutVector(ctx, "m", c.FileID(id), c.ViewRef{Kind: c.ViewImage}, vectorOf(id)); err != nil {
			return err
		}
		ready()
	}
}

// checkVectors: the vectors stored are files 1 to n, each whole.
func checkVectors(t *testing.T, path string) {
	t.Helper()
	store, err := sqlitevec.Open(ctx, path)
	dbtest.Must(t, err)
	defer func() { dbtest.Must(t, store.Close()) }()
	n, err := store.CountVectors(ctx, "m")
	dbtest.Must(t, err)
	if n == 0 {
		t.Fatal("no vector was written")
	}
	ids := make([]c.FileID, n)
	for i := range ids {
		ids[i] = c.FileID(i + 1)
	}
	got, err := store.GetVectors(ctx, "m", ids)
	dbtest.Must(t, err)
	for _, id := range ids {
		vs := got[id]
		if len(vs) != 1 || len(vs[0].Vec) != vectorDim || vs[0].Vec[0] != vectorOf(int(id))[0] || vs[0].Vec[vectorDim-1] != vectorOf(int(id))[0] {
			t.Fatalf("the vector of file %d is not the one written: %d views", id, len(vs))
		}
	}
}

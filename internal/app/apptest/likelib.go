package apptest

import (
	"encoding/json"
	"math/rand/v2"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/library/memlib"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// LikeLib is a library folder with three clusters of four files alike
// and twenty files alike to nothing; the first cluster is in the folder
// "sub". Every file has a vector of the active embedder "m": the
// look-alikes' and find similar's tests build on it, the feature's on a
// base and the assembly's on a core.
type LikeLib struct {
	Lib c.Library
	// Held is the vectors in memory, and Vectors the store that tells it
	// of a vector put.
	Held     *vectors.Loader
	Vectors  c.VectorStore
	Root     c.DirID
	Sub      c.DirID
	Clusters [][]c.FileID
	Centres  [][]float32
	R        *rand.Rand
}

// LikeDim is the length of the vectors of a LikeLib.
const LikeDim = 16

// Near is a unit vector about centre, sigma apart.
func Near(r *rand.Rand, centre []float32, sigma float64) []float32 {
	v := make([]float32, len(centre))
	for j := range v {
		v[j] = centre[j] + float32(sigma*r.NormFloat64()/4)
	}
	unit, _ := vectors.Normalised(v)
	return unit
}

// NewLikeLib makes the library, its folders and its vectors.
func NewLikeLib(t *testing.T) *LikeLib {
	t.Helper()
	ctx := Ctx
	lib := memlib.New()
	rootPath := filepath.Join(t.TempDir(), "lib")
	subPath := filepath.Join(rootPath, "sub")
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	entries := func(prefix string, n int) []c.ScanEntry {
		out := []c.ScanEntry{}
		for i := range n {
			out = append(out, c.ScanEntry{Name: prefix + string(rune('a'+i)) + ".png", Size: int64(i + 1), ModifiedAt: at})
		}
		return out
	}
	Must(t, lib.UpsertScan(ctx, subPath, entries("s", 4)))
	Must(t, lib.UpsertScan(ctx, rootPath, entries("r", 28)))
	root, err := lib.EnsureDir(ctx, rootPath)
	Must(t, err)
	sub, err := lib.EnsureDir(ctx, subPath)
	Must(t, err)
	Must(t, lib.SetLibrary(ctx, root.ID, true))
	Must(t, lib.PutModel(ctx, c.InstalledModel{ID: "m", Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`)}))
	Must(t, lib.SetActive(ctx, c.RoleEmbedderImage, "m"))
	store := vectors.NewMemory()
	held := vectors.NewLoader(store)
	l := &LikeLib{Lib: lib, Held: held, Vectors: held.Watch(store), Root: root.ID, Sub: sub.ID, R: rand.New(rand.NewPCG(3, 4))}
	l.fill(t, IDsIn(t, lib, sub.ID), IDsIn(t, lib, root.ID))
	return l
}

// IDsIn are the files of a folder by name.
func IDsIn(t *testing.T, lib c.Library, dir c.DirID) []c.FileID {
	t.Helper()
	out, err := lib.QueryIDs(Ctx, c.Query{Dirs: []c.DirID{dir}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	Must(t, err)
	return out
}

// fill gives the files of sub the first cluster, the first eight of the
// root's the other two, and the rest vectors of their own.
func (l *LikeLib) fill(t *testing.T, sub, root []c.FileID) {
	t.Helper()
	l.Clusters = [][]c.FileID{sub, root[:4], root[4:8]}
	zero := make([]float32, LikeDim)
	for _, members := range l.Clusters {
		centre := Near(l.R, zero, 1)
		l.Centres = append(l.Centres, centre)
		for _, f := range members {
			l.Put(t, f, Near(l.R, centre, 0.2))
		}
	}
	for _, f := range root[8:] {
		l.Put(t, f, Near(l.R, zero, 1))
	}
}

// Put stores a file's vector of the model "m".
func (l *LikeLib) Put(t *testing.T, f c.FileID, vec []float32) {
	t.Helper()
	Must(t, l.Vectors.PutVector(Ctx, "m", f, c.ViewRef{Kind: c.ViewImage}, vec))
}

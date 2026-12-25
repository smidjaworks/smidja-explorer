package exchanges

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// importedCollections imports into a library of a.png, b.png and c.png
// whose collections hold what here says an export with the collections of
// lines, each a name and its one file: the collections after it, and how
// many it left out.
func importedCollections(t *testing.T, here map[string]string, lines [][2]string) (map[string][]string, int) {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "Refs")
	must(t, os.MkdirAll(root, 0o755))
	names := []string{"a.png", "b.png", "c.png"}
	for _, name := range names {
		must(t, os.WriteFile(filepath.Join(root, name), []byte("body of "+name), 0o644))
	}
	rig := newExportRig(t, root)
	ids := rig.ids(t)
	for name, file := range here {
		col, err := rig.core.Lib.CreateCollection(tctx, 0, name)
		must(t, err)
		_, err = rig.core.Lib.AddToCollection(tctx, 0, col.ID, []c.FileID{ids[file]})
		must(t, err)
	}
	export := []string{`{"format":"reflib-export","version":2,"roots":[{"id":1,"path":"D:\\Refs","library":true,"files":3}],"counts":{"files":3}}`}
	for i, line := range lines {
		export = append(export, fmt.Sprintf(`{"type":"collection","id":%d,"name":%q}`, i+1, line[0]))
	}
	for i, line := range lines {
		body := []byte("body of " + line[1])
		sum := md5.Sum(body)
		export = append(export, fmt.Sprintf(`{"type":"file","root":1,"path":%q,"size":%d,"md5":%q,"collections":[[%d,0]]}`,
			line[1], len(body), hex.EncodeToString(sum[:]), i+1))
	}
	path := filepath.Join(dir, "e.jsonl")
	must(t, os.WriteFile(path, []byte(strings.Join(export, "\n")+"\n"), 0o644))
	rig.importInto(t, path)
	return rig.collections(t), rig.core.Now().Import.CollectionsLeft
}

// collections are the owner's collections and the names of their files.
func (r *exportRig) collections(t *testing.T) map[string][]string {
	t.Helper()
	have, err := r.core.Lib.Collections(tctx, c.NsfwAll)
	must(t, err)
	names := map[c.FileID]string{}
	for name, id := range r.ids(t) {
		names[id] = name
	}
	out := map[string][]string{}
	for _, col := range have {
		if col.Builtin != "" {
			continue
		}
		files, err := r.core.Lib.CollectionFiles(tctx, col.ID)
		must(t, err)
		for _, f := range files {
			out[col.Name] = append(out[col.Name], names[f])
		}
	}
	return out
}

// wantCollections checks which files each collection holds.
func wantCollections(t *testing.T, got, want map[string][]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("collections %v, want %v", got, want)
	}
	for name, files := range want {
		if !slices.Equal(got[name], files) {
			t.Errorf("%s holds %v, want %v", name, got[name], files)
		}
	}
}

// A collection whose name and whose "(imported)" one are taken by other
// files is left out and counted; the ones after it are still added.
func TestACollectionWithNoPlaceLeavesTheOnesAfterIt(t *testing.T) {
	t.Parallel()
	got, left := importedCollections(t,
		map[string]string{"Poses": "a.png", "Poses (imported)": "a.png"},
		[][2]string{{"Poses", "b.png"}, {"After", "c.png"}})
	wantCollections(t, got, map[string][]string{"Poses": {"a.png"}, "Poses (imported)": {"a.png"}, "After": {"c.png"}})
	if left != 1 {
		t.Errorf("%d collections said left out, want 1", left)
	}
}

// A collection the import made counts as there for the export's later ones:
// one of the name it was given gets a name of its own.
func TestACollectionMadeByTheImportIsThereForTheNext(t *testing.T) {
	t.Parallel()
	got, left := importedCollections(t,
		map[string]string{"Poses": "a.png"},
		[][2]string{{"Poses", "b.png"}, {"Poses (imported)", "c.png"}})
	wantCollections(t, got, map[string][]string{
		"Poses": {"a.png"}, "Poses (imported)": {"b.png"}, "Poses (imported) (imported)": {"c.png"},
	})
	if left != 0 {
		t.Errorf("%d collections said left out, want none", left)
	}
}

// unreadLib is a library with one file whose MD5 is never read.
type unreadLib struct{ c.Library }

func (unreadLib) HashCounts(context.Context, []c.DirID, int64) (c.HashCount, error) {
	return c.HashCount{Files: 1}, nil
}

// The time the background work is held does not count to the wait for the
// MD5s: after it the files still have importStall to be read.
func TestTheWaitForTheMD5sLeavesOutTheTimeHeld(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		const held = 10 * importStall
		k := &Exchanges{Base: &base.Base{Lib: unreadLib{}}}
		start, turns := time.Now(), 0
		turn := func(context.Context) bool {
			if turns++; turns == 2 {
				time.Sleep(held)
			}
			return true
		}
		must(t, k.WaitHashed(t.Context(), nil, func() bool { return true }, turn, func(c.HashCount) {}))
		if waited := time.Since(start); waited < held+importStall {
			t.Errorf("waited %s, %s of it held; want %s more", waited, held, importStall)
		}
	})
}

package browse

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// putFiles lists files into the folder at path and returns their IDs by name.
func putFiles(t *testing.T, lib c.Library, path string, names ...string) []c.FileID {
	t.Helper()
	entries := make([]c.ScanEntry, len(names))
	for i, n := range names {
		entries[i] = c.ScanEntry{Name: n, Kind: c.KindImage, Size: int64(i + 1), CreatedAt: time.Unix(int64(i), 0)}
	}
	must(t, lib.UpsertScan(tctx, path, entries))
	d, err := lib.EnsureDir(tctx, path)
	must(t, err)
	ids, err := lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	return ids
}

// found is what a search of the whole library for text finds, sorted.
func found(t *testing.T, k *Browser, text string) []c.FileID {
	t.Helper()
	q, _, ok, err := k.FilterQuery(tctx, api.Filter{Text: text, Scope: api.ScopeLibrary})
	must(t, err)
	if !ok {
		return nil
	}
	res, err := k.Listed(tctx, q)
	must(t, err)
	ids := make([]c.FileID, len(res.IDs))
	for i, id := range res.IDs {
		ids[i] = c.FileID(id)
	}
	slices.Sort(ids)
	return ids
}

func TestTheIndexerMakesTheIndexAgainForANewVersion(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib := memlib.New()
	k, _ := newBrowser(t, lib)
	path := filepath.Join(t.TempDir(), "lib")
	ids := putFiles(t, lib, path, "a.png", "b.png")
	d, err := lib.EnsureDir(ctx, path)
	must(t, err)
	must(t, lib.SetLibrary(ctx, d.ID, true))
	must(t, lib.SetNote(ctx, 0, ids[0], "unicorn"))
	for n := 1; n > 0; {
		n, err = search.IndexChunk(ctx, lib, 200)
		must(t, err)
	}
	must(t, lib.PutSetting(ctx, settingIndexed, `"0:an older index"`))

	var events []api.SearchIndex
	x := NewSearchIndexer(lib)
	x.Emit = func(name string, data any) {
		if s, ok := data.(api.SearchIndex); ok && name == api.EvSearchIndex {
			events = append(events, s)
		}
	}
	must(t, x.ensureVersion(ctx))
	cover, err := lib.SearchCoverage(ctx)
	must(t, err)
	if cover.Indexed != 0 || cover.Files != 2 {
		t.Fatalf("after a new version: %+v", cover)
	}
	must(t, x.pass(ctx))
	if got := found(t, k, "unicorn"); !slices.Equal(got, ids[:1]) {
		t.Errorf("found again: got %v, want %v", got, ids[:1])
	}
	if n := len(events); n == 0 || events[n-1].Indexed != 2 || events[n-1].Files != 2 {
		t.Errorf("search.index events %+v", events)
	}
	raw, _, _ := lib.Setting(ctx, settingIndexed)
	var stored string
	if json.Unmarshal([]byte(raw), &stored) != nil || stored != search.Version {
		t.Errorf("stored version %q", raw)
	}
}

// A leading "Best match" or "Your order" reaches the store as itself.
func TestSearchOrderKeepsTheLeadingKey(t *testing.T) {
	t.Parallel()
	for _, key := range []string{api.SortMatch, api.SortPosition} {
		got := searchOrderIn([]api.SortBy{{Key: key, Ascending: true}, {Key: "name", Ascending: true}})
		if len(got) == 0 || string(got[0].Key) != key {
			t.Errorf("%s: order sent %v", key, got)
		}
	}
}

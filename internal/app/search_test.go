package app

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

var ctx = tctx

// searchRig is a core over a library of synthetic files: lib/f0 to lib/f4,
// each with a folder deep below it, and a folder outside the library.
type searchRig struct {
	core *Core
	svc  *LibraryService
	lib  c.Library
	root string
	dirs map[string]c.DirID // by path from root, slashes
}

func newSearchRig(t *testing.T, lib c.Library) *searchRig {
	t.Helper()
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	return &searchRig{core: core, svc: NewLibraryService(core), lib: lib, root: t.TempDir(), dirs: map[string]c.DirID{}}
}

// put lists files into a folder, by path from root.
func (r *searchRig) put(t *testing.T, rel string, names ...string) []c.FileID {
	t.Helper()
	path := filepath.Join(r.root, filepath.FromSlash(rel))
	entries := make([]c.ScanEntry, len(names))
	for i, n := range names {
		entries[i] = c.ScanEntry{Name: n, Kind: c.KindImage, Size: int64(i + 1), CreatedAt: time.Unix(int64(len(r.dirs)*1000+i), 0)}
	}
	must(t, r.lib.UpsertScan(ctx, path, entries))
	d, err := r.lib.EnsureDir(ctx, path)
	must(t, err)
	r.dirs[rel] = d.ID
	ids, err := r.lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	return ids
}

// index writes every due row, as the indexer does.
func (r *searchRig) index(t *testing.T) {
	t.Helper()
	for {
		n, err := search.IndexChunk(ctx, r.lib, 200)
		must(t, err)
		if n == 0 {
			return
		}
	}
}

// find runs a search as the UI does and returns the IDs, sorted, with
// what the search said of itself.
func (r *searchRig) find(t *testing.T, f api.Filter) ([]c.FileID, api.SearchState) {
	t.Helper()
	res, err := r.svc.Query(ctx, f)
	must(t, err)
	ids := conv.Typed[c.FileID](res.IDs)
	slices.Sort(ids)
	return ids, res.Search
}

func sameIDs(t *testing.T, what string, got, want []c.FileID) {
	t.Helper()
	want = slices.Clone(want)
	slices.Sort(want)
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func TestSearchTextBecomesTheQuery(t *testing.T) {
	r := newSearchRig(t, memlib.New())
	top := r.put(t, "lib", "a.png", "b.png")
	deep := r.put(t, "lib/deep", "c.png")
	must(t, r.lib.SetLibrary(ctx, r.dirs["lib"], true))
	rim, err := r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	must(t, err)
	must(t, r.lib.PutAlias(ctx, 0, c.Alias{Text: "初音ミク", Tag: rim}))
	must(t, r.lib.SetState(ctx, 0, []c.FileID{top[0], deep[0]}, rim, c.TagConfirmed))
	must(t, r.lib.SetNote(ctx, 0, top[1], "golden armor"))
	r.index(t)
	in := func(text, scope string) api.Filter {
		return api.Filter{Text: text, Dirs: []int64{int64(r.dirs["lib"])}, Scope: scope}
	}

	got, state := r.find(t, in("tag:rim_light", ""))
	sameIDs(t, "a tag, below by default", got, []c.FileID{top[0], deep[0]})
	if !state.Active || state.Words || state.Scope != api.ScopeBelow {
		t.Errorf("state %+v", state)
	}
	got, _ = r.find(t, in("tag:初音ミク", api.ScopeFolder))
	sameIDs(t, "a tag by its alias, this folder", got, []c.FileID{top[0]})
	got, _ = r.find(t, in("-tag:rim_light", api.ScopeFolder))
	sameIDs(t, "without the tag", got, []c.FileID{top[1]})
	got, state = r.find(t, in("tag:nothing golden", ""))
	sameIDs(t, "an unknown tag finds nothing", got, nil)
	if !slices.Equal(state.UnknownTags, []string{"nothing"}) || !state.Words {
		t.Errorf("unknown tags %+v", state)
	}
	got, _ = r.find(t, in("artist:rim_light", ""))
	sameIDs(t, "a tag of another kind is no match", got, nil)
	got, state = r.find(t, in("gold* kind:image", api.ScopeLibrary))
	sameIDs(t, "words of the whole library", got, []c.FileID{top[1]})
	if state.Scope != api.ScopeLibrary {
		t.Errorf("scope %q", state.Scope)
	}
	got, state = r.find(t, in("kind:sculpture", ""))
	sameIDs(t, "an unknown kind finds nothing", got, nil)
	if !slices.Equal(state.UnknownKinds, []string{"sculpture"}) {
		t.Errorf("unknown kinds %+v", state.UnknownKinds)
	}
	got, state = r.find(t, in("batch:nowhere", ""))
	sameIDs(t, "an unknown batch finds nothing", got, nil)
	if !slices.Equal(state.UnknownBatches, []string{"nowhere"}) {
		t.Errorf("unknown batches %+v", state.UnknownBatches)
	}
	got, state = r.find(t, api.Filter{Dirs: []int64{int64(r.dirs["lib"])}})
	sameIDs(t, "no search: the folder as shown", got, top)
	if state.Active {
		t.Errorf("no search is active: %+v", state)
	}
}

func TestBestMatchIsOfferedWhileWordsAreSearched(t *testing.T) {
	r := newSearchRig(t, memlib.New())
	ids := r.put(t, "lib", "a.png", "b.png", "c-armory.png")
	must(t, r.lib.SetLibrary(ctx, r.dirs["lib"], true))
	must(t, r.lib.SetNote(ctx, 0, ids[0], "armor and a long note about other things"))
	must(t, r.lib.SetNote(ctx, 0, ids[1], "armor armor"))
	r.index(t)
	f := api.Filter{Text: "armor", Dirs: []int64{int64(r.dirs["lib"])}, Order: []api.SortBy{{Key: api.SortMatch}}}
	res, err := r.svc.Query(ctx, f)
	must(t, err)
	if want := []int64{int64(ids[1]), int64(ids[0]), int64(ids[2])}; !slices.Equal(res.IDs, want) {
		t.Errorf("best match: %v, want %v", res.IDs, want)
	}
	if !res.Search.Words || len(res.Times) != 0 {
		t.Errorf("result %+v", res)
	}
}

func TestMatchesMarkTheWordsWithTheSameFolding(t *testing.T) {
	r := newSearchRig(t, memlib.New())
	ids := r.put(t, "lib", "a.png")
	outside := r.put(t, "elsewhere", "armor-ref.png")
	must(t, r.lib.SetLibrary(ctx, r.dirs["lib"], true))
	must(t, r.lib.SetNote(ctx, 0, ids[0], "😀 Golden Ärmor at dusk"))
	must(t, r.lib.SetNote(ctx, 0, outside[0], "armor"))
	r.index(t)
	got, err := r.svc.Matches([]int64{int64(ids[0]), int64(outside[0]), 999}, "armor golden -dusk")
	must(t, err)
	if len(got) != 2 {
		t.Fatalf("matches %+v", got)
	}
	want := api.RowMatch{
		ID: int64(ids[0]), Field: search.FieldNote, Excerpt: "😀 Golden Ärmor at dusk",
		Marks: []api.TextSpan{{Start: 3, End: 9}, {Start: 10, End: 15}},
	}
	if fmt.Sprint(got[0]) != fmt.Sprint(want) {
		t.Errorf("library file: %+v, want %+v", got[0], want)
	}
	if got[1].Field != search.FieldName || got[1].Excerpt != "armor-ref.png" {
		t.Errorf("outside the library only the name is looked at: %+v", got[1])
	}
}

func TestASentenceMatchesTheDescriptionsSentenceThatFitsIt(t *testing.T) {
	r := newSearchRig(t, memlib.New())
	ids := r.put(t, "lib", "a.png", "b.png")
	must(t, r.lib.SetLibrary(ctx, r.dirs["lib"], true))
	payload, err := json.Marshal(c.Caption{Text: "A knight on a hill. A torn banner at dusk."})
	must(t, err)
	must(t, r.lib.PutEvidence(ctx, []c.Evidence{{
		File: ids[0], Producer: c.ProducerCaptioner, Kind: c.EvidenceCaption, Model: "d", Payload: payload,
	}}))
	got, err := r.svc.Matches([]int64{int64(ids[0]), int64(ids[1])}, `like:"a banner at dusk"`)
	must(t, err)
	if len(got) != 1 || got[0].ID != int64(ids[0]) || got[0].Field != search.FieldDescribed ||
		got[0].Excerpt != "A torn banner at dusk." || len(got[0].Marks) != 2 {
		t.Errorf("matches %+v: want the described file's fitting sentence only", got)
	}
}

func TestTheIndexerMakesTheIndexAgainForANewVersion(t *testing.T) {
	lib := memlib.New()
	r := newSearchRig(t, lib)
	ids := r.put(t, "lib", "a.png", "b.png")
	must(t, lib.SetLibrary(ctx, r.dirs["lib"], true))
	must(t, lib.SetNote(ctx, 0, ids[0], "unicorn"))
	r.index(t)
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
	got, _ := r.find(t, api.Filter{Text: "unicorn", Scope: api.ScopeLibrary})
	sameIDs(t, "found again", got, ids[:1])
	if n := len(events); n == 0 || events[n-1].Indexed != 2 || events[n-1].Files != 2 {
		t.Errorf("search.index events %+v", events)
	}
	raw, _, _ := lib.Setting(ctx, settingIndexed)
	var stored string
	if json.Unmarshal([]byte(raw), &stored) != nil || stored != search.Version {
		t.Errorf("stored version %q", raw)
	}
}

func TestTheIndexerRunsAndStops(t *testing.T) {
	lib := memlib.New()
	r := newSearchRig(t, lib)
	ids := r.put(t, "lib", "a.png")
	must(t, lib.SetLibrary(ctx, r.dirs["lib"], true))
	must(t, lib.SetNote(ctx, 0, ids[0], "unicorn"))
	var held atomic.Bool
	held.Store(true)
	x := NewSearchIndexer(lib)
	r.core.UseSearchIndex(x)
	x.Held = held.Load
	x.Start()
	defer x.Stop()
	time.Sleep(50 * time.Millisecond)
	if cover, _ := lib.SearchCoverage(ctx); cover.Indexed != 0 {
		t.Fatalf("held, it wrote: %+v", cover)
	}
	held.Store(false)
	deadline := time.Now().Add(5 * time.Second)
	for {
		status, err := r.svc.SearchIndex()
		must(t, err)
		if status.Indexed == 1 && status.Files == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("never indexed: %+v", status)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// synthetic is what the 500 synthetic files of phase 3's search test were
// made with: each file's folder and the words it carries where.
type synthetic struct {
	folder  map[c.FileID]string // lib/f0 ... lib/f4, or lib/fN/deep
	byWhere map[string][]c.FileID
}

// syntheticWords is a word per place the index reads; a file carries the
// word of a place when its number says so.
var syntheticWords = []struct {
	where, word string
	every       int
}{
	{"name", "dragon", 3},
	{"note", "lantern", 4},
	{"sidecar", "hatsune_miku", 5},
	{"meta", "moonlit", 6},
	{"tag", "rim_light", 7},
}

// fillSynthetic makes 500 library files with names, notes, sidecars,
// metadata and confirmed tags, 50 to a folder.
func fillSynthetic(t *testing.T, r *searchRig) synthetic {
	t.Helper()
	s := synthetic{folder: map[c.FileID]string{}, byWhere: map[string][]c.FileID{}}
	var files []c.FileID
	for f := range 10 {
		rel := fmt.Sprintf("lib/f%d", f/2)
		if f%2 == 1 {
			rel += "/deep"
		}
		names := make([]string, 50)
		for i := range names {
			n := f*50 + i
			names[i] = fmt.Sprintf("img-%03d.png", n)
			if n%3 == 0 {
				names[i] = fmt.Sprintf("img-%03d-dragon.png", n)
			}
		}
		for _, id := range r.put(t, rel, names...) {
			s.folder[id] = rel
			files = append(files, id)
		}
	}
	must(t, r.lib.SetLibrary(ctx, r.dirs["lib/f0"], true))
	for f := 1; f < 5; f++ {
		must(t, r.lib.SetLibrary(ctx, r.dirs[fmt.Sprintf("lib/f%d", f)], true))
	}
	carry(t, r, files, &s)
	return s
}

// carry gives each file the words of its number.
func carry(t *testing.T, r *searchRig, files []c.FileID, s *synthetic) {
	t.Helper()
	tag, err := r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	must(t, err)
	meta, _ := json.Marshal(map[string]string{
		"png.Title":      "Moonlit study",
		"png.parameters": "knight in moonlit armor\nNegative prompt: blurry, watermark\nSteps: 20",
	})
	sidecar, _ := json.Marshal([]c.RawTag{{Text: "hatsune_miku", Score: 1}})
	for n, id := range files {
		for _, w := range syntheticWords {
			if n%w.every == 0 {
				s.byWhere[w.where] = append(s.byWhere[w.where], id)
			}
		}
		if n%4 == 0 {
			must(t, r.lib.SetNote(ctx, 0, id, fmt.Sprintf("Lantern study %d", n)))
		}
		ev := []c.Evidence{}
		if n%5 == 0 {
			ev = append(ev, c.Evidence{File: id, Producer: c.ProducerSidecar, Model: "txt", Kind: c.EvidenceRawTags, Payload: sidecar})
		}
		if n%6 == 0 {
			ev = append(ev, c.Evidence{File: id, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: meta})
		}
		must(t, r.lib.PutEvidence(ctx, ev))
	}
	must(t, r.lib.SetState(ctx, 0, s.byWhere["tag"], tag, c.TagConfirmed))
}

// within is the files of want in the folders a scope of rel covers.
func (s synthetic) within(want []c.FileID, rel, scope string) []c.FileID {
	var out []c.FileID
	for _, id := range want {
		f := s.folder[id]
		switch {
		case scope == api.ScopeLibrary,
			scope == api.ScopeFolder && f == rel,
			scope == api.ScopeBelow && (f == rel || f == rel+"/deep"):
			out = append(out, id)
		}
	}
	return out
}

// TestPhase3SearchFindsTheSyntheticFilesAgain is the search half of phase
// 3's Done-when (ADR 0045): 500 synthetic files found again by tag: and by
// words from their names, notes, sidecars and metadata, in the folder,
// below it and across the library, through the background indexer and
// the SQLite store.
func TestPhase3SearchFindsTheSyntheticFilesAgain(t *testing.T) {
	lib, err := sqlitelib.Open(ctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	must(t, err)
	t.Cleanup(func() { _ = lib.Close() })
	r := newSearchRig(t, lib)
	s := fillSynthetic(t, r)
	x := NewSearchIndexer(lib)
	r.core.UseSearchIndex(x)
	start := time.Now()
	x.Start()
	waitIndexed(t, r, 500)
	x.Stop()
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("indexing 500 files took %v", took)
	}
	texts := map[string]string{"name": "dragon", "note": "lantern", "sidecar": "miku", "meta": "moonlit", "tag": "tag:rim_light"}
	for where, text := range texts {
		for _, scope := range []string{api.ScopeFolder, api.ScopeBelow, api.ScopeLibrary} {
			got, _ := r.find(t, api.Filter{Text: text, Dirs: []int64{int64(r.dirs["lib/f2"])}, Scope: scope})
			sameIDs(t, where+" in "+scope, got, s.within(s.byWhere[where], "lib/f2", scope))
		}
	}
	got, _ := r.find(t, api.Filter{Text: "watermark", Scope: api.ScopeLibrary})
	sameIDs(t, "the negative prompt is not indexed", got, nil)
	got, _ = r.find(t, api.Filter{Text: "lantern -tag:rim_light", Scope: api.ScopeLibrary})
	want := slices.DeleteFunc(slices.Clone(s.byWhere["note"]), func(id c.FileID) bool { return slices.Contains(s.byWhere["tag"], id) })
	sameIDs(t, "a word without a tag", got, want)
}

// waitIndexed waits until the index covers n files.
func waitIndexed(t *testing.T, r *searchRig, n int) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		status, err := r.svc.SearchIndex()
		must(t, err)
		if status.Files == n && status.Indexed == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the index covers %d of %d files", status.Indexed, status.Files)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A leading "Best match" or "Your order" reaches the store as itself.
func TestSearchOrderKeepsTheLeadingKey(t *testing.T) {
	for _, key := range []string{api.SortMatch, api.SortPosition} {
		got := searchOrderIn([]api.SortBy{{Key: key, Ascending: true}, {Key: "name", Ascending: true}})
		if len(got) == 0 || string(got[0].Key) != key {
			t.Errorf("%s: order sent %v", key, got)
		}
	}
}

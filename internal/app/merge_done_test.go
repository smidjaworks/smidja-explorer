package app

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sources"

	c "reflib/internal/contracts"
)

// The "done when" of phase 3's merge and review (ADR 0045): 500 synthetic
// library files with sidecars, keywords inside them, known names and
// recorded origins get the expected suggestions, unsure items, no conflict
// (two artists are a collaboration, ADR 0049 §8) and new names, the same again after a second run, and can be reviewed.
// The evidence is written as the app writes it (sources.Derive and
// SaveSourceRead, the probe's metadata through PutEvidence), into the
// SQLite library the app opens; the merge is the app's own.
//
// The search part of the "done when" (found again by tag: and by words) is
// the search index's: its triggers mark the files whose confirmed tags change,
// and libtest's AConfirmInReviewIsFoundByTag checks a confirm in review.

// settleSpy is the library, counting the review's answers.
type settleSpy struct {
	c.Library
	calls int
	files int
}

func (s *settleSpy) SettleTags(ctx context.Context, step c.StepID, files []c.FileID, d []c.TagDecision) error {
	s.calls++
	s.files += len(files)
	return s.Library.SettleTags(ctx, step, files, d)
}

// mergeRig is the library of the test, its core, merge and review.
type mergeRig struct {
	lib    *settleSpy
	core   *Core
	merge  *Merge
	review *ReviewService
	ev     *events
	tags   map[string]c.TagID
	files  map[int][]c.FileID // by group: file i is in group i % 10
	path   string             // of library.db
}

// doneFiles is how many files the rig lists: the 500 of the phase's done
// when, and 200 under -short, still more than two of the merge's chunks.
// File i is in group i % 10, of doneGroup files.
func doneFiles() int {
	if testing.Short() {
		return 200
	}
	return 500
}

// doneGroup is how many files one of the rig's ten groups holds.
func doneGroup() int { return doneFiles() / 10 }

func newMergeRig(t *testing.T) *mergeRig {
	t.Helper()
	ctx := tctx
	path := filepath.Join(t.TempDir(), sqlitelib.FileName)
	lib, err := sqlitelib.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	r := &mergeRig{lib: &settleSpy{Library: lib}, ev: &events{}, tags: map[string]c.TagID{}, files: map[int][]c.FileID{}, path: path}
	r.core = NewCore(r.lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	r.core.UseEvents(r.ev.Add)
	t.Cleanup(r.core.TagsChanged.Close)
	r.core.Counts.Start()
	t.Cleanup(r.core.Counts.Stop)
	r.merge = NewMerge(r.lib)
	r.core.UseMerge(r.merge)
	r.review = NewReviewService(r.core)
	r.vocabulary(t)
	r.library(t)
	return r
}

// vocabulary makes the tags the owner already has.
func (r *mergeRig) vocabulary(t *testing.T) {
	t.Helper()
	for _, tag := range []c.Tag{
		{Type: c.TagCharacter, Name: "Hatsune Miku"},
		{Type: c.TagSeries, Name: "Vocaloid"},
		{Type: c.TagGeneral, Name: "portrait"},
		{Type: c.TagGeneral, Name: "rim light"},
		{Type: c.TagArtist, Name: "alpha"},
		{Type: c.TagArtist, Name: "beta"},
		{Type: c.TagArtist, Name: "gamma"},
	} {
		id, err := r.lib.PutTag(tctx, 0, tag)
		if err != nil {
			t.Fatal(err)
		}
		r.tags[tag.Name] = id
	}
}

// library lists the doneFiles files in a library folder and writes their
// evidence.
func (r *mergeRig) library(t *testing.T) {
	t.Helper()
	ctx := tctx
	dir, err := r.lib.EnsureDir(ctx, filepath.Join(t.TempDir(), "refs"))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.lib.SetLibrary(ctx, dir.ID, true); err != nil {
		t.Fatal(err)
	}
	entries := make([]c.ScanEntry, doneFiles())
	for i := range doneFiles() {
		entries[i] = c.ScanEntry{Name: doneName(i), Kind: c.KindImage, Size: int64(i + 1), CreatedAt: time.Unix(int64(i), 0), ModifiedAt: time.Unix(int64(i), 0)}
	}
	if err := r.lib.UpsertScan(ctx, dir.Path, entries); err != nil {
		t.Fatal(err)
	}
	ids, err := r.lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir.ID}, Order: []c.SortBy{{Key: c.SortCreated, Ascending: true}}})
	if err != nil || len(ids) != doneFiles() {
		t.Fatalf("%d files listed, %v", len(ids), err)
	}
	for i, id := range ids {
		r.files[i%10] = append(r.files[i%10], id)
		r.evidence(t, i, id)
	}
}

// doneName is file i's name: its group gives the pattern.
func doneName(i int) string {
	switch i % 10 {
	case 2:
		return fmt.Sprintf("__hatsune_miku_vocaloid_drawn_by_alpha__%032x.png", i)
	}
	return fmt.Sprintf("file_%03d.png", i)
}

// The sidecars of each group: format and text.
var doneSidecars = map[int][][2]string{
	0: {{sources.FormatText, "hatsune_miku, portrait"}},
	1: {{sources.FormatJSON, `{"tags": ["portrait"]}`}},
	3: {{sources.FormatJSON, `{"artist": "alpha"}`}, {sources.FormatText, "artist:beta"}},
	4: {{sources.FormatText, "neko_mimi, highres, portrait"}},
	7: {{sources.FormatJSON, `{"tags": ["初音ミク", "portrait"]}`}},
	8: {{sources.FormatText, "portrait"}},
	9: {{sources.FormatText, "portrait, rim_light"}},
}

// evidence writes what reading file i's sources and probing it would.
func (r *mergeRig) evidence(t *testing.T, i int, id c.FileID) {
	t.Helper()
	in := sources.Input{File: id, Name: doneName(i)}
	for _, s := range doneSidecars[i%10] {
		in.Sidecars = append(in.Sidecars, sources.Parse(s[0], s[1]))
	}
	if i%10 == 5 {
		in.Origin, in.HasOrigin = c.Origin{ReferrerURL: fmt.Sprintf("https://x.com/gamma/status/%d", 1000+i)}, true
	}
	if err := r.lib.SaveSourceRead(tctx, sources.Derive(in)); err != nil {
		t.Fatal(err)
	}
	switch i % 10 {
	case 1:
		r.probe(t, id, xmpPacket([]string{"portrait"}, ""))
	case 6:
		r.probe(t, id, xmpPacket([]string{"Rim Light"}, "beta"))
	}
}

// probe stores the metadata the worker's probe read, as keepProbe does.
func (r *mergeRig) probe(t *testing.T, id c.FileID, packet string) {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"xmp.packet": packet})
	if err := r.lib.PutEvidence(tctx, []c.Evidence{{
		File: id, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload,
	}}); err != nil {
		t.Fatal(err)
	}
}

// xmpPacket is an XMP packet with subjects and a creator.
func xmpPacket(subjects []string, creator string) string {
	body := "<dc:subject><rdf:Bag>"
	for _, s := range subjects {
		body += "<rdf:li>" + s + "</rdf:li>"
	}
	body += "</rdf:Bag></dc:subject>"
	if creator != "" {
		body += "<dc:creator><rdf:Seq><rdf:li>" + creator + "</rdf:li></rdf:Seq></dc:creator>"
	}
	return `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/">` + body + `</rdf:Description></rdf:RDF></x:xmpmeta>`
}

// run merges every file due and returns the files whose suggestions or
// items changed.
func (r *mergeRig) run(t *testing.T) []c.FileID {
	t.Helper()
	var changed []c.FileID
	r.merge.Changed = func(files []c.FileID) { changed = append(changed, files...) }
	if err := r.merge.pass(tctx); err != nil {
		t.Fatal(err)
	}
	due, err := r.lib.MergeDue(tctx, 1)
	if err != nil || len(due) != 0 {
		t.Fatalf("still due after a pass: %v %v", due, err)
	}
	return changed
}

// state is every file's tags and items, to compare two runs by.
func (r *mergeRig) state(t *testing.T) string {
	t.Helper()
	var all []any
	for g := range 10 {
		for _, id := range r.files[g] {
			a, err := r.lib.Assignments(tctx, id)
			if err != nil {
				t.Fatal(err)
			}
			items, err := r.lib.ReviewOf(tctx, id)
			if err != nil {
				t.Fatal(err)
			}
			for i := range a {
				a[i].UpdatedAt = time.Time{}
			}
			for i := range items {
				items[i].ID = 0
			}
			all = append(all, a, items)
		}
	}
	b, _ := json.Marshal(all)
	return string(b)
}

// groupFiles is how many files each group of a kind has, by key.
func (r *mergeRig) groupFiles(t *testing.T, kind string) map[string]int {
	t.Helper()
	page, err := r.review.Groups(tctx, kind, api.ReviewQuery{}, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, g := range page.Groups {
		out[g.Key] = g.Files
	}
	return out
}

func (r *mergeRig) key(names ...string) string {
	tags := make([]c.TagID, len(names))
	for i, n := range names {
		tags[i] = r.tags[n]
	}
	slices.Sort(tags)
	return c.ReviewKey(tags)
}

func TestMergeAndReviewDoneWhen(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	if changed := r.run(t); len(changed) != doneFiles() { // every group has something to review
		t.Errorf("%d files changed by the first run, want all", len(changed))
	}
	r.checkFirstRun(t)
	first := r.state(t)
	if err := r.lib.MarkAllMergeDue(tctx); err != nil {
		t.Fatal(err)
	}
	if changed := r.run(t); len(changed) != 0 {
		t.Errorf("a second run changed %d files", len(changed))
	}
	if r.state(t) != first {
		t.Error("a second run gave another result")
	}
	r.checkBulkConfirm(t)
	r.checkRejection(t)
	r.checkMapping(t)
	r.checkConfirmFile(t)
}

// checkFirstRun checks the suggestions, unsure items, conflicts and new
// names of each group: group 3's two artists are both suggested.
func (r *mergeRig) checkFirstRun(t *testing.T) {
	t.Helper()
	g := doneGroup()
	want := map[string]int{
		r.key("portrait"): 6 * g, r.key("Hatsune Miku"): g, r.key("alpha"): 2 * g,
		r.key("gamma"): g, r.key("rim light"): 2 * g, r.key("beta"): 2 * g,
	}
	if got := r.groupFiles(t, "suggested"); !reflect.DeepEqual(got, want) {
		t.Errorf("suggestions %v, want %v", got, want)
	}
	if got, want := r.groupFiles(t, "unsure"), map[string]int{r.key("Hatsune Miku"): g, r.key("Vocaloid"): g}; !reflect.DeepEqual(got, want) {
		t.Errorf("unsure %v, want %v", got, want)
	}
	if got, want := r.groupFiles(t, "conflict"), map[string]int{}; !reflect.DeepEqual(got, want) {
		t.Errorf("conflicts %v, want %v", got, want)
	}
	if got, want := r.groupFiles(t, "unresolved"), map[string]int{"neko mimi": g, "初音ミク": g}; !reflect.DeepEqual(got, want) {
		t.Errorf("new names %v, want %v", got, want)
	}
	counts := reviewNow(t, r.core)
	if counts.Suggested != 14*g || counts.Unsure != 2*g || counts.Conflicts != 0 || counts.NewNames != 2 ||
		counts.Files != doneFiles() {
		t.Errorf("counts %+v", counts)
	}
	r.checkGroupValues(t)
	r.checkIgnored(t, r.files[4][0], "highres")
	r.checkConfidence(t, r.files[5][0], "gamma", 0.7) // a Twitter/X account, at its trust (ADR 0049 §5)
	r.checkConfidence(t, r.files[1][0], "portrait", 0.94)
	r.checkConfidence(t, r.files[0][0], "Hatsune Miku", 0.8)
}

// checkConfidence checks one suggestion and its evidence.
func (r *mergeRig) checkConfidence(t *testing.T, file c.FileID, tag string, want float64) {
	t.Helper()
	fr, err := r.review.FileReview(int64(file))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range fr.Entries {
		if e.Kind == string(c.ReviewSuggested) && e.Candidates[0].Tag == int64(r.tags[tag]) {
			if e.Score != want || len(e.Candidates[0].Evidence) == 0 {
				t.Errorf("%s on file %d: %+v, want %v", tag, file, e, want)
			}
			return
		}
	}
	t.Errorf("%s is not suggested on file %d: %+v", tag, file, fr.Entries)
}

// checkBulkConfirm confirms portrait on the files of its six groups in one call.
func (r *mergeRig) checkBulkConfirm(t *testing.T) {
	t.Helper()
	files, err := r.review.GroupFiles("suggested", r.key("portrait"))
	if err != nil || len(files) != 6*doneGroup() {
		t.Fatalf("%d files of portrait, %v", len(files), err)
	}
	chosen := conv.Map(files, func(f api.ReviewFile) int64 { return f.File })
	if _, err := r.review.Confirm(chosen, int64(r.tags["portrait"])); err != nil {
		t.Fatal(err)
	}
	if r.lib.calls != 1 || r.lib.files != 6*doneGroup() {
		t.Errorf("the bulk confirm took %d calls over %d files; want one over %d", r.lib.calls, r.lib.files, 6*doneGroup())
	}
	r.run(t)
	counts, err := r.lib.CountTags(tctx, conv.Typed[c.FileID](chosen))
	if err != nil || counts[r.tags["portrait"]] != 6*doneGroup() {
		t.Errorf("portrait confirmed on %d files, %v", counts[r.tags["portrait"]], err)
	}
	if _, ok := r.groupFiles(t, "suggested")[r.key("portrait")]; ok {
		t.Error("portrait is still suggested")
	}
}

// checkConfirmFile confirms every suggestion on one file in one call; the
// file is due for the merge until it has run.
func (r *mergeRig) checkConfirmFile(t *testing.T) {
	t.Helper()
	file, tags := r.severalSuggested(t)
	calls := r.lib.calls
	if _, err := r.review.ConfirmFile(int64(file), append(tags, tags[0])); err != nil {
		t.Fatal(err)
	}
	if r.lib.calls != calls+1 {
		t.Errorf("confirming %d tags took %d calls, want one", len(tags), r.lib.calls-calls)
	}
	if after, err := r.review.FileReview(int64(file)); err != nil || !after.Due {
		t.Errorf("after the answer: due %v, %v", after.Due, err)
	}
	r.run(t)
	after, err := r.review.FileReview(int64(file))
	if err != nil || after.Due {
		t.Fatalf("after the merge: due %v, %v", after.Due, err)
	}
	for _, e := range after.Entries {
		if e.Kind == string(c.ReviewSuggested) {
			t.Errorf("still suggested on file %d: %+v", file, e)
		}
	}
}

// severalSuggested finds a file with more than one suggestion, not due.
func (r *mergeRig) severalSuggested(t *testing.T) (c.FileID, []int64) {
	t.Helper()
	for g := range 10 {
		file := r.files[g][0]
		fr, err := r.review.FileReview(int64(file))
		if err != nil || fr.Due {
			t.Fatalf("file %d: due %v, %v", file, fr.Due, err)
		}
		var tags []int64
		for _, e := range fr.Entries {
			if e.Kind == string(c.ReviewSuggested) {
				tags = append(tags, e.Candidates[0].Tag)
			}
		}
		if len(tags) > 1 {
			return file, tags
		}
	}
	t.Fatal("no file has several suggestions")
	return 0, nil
}

// checkRejection rejects rim light on group 9 and gives those files more
// evidence for it: it is never suggested there again.
func (r *mergeRig) checkRejection(t *testing.T) {
	t.Helper()
	rim := r.tags["rim light"]
	if _, err := r.review.Reject(conv.Plain(r.files[9]), int64(rim)); err != nil {
		t.Fatal(err)
	}
	for _, id := range r.files[9] {
		r.probe(t, id, xmpPacket([]string{"rim light"}, ""))
	}
	r.run(t)
	for _, id := range r.files[9] {
		a, err := r.lib.Assignments(tctx, id)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range a {
			if x.Tag == rim && x.State != c.TagRejected {
				t.Fatalf("rim light on file %d is %s again", id, x.State)
			}
		}
	}
	if got := r.groupFiles(t, "suggested")[r.key("rim light")]; got != doneGroup() {
		t.Errorf("rim light suggested on %d files, want group 6's %d", got, doneGroup())
	}
}

// checkMapping maps the new name 初音ミク to Hatsune Miku: every file that
// has it gets the tag suggested.
func (r *mergeRig) checkMapping(t *testing.T) {
	t.Helper()
	if _, err := r.review.MapName("初音ミク", int64(r.tags["Hatsune Miku"])); err != nil {
		t.Fatal(err)
	}
	r.run(t)
	if got := r.groupFiles(t, "unresolved"); !reflect.DeepEqual(got, map[string]int{"neko mimi": doneGroup()}) {
		t.Errorf("new names after the mapping %v", got)
	}
	files, err := r.review.GroupFiles("suggested", r.key("Hatsune Miku"))
	if err != nil || len(files) != 2*doneGroup() {
		t.Fatalf("Hatsune Miku suggested on %d files, want groups 0 and 7, %v", len(files), err)
	}
	eventually(t, "counts.changed with one new name", func() bool {
		ev, ok := r.ev.Last(api.EvCountsChanged).(api.CountsChanged)
		return ok && ev.Review != nil && ev.Review.NewNames == 1
	})
}

// checkGroupValues checks a group's mean confidence and the producers of
// its files.
func (r *mergeRig) checkGroupValues(t *testing.T) {
	t.Helper()
	page, err := r.review.Groups(tctx, "unsure", api.ReviewQuery{}, 0, 10)
	if err != nil || len(page.Groups) != 2 || page.Groups[0].Score != 0.5 || page.Groups[0].Site != "danbooru" {
		t.Errorf("the unsure groups %+v, %v", page, err)
	}
	files, err := r.review.GroupFiles("suggested", r.key("rim light"))
	if err != nil || len(files) != 2*doneGroup() {
		t.Fatalf("rim light: %d files, %v", len(files), err)
	}
	by := map[string]int{}
	for _, f := range files {
		for _, p := range f.Producers {
			by[p]++
		}
	}
	if want := map[string]int{c.ProducerSidecar: doneGroup(), c.ProducerMetadata: doneGroup()}; !reflect.DeepEqual(by, want) {
		t.Errorf("the producers of rim light %v, want %v", by, want)
	}
}

// checkIgnored checks that a file lists an ignored name of its evidence.
func (r *mergeRig) checkIgnored(t *testing.T, file c.FileID, name string) {
	t.Helper()
	fr, err := r.review.FileReview(int64(file))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range fr.Entries {
		if e.Kind == reviewIgnored && e.Name == name && e.Score == 0 && len(e.Candidates[0].Evidence) == 1 {
			return
		}
	}
	t.Errorf("%s is not listed ignored on file %d: %+v", name, file, fr.Entries)
}

// reviewNow is the review counts once the service counted them again after
// every write so far.
func reviewNow(t *testing.T, k *Core) api.ReviewCount {
	t.Helper()
	seq := int64(k.Counts.Seq())
	k.Counts.Start() // every count again, the review's with them
	var out api.ReviewCount
	eventually(t, "the review counts as of the last write", func() bool {
		var err error
		out, err = NewReviewService(k).Counts()
		return err == nil && out.AsOf >= seq
	})
	return out
}

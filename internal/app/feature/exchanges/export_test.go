package exchanges

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// copyTree copies the files below from to the same paths below to, but
// those left out.
func copyTree(t *testing.T, from, to string, rels []string, leave map[string]bool) {
	t.Helper()
	for _, rel := range rels {
		if leave[rel] {
			continue
		}
		body, err := os.ReadFile(filepath.Join(from, filepath.FromSlash(rel)))
		must(t, err)
		dst := filepath.Join(to, filepath.FromSlash(rel))
		must(t, os.MkdirAll(filepath.Dir(dst), 0o755))
		must(t, os.WriteFile(dst, body, 0o644))
	}
}

// ids is the file of each path below the root.
func (r *exportRig) ids(t *testing.T) map[string]c.FileID {
	t.Helper()
	ctx := tctx
	all, err := r.core.Lib.QueryIDs(ctx, c.Query{WholeLibrary: true, ShowHidden: true})
	must(t, err)
	out := map[string]c.FileID{}
	for _, id := range all {
		p, err := r.core.Lib.Path(ctx, id)
		must(t, err)
		rel, err := filepath.Rel(r.root, p)
		must(t, err)
		out[filepath.ToSlash(rel)] = id
	}
	return out
}

// fileWork is what a file carries of the owner's, named so it reads the
// same in two libraries.
type fileWork struct {
	Tags  map[string]c.TagState // kind/name
	Note  string
	Batch string // its batch's site and label
}

// libraryWork is a library's work by file path below its root, with its
// collections by name, in order, and its views.
type libraryWork struct {
	Files       map[string]fileWork
	Collections map[string][]string
	Views       []string
	Series      map[string][]string    // character -> its series' names, sorted
	Media       map[string]c.TagMedia  // tag -> which files it is for, when not any
	Links       map[string][]c.TagLink // tag -> its links, in order (board 111)
	ByFace      []string               // the people recognised by face (ADR 0065)
}

func (r *exportRig) snapshot(t *testing.T) libraryWork {
	t.Helper()
	ctx := tctx
	lib, ids := r.core.Lib, r.ids(t)
	tags, err := lib.Tags(ctx, "")
	must(t, err)
	names := map[c.TagID]c.Tag{}
	for _, tag := range tags {
		names[tag.ID] = tag
	}
	out := libraryWork{
		Files: map[string]fileWork{}, Collections: map[string][]string{}, Series: map[string][]string{},
		Media: map[string]c.TagMedia{}, Links: map[string][]c.TagLink{},
	}
	links, err := lib.TagLinks(ctx, nil)
	must(t, err)
	for _, tag := range tags {
		if l := links[tag.ID]; len(l) > 0 {
			out.Links[tag.Name] = l
		}
		if tag.Media != c.TagForAny {
			out.Media[tag.Name] = tag.Media
		}
		if tag.ByFace {
			out.ByFace = append(out.ByFace, tag.Name)
		}
		for _, s := range tag.Series {
			out.Series[tag.Name] = append(out.Series[tag.Name], names[s].Name)
		}
		slices.Sort(out.Series[tag.Name])
	}
	paths := map[c.FileID]string{}
	for rel, id := range ids {
		paths[id] = rel
		out.Files[rel] = r.fileWork(t, id, names)
	}
	cols, err := lib.Collections(ctx, c.NsfwAll)
	must(t, err)
	for _, col := range cols {
		files, err := lib.CollectionFiles(ctx, col.ID)
		must(t, err)
		for _, id := range files {
			out.Collections[col.Name+col.Builtin] = append(out.Collections[col.Name+col.Builtin], paths[id])
		}
	}
	views, err := lib.Views(ctx)
	must(t, err)
	for _, v := range views {
		rel := ""
		if v.Path != "" {
			rel, _ = filepath.Rel(r.root, v.Path)
		}
		out.Views = append(out.Views, fmt.Sprintf("%s|%+v|%s", v.Name, v.Query, filepath.ToSlash(rel)))
	}
	return out
}

func (r *exportRig) fileWork(t *testing.T, id c.FileID, names map[c.TagID]c.Tag) fileWork {
	t.Helper()
	ctx := tctx
	w := fileWork{Tags: map[string]c.TagState{}}
	got, err := r.core.Lib.Assignments(ctx, id)
	must(t, err)
	for _, a := range got {
		if a.State != c.TagSuggested {
			w.Tags[string(names[a.Tag].Type)+"/"+names[a.Tag].Name] = a.State
		}
	}
	exp, err := r.core.Lib.ExportFiles(ctx, []c.FileID{id})
	must(t, err)
	w.Note = exp[0].Note
	if exp[0].Batch != 0 {
		batches, err := r.core.Lib.Batches(ctx)
		must(t, err)
		for _, b := range batches {
			if b.ID == exp[0].Batch {
				w.Batch = b.Site + "|" + b.Label
			}
		}
	}
	return w
}

// importInto imports the export into the rig, its one root in the rig's
// folder, as the job does after the folder was read.
func (r *exportRig) importInto(t *testing.T, path string) {
	t.Helper()
	f, h, _, err := r.core.openExport(tctx, path)
	must(t, err)
	_ = f.Close()
	job := importJob{path: path, header: h, here: map[int]string{1: r.root}}
	must(t, r.core.runImport(tctx, job))
}

// The "done when" of phase 3b's export (ADR 0046): a library exported, its
// files copied to another folder tree with other root paths, then imported
// into a new data folder, has the same confirmed and rejected tags, notes,
// collections, views and batch labels on every file. The import is one
// step, which undoes whole; the file left behind is listed as not found.
func TestExportAndImportOnAnotherTreeDoneWhen(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "elsewhere", "Refs 2")
	rels := writeFiles(t, rootA, 60)
	a := newExportRigOn(t, rootA, onSQLite(t))
	a.work(t, rels)
	out := filepath.Join(base, "out", "reflib-export.jsonl")
	must(t, os.MkdirAll(filepath.Dir(out), 0o755))
	must(t, a.core.runExport(tctx, exportJob{path: out}))
	lost := rels[len(rels)-1]
	copyTree(t, rootA, rootB, rels, map[string]bool{lost: true})
	b := newExportRigOn(t, rootB, onSQLite(t))
	before := b.snapshot(t)
	b.importInto(t, out)

	want, got := a.snapshot(t), b.snapshot(t)
	delete(want.Files, lost)
	want.Collections["Armor"] = slices.DeleteFunc(want.Collections["Armor"], func(p string) bool { return p == lost })
	if !reflect.DeepEqual(got, want) {
		t.Errorf("imported:\n got %+v\nwant %+v", got, want)
	}
	exported, err := a.core.Lib.ExportIDs(tctx, 0)
	must(t, err)
	res := b.core.Now().Import
	if res == nil || res.Matched != len(exported)-1 || res.NotFound != 1 || res.Changed+res.Several != 0 {
		t.Fatalf("result %+v of %d exported", res, len(exported))
	}
	missed, err := b.core.unmatched(0)
	must(t, err)
	if len(missed) != 1 || missed[0].Path != lost || missed[0].Reason != api.UnmatchedNotFound || !reflect.DeepEqual(missed[0].Collections, []string{"Armor"}) {
		t.Errorf("not found %+v, want %s in Armor", missed, lost)
	}
	undoWhole(t, b, before, res.Matched)
}

// undoWhole undoes the import as one step: the library is as before it.
func undoWhole(t *testing.T, r *exportRig, before libraryWork, files int) {
	t.Helper()
	if st := undoLast(t, r.core.Lib); st.Action != "import" || st.Files != files {
		t.Fatalf("the step undone: %+v", st)
	}
	if got := r.snapshot(t); !reflect.DeepEqual(got, before) {
		t.Errorf("undone:\n got %+v\nwant %+v", got, before)
	}
}

// An import adds and never overrides: a tag confirmed here stays, a note
// here is kept and counted, a collection of the same name with other files
// comes in as "(imported)", and a second import of the same file changes
// nothing more.
func TestImportNeverOverridesTheLibrary(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	root := filepath.Join(base, "Refs")
	rels := writeFiles(t, root, 40)
	a := newExportRig(t, root)
	a.work(t, rels)
	out := filepath.Join(base, "e.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: out}))

	copyTree(t, root, filepath.Join(base, "copy"), rels, nil)
	b := newExportRig(t, filepath.Join(base, "copy"))
	ctx := tctx
	ids := b.ids(t)
	hand, err := b.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "hand"})
	must(t, err)
	must(t, b.core.Lib.SetState(ctx, 0, []c.FileID{ids[rels[10]]}, hand, c.TagConfirmed))
	must(t, b.core.Lib.SetNote(ctx, 0, ids[rels[0]], "mine"))
	coat, err := b.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "coat"})
	must(t, err)
	mine := []c.TagLink{{URL: "https://mine.example"}}
	must(t, b.core.Lib.SetTagLinks(ctx, 0, coat, mine))
	armor, err := b.core.Lib.CreateCollection(ctx, 0, "armor")
	must(t, err)
	_, err = b.core.Lib.AddToCollection(ctx, 0, armor.ID, []c.FileID{ids[rels[11]]})
	must(t, err)
	b.importInto(t, out)

	got := b.snapshot(t)
	if got.Files[rels[10]].Tags["general/hand"] != c.TagConfirmed || got.Files[rels[0]].Note != "mine" {
		t.Errorf("the library's own work changed: %+v, %+v", got.Files[rels[10]], got.Files[rels[0]])
	}
	if got.Files[rels[11]].Tags["general/hand"] != c.TagRejected {
		t.Errorf("a tag the file had not: %+v", got.Files[rels[11]])
	}
	if !slices.Equal(got.Links["coat"], mine) {
		t.Errorf("a tag with links of its own took the export's: %v", got.Links["coat"])
	}
	if len(got.Collections["armor"]) != 1 || len(got.Collections["Armor (imported)"]) != 4 {
		t.Errorf("collections %v", got.Collections)
	}
	if res := b.core.Now().Import; res == nil || res.NotesKept != 1 {
		t.Errorf("result %+v, want one note kept", res)
	}
	b.importInto(t, out)
	if again := b.snapshot(t); !reflect.DeepEqual(again, got) {
		t.Errorf("a second import changed the library:\n got %+v\nwant %+v", again, got)
	}
}

// An export of a newer version, or a file that is none, is refused with
// what the dialog says.
func TestImportRefusesANewerOrForeignFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "Refs"), 0o755))
	r := newExportRig(t, filepath.Join(dir, "Refs"))
	newer := filepath.Join(dir, "newer.jsonl")
	must(t, os.WriteFile(newer, []byte(`{"format":"reflib-export","version":3,"roots":[]}`+"\n"), 0o644))
	err := r.core.startImport(newer, nil)
	if apptest.Reason(err) != api.ReasonExportNewer || apptest.Value(err, "version") != "3" || apptest.Value(err, "supported") != "2" {
		t.Errorf("newer: %v", err)
	}
	other := filepath.Join(dir, "notes.txt")
	must(t, os.WriteFile(other, []byte("hello\n"), 0o644))
	if err := r.core.startImport(other, nil); apptest.Reason(err) != api.ReasonNotExport {
		t.Errorf("not an export: %v", err)
	}
	if r.core.Now().ID != 0 {
		t.Errorf("a refused import ran")
	}
}

// An export of version 1 gave a character one series, as a number under
// "series" or under "parent": each is read as a list of one (ADR 0049 §11).
func TestAnOldExportsSingleSeriesIsRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root := filepath.Join(dir, "Refs")
	must(t, os.MkdirAll(root, 0o755))
	r := newExportRig(t, root)
	old := filepath.Join(dir, "old.jsonl")
	must(t, os.WriteFile(old, []byte(strings.Join([]string{
		`{"format":"reflib-export","version":1,"roots":[{"id":1,"path":"D:\\Refs","library":true,"files":0}],"counts":{"tags":4}}`,
		`{"type":"tag","id":1,"kind":"series","name":"Saga","aliases":[]}`,
		`{"type":"tag","id":2,"kind":"character","name":"Knight","aliases":[],"series":1}`,
		`{"type":"tag","id":3,"kind":"series","name":"Tales","aliases":[]}`,
		`{"type":"tag","id":4,"kind":"character","name":"Squire","aliases":[],"parent":3}`,
	}, "\n")+"\n"), 0o644))
	r.importInto(t, old)
	want := map[string][]string{"Knight": {"Saga"}, "Squire": {"Tales"}}
	if got := r.snapshot(t).Series; !reflect.DeepEqual(got, want) {
		t.Errorf("series %v, want %v", got, want)
	}
}

// One collection exported alone holds its files and the tags they carry.
func TestOneCollectionAlone(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	root := filepath.Join(base, "Refs")
	rels := writeFiles(t, root, 40)
	r := newExportRig(t, root)
	r.work(t, rels)
	out := filepath.Join(base, "armor.jsonl")
	cols, err := r.core.Lib.Collections(tctx, c.NsfwAll)
	must(t, err)
	must(t, r.core.runExport(tctx, exportJob{in: cols[1].ID, path: out}))
	body, err := os.ReadFile(out)
	must(t, err)
	_, rd, err := exchange.NewReader(strings.NewReader(string(body)))
	must(t, err)
	var files, tags, views int
	for {
		line, err := rd.Next()
		if err != nil {
			break
		}
		switch {
		case line.File != nil:
			files++
		case line.Tag != nil:
			tags++
		case line.View != nil:
			views++
		}
	}
	if files != 4 || tags != 1 || views != 0 { // only coat is on its files
		t.Errorf("files %d, tags %d, views %d", files, tags, views)
	}
	if parts, _ := filepath.Glob(out + "*.part"); len(parts) != 0 {
		t.Errorf("the part is left: %v", parts)
	}
}

// A stopped export leaves no file behind.
func TestAStoppedExportLeavesNoFile(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	rels := writeFiles(t, filepath.Join(base, "Refs"), 40)
	r := newExportRig(t, filepath.Join(base, "Refs"))
	r.work(t, rels)
	ctx, cancel := context.WithCancel(tctx)
	cancel()
	out := filepath.Join(base, "stopped.jsonl")
	if err := r.core.runExport(ctx, exportJob{path: out}); err == nil {
		t.Fatal("a stopped export ended well")
	}
	left, _ := filepath.Glob(filepath.Join(base, "stopped*"))
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// The import waits for a walk only while it is queued or runs: a folder
// walked and watched since has ended its walk.
func TestAWatchedFolderIsListed(t *testing.T) {
	t.Parallel()
	for state, ended := range map[string]bool{
		api.ScanWaiting: false, api.ScanScanning: false, api.ScanReady: true,
		api.ScanWatching: true, api.ScanMissing: true, api.ScanFailed: true,
	} {
		if ScanEnded(state) != ended {
			t.Errorf("%s: ended %v", state, !ended)
		}
	}
}

// A folder's rule for the photo tagger and a file taken out of a look-alike
// group go out with the export and come back in the import, on the files
// and folder of the other tree, in the import's one step (ADR 0047 §10).
func TestRoleRulesAndLookalikeAnswersSurviveTheExport(t *testing.T) {
	t.Parallel()
	ctx := tctx
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 8)
	a := newExportRig(t, rootA)
	sub, err := a.core.Lib.DirByPath(ctx, filepath.Join(rootA, "sub1"))
	must(t, err)
	must(t, a.core.Lib.SetRoleRule(ctx, 0, sub.ID, c.RoleTaggerImagePhoto, c.RoleNever))
	idsA := a.ids(t)
	must(t, a.core.Lib.DismissLookalikes(ctx, 0, idsA[rels[0]], []c.FileID{idsA[rels[1]]}))
	plan, err := NewExportService(a.core).ExportPlan(0)
	must(t, err)
	if plan.Files != 2 {
		t.Errorf("the plan counts %d files, want the file taken out and its anchor", plan.Files)
	}
	out := filepath.Join(base, "out", "export.jsonl")
	must(t, os.MkdirAll(filepath.Dir(out), 0o755))
	must(t, a.core.runExport(ctx, exportJob{path: out}))

	copyTree(t, rootA, rootB, rels, nil)
	b := newExportRig(t, rootB)
	b.importInto(t, out)
	rules, err := b.core.Lib.RoleRules(ctx)
	must(t, err)
	if len(rules) != 1 || rules[0].Path != filepath.Join(rootB, "sub1") || rules[0].Role != c.RoleTaggerImagePhoto || rules[0].Mode != c.RoleNever {
		t.Errorf("rules imported: %+v", rules)
	}
	idsB := b.ids(t)
	pairs, err := b.core.Lib.LookalikeDismissed(ctx, nil)
	must(t, err)
	want := []c.LookalikePair{{File: idsB[rels[1]], Anchor: idsB[rels[0]]}}
	if !reflect.DeepEqual(pairs, want) {
		t.Errorf("look-alike answers imported: %+v, want %+v", pairs, want)
	}
	b.importInto(t, out) // a second import adds nothing
	if again, err := b.core.Lib.LookalikeDismissed(ctx, nil); err != nil || len(again) != 1 {
		t.Errorf("after a second import: %+v, %v", again, err)
	}
	undoLast(t, b.core.Lib) // the second import, which wrote nothing, kept no step: this is the first
	undoNext(t, b.core.Lib) // nothing more, as Undo says; the rules and answers went with the first
	if rules, _ := b.core.Lib.RoleRules(ctx); len(rules) != 0 {
		t.Errorf("rules after the undo: %+v", rules)
	}
	if pairs, _ := b.core.Lib.LookalikeDismissed(ctx, nil); len(pairs) != 0 {
		t.Errorf("answers after the undo: %+v", pairs)
	}
}

func TestConfirmedSequencesSurviveTheExport(t *testing.T) {
	t.Parallel()
	ctx := tctx
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 6)
	a := newExportRig(t, rootA)
	idsA := a.ids(t)
	steps := []c.SequenceStep{{File: idsA[rels[2]], Role: c.RoleSketch}, {File: idsA[rels[0]]}, {File: idsA[rels[4]], Role: c.RoleFinal}}
	_, err := a.core.Lib.MakeSequence(ctx, 0, c.Sequence{UID: "uid-knight", Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner, Steps: steps})
	must(t, err)
	out := filepath.Join(base, "out", "export.jsonl")
	must(t, os.MkdirAll(filepath.Dir(out), 0o755))
	must(t, a.core.runExport(ctx, exportJob{path: out}))

	copyTree(t, rootA, rootB, rels, nil)
	b := newExportRig(t, rootB)
	b.importInto(t, out)
	idsB := b.ids(t)
	got, ok, err := b.core.Lib.SequenceOf(ctx, idsB[rels[0]])
	must(t, err)
	want := []c.SequenceStep{{File: idsB[rels[2]], Role: c.RoleSketch}, {File: idsB[rels[0]]}, {File: idsB[rels[4]], Role: c.RoleFinal}}
	if !ok || got.Name != "knight" || got.UID != "uid-knight" || got.State != c.SequenceConfirmed || !reflect.DeepEqual(got.Steps, want) {
		t.Fatalf("imported %+v (%v); want the knight in its order with its roles", got, ok)
	}
	b.importInto(t, out) // a second import leaves the sequence the library holds
	if all, _ := b.core.Lib.ConfirmedSequences(ctx); len(all) != 1 {
		t.Errorf("after a second import: %+v", all)
	}
}

// refusingSequence is a library that makes no sequence of the name.
type refusingSequence struct {
	c.Library
	name string
}

func (l refusingSequence) MakeSequence(ctx context.Context, step c.StepID, s c.Sequence) (c.SequenceID, error) {
	if s.Name == l.name {
		return 0, c.ErrBadSequence
	}
	return l.Library.MakeSequence(ctx, step, s)
}

// A sequence the library refuses is counted in the import's result, and the
// ones after it are made.
func TestASequenceNotMadeIsCounted(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "Refs")
	rels := writeFiles(t, root, 6)
	a := newExportRig(t, root)
	ids := a.ids(t)
	for i, name := range []string{"knight", "mage"} {
		steps := []c.SequenceStep{{File: ids[rels[2*i]]}, {File: ids[rels[2*i+1]]}}
		_, err := a.core.Lib.MakeSequence(tctx, 0, c.Sequence{Name: name, State: c.SequenceConfirmed, FoundBy: c.FoundByOwner, Steps: steps})
		must(t, err)
	}
	out := filepath.Join(t.TempDir(), "export.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: out}))

	b := newExportRig(t, root)
	b.core.Lib = refusingSequence{b.core.Lib, "knight"}
	b.importInto(t, out)
	if got := b.core.Now().Import.SequencesLeft; got != 1 {
		t.Errorf("sequences left out: %d, want 1", got)
	}
	if all, _ := b.core.Lib.ConfirmedSequences(tctx); len(all) != 1 || all[0].Name != "mage" {
		t.Errorf("the sequences made: %+v", all)
	}
}

func TestTheOwnersAnswersSurviveTheExport(t *testing.T) {
	t.Parallel()
	ctx := tctx
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 8)
	a := newExportRig(t, rootA)
	putAnswers(t, a.core.Lib, a.ids(t), rels)
	out := filepath.Join(base, "out", "export.jsonl")
	must(t, os.MkdirAll(filepath.Dir(out), 0o755))
	must(t, a.core.runExport(ctx, exportJob{path: out}))

	copyTree(t, rootA, rootB, rels, map[string]bool{rels[7]: true})
	b := newExportRig(t, rootB)
	idsB := b.ids(t)
	mira, err := b.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagPerson, Name: "Mira"})
	must(t, err)
	must(t, b.core.Lib.SetTagFace(ctx, 0, c.TagFace{File: idsB[rels[0]], Tag: mira, Box: leftFace, Answer: c.FaceNo})) // this library's answer stays
	b.importInto(t, out)
	checkAnswers(t, b, rootB, rels, mira)
	b.importInto(t, out) // a second import adds nothing
	checkAnswers(t, b, rootB, rels, mira)
	undoLast(t, b.core.Lib)
	if nots, _ := b.core.Lib.SequenceNotPairs(ctx); len(nots) != 0 {
		t.Errorf("pairs after the undo: %v", nots)
	}
	if pics, _ := b.core.Lib.TagPictures(ctx); len(pics) != 0 {
		t.Errorf("pictures after the undo: %+v", pics)
	}
}

var (
	leftFace  = c.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}
	rightFace = c.FaceBox{X: 0.6, Y: 0.25, W: 0.2, H: 0.3}
	drawn     = [c.FacePoints]c.FacePoint{{X: 0.65, Y: 0.3}, {X: 0.75, Y: 0.3}, {X: 0.7, Y: 0.35}, {X: 0.66, Y: 0.45}, {X: 0.74, Y: 0.45}}
)

// putAnswers gives the library the owner's answers: a person's faces
// answered Yes and No and a face marked not a face and one drawn, which
// stay on this computer (ADR 0081), and those the export carries: a pair
// said not to be a sequence, and two tags' pictures, one cut from a file
// that will not be on the other machine.
func putAnswers(t *testing.T, lib c.Library, ids map[string]c.FileID, rels []string) {
	t.Helper()
	ctx := tctx
	mira, err := lib.PutTag(ctx, 0, c.Tag{Type: c.TagPerson, Name: "Mira"})
	must(t, err)
	coat, err := lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "coat"})
	must(t, err)
	must(t, lib.SetTagFace(ctx, 0, c.TagFace{File: ids[rels[0]], Tag: mira, Box: leftFace, Answer: c.FaceYes}))
	must(t, lib.SetTagFace(ctx, 0, c.TagFace{File: ids[rels[1]], Tag: mira, Box: rightFace, Answer: c.FaceNo}))
	must(t, lib.SetFaceMark(ctx, 0, c.FaceMark{File: ids[rels[2]], Kind: c.FaceNotFace, Box: leftFace}))
	must(t, lib.SetFaceMark(ctx, 0, c.FaceMark{File: ids[rels[2]], Kind: c.FaceDrawn, Box: rightFace, Points: &drawn}))
	must(t, lib.AddSequenceNots(ctx, 0, []c.DuplicatePair{{A: ids[rels[3]], B: ids[rels[4]]}}))
	must(t, lib.SetTagPicture(ctx, 0, c.TagPicture{Tag: coat, From: c.TagPictureLibrary, File: ids[rels[5]], Box: leftFace, Turn: 1, Cut: []byte("coat")}))
	must(t, lib.SetTagPicture(ctx, 0, c.TagPicture{Tag: mira, From: c.TagPictureLibrary, File: ids[rels[7]], Box: rightFace, Cut: []byte("mira")}))
}

// checkAnswers checks the imported answers: the library's own answer for
// the first face kept, and no answer about a face brought in.
func checkAnswers(t *testing.T, b *exportRig, root string, rels []string, mira c.TagID) {
	t.Helper()
	ctx := tctx
	ids := b.ids(t)
	if faces, _ := b.core.Lib.FileTagFaces(ctx, ids[rels[0]]); len(faces) != 1 || faces[0].Answer != c.FaceNo {
		t.Errorf("the first face: %+v; want this library's No kept", faces)
	}
	if faces, _ := b.core.Lib.FileTagFaces(ctx, ids[rels[1]]); len(faces) != 0 {
		t.Errorf("the second face: %+v; want no answer brought in", faces)
	}
	marks, err := b.core.Lib.FaceMarks(ctx, []c.FileID{ids[rels[2]]})
	must(t, err)
	if got := marks[ids[rels[2]]]; len(got) != 0 {
		t.Errorf("marks: %+v; want none brought in", got)
	}
	if nots, _ := b.core.Lib.SequenceNotPairs(ctx); !reflect.DeepEqual(nots, []c.DuplicatePair{c.PairOf(ids[rels[3]], ids[rels[4]])}) {
		t.Errorf("pairs not a sequence: %v", nots)
	}
	checkPictures(t, b, root, rels, mira)
}

// checkPictures checks the tags' pictures: the coat's cut from its file
// matched here, Mira's from where its file would be, as it is not here.
func checkPictures(t *testing.T, b *exportRig, root string, rels []string, mira c.TagID) {
	t.Helper()
	ctx := tctx
	coat, err := b.core.Lib.TagNamed(ctx, c.TagGeneral, "coat")
	must(t, err)
	p, err := b.core.Lib.TagPicture(ctx, coat)
	must(t, err)
	if p.From != c.TagPictureLibrary || p.File != b.ids(t)[rels[5]] || string(p.Cut) != "coat" || p.Turn != 1 || !p.Box.SameFace(leftFace) {
		t.Errorf("the coat's picture: %+v", p)
	}
	p, err = b.core.Lib.TagPicture(ctx, mira)
	must(t, err)
	if p.From != c.TagPictureDisk || p.Path != filepath.Join(root, filepath.FromSlash(rels[7])) || string(p.Cut) != "mira" {
		t.Errorf("Mira's picture: %+v", p)
	}
}

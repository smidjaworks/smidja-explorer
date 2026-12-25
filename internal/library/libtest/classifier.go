package libtest

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The census's gate, the classifier's tables, the photo tagger's routing,
// the look-alike answers and the seeded medium tags (ADR 0047 §3, §7, §8,
// §10).
var classifierTests = map[string]func(*testing.T, Store){
	"TheCensusGatesNewGeneralNames":      testTheCensusGatesNewGeneralNames,
	"ExamplesAndDescriptionsMarkTagsDue": testExamplesAndDescriptionsMarkTagsDue,
	"ClassifierRulesAreKeptPerModel":     testClassifierRulesAreKeptPerModel,
	"FilesMatchingInItsOrder":            testFilesMatchingInItsOrder,
	"ConditionScoresAreReplaced":         testConditionScoresAreReplaced,
	"APhotoRuleIsOneStepOfUndo":          testAPhotoRuleIsOneStepOfUndo,
	"LookalikeAnswersAreKeptAndUndone":   testLookalikeAnswersAreKeptAndUndone,
	"LookalikeAnswersAreExported":        testLookalikeAnswersAreExported,
	"AnchorsOfLookalikeAnswersExported":  testTheAnchorsOfLookalikeAnswersAreExported,
	"TheMediumTagsAreSeeded":             testTheMediumTagsAreSeeded,
}

// newName is a merge's new-name item of a kind, with its producers.
func newName(key string, kind c.TagType, producers ...string) c.ReviewItem {
	return c.ReviewItem{
		Kind: c.ReviewUnresolved, Type: kind, Key: key, Score: 0.6,
		Candidates: []c.TagAssignment{{Confidence: 0.6, Producers: producers}},
		Proposed:   &c.Tag{Type: kind, Name: key},
	}
}

func itemKeys(t *testing.T, l Store, file c.FileID) []string {
	t.Helper()
	items, err := l.ReviewOf(ctx, file)
	testkit.Must(t, err)
	out := []string{}
	for _, item := range items {
		out = append(out, item.Key)
	}
	return out
}

// A tagger's unknown general name is written as a review item only once
// the census counts it on 20 files; characters, and names another
// producer gives, are written at once (ADR 0047 §3).
func testTheCensusGatesNewGeneralNames(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	result := c.MergeResult{Review: []c.ReviewItem{
		newName("frilled skirt", c.TagGeneral, c.ProducerTagger),
		newName("rare name", c.TagGeneral, c.ProducerTagger),
		newName("raiden shogun", c.TagCharacter, c.ProducerTagger),
		newName("coat", c.TagGeneral, c.ProducerSidecar, c.ProducerTagger),
	}}
	save := func() {
		t.Helper()
		tickets, err := l.MergeDue(ctx, 10)
		testkit.Must(t, err)
		mark := int64(0)
		if len(tickets) > 0 {
			mark = tickets[0].Mark
		}
		_, err = l.SaveMerges(ctx, []c.MergeOutput{{File: files[0], Mark: mark, Result: result}})
		testkit.Must(t, err)
	}
	save()
	if got, want := itemKeys(t, l, files[0]), []string{"raiden shogun", "coat"}; !sameKeys(got, want) {
		t.Errorf("before the census: %v, want %v", got, want)
	}
	testkit.Must(t, l.ReplaceCensus(ctx, map[string]int{"frilled skirt": c.CensusMin, "rare name": c.CensusMin - 1}, files[:1]))
	if due, err := l.IsMergeDue(ctx, files[0]); err != nil || !due {
		t.Errorf("the file of a name that reached the gate is not marked with the counts: %v, %v", due, err)
	}
	counts, err := l.CensusCounts(ctx, []string{"frilled skirt", "rare name", "unknown"})
	testkit.Must(t, err)
	if !reflect.DeepEqual(counts, map[string]int{"frilled skirt": c.CensusMin, "rare name": c.CensusMin - 1}) {
		t.Errorf("counts %v", counts)
	}
	save()
	if got, want := itemKeys(t, l, files[0]), []string{"frilled skirt", "raiden shogun", "coat"}; !sameKeys(got, want) {
		t.Errorf("after the census: %v, want %v", got, want)
	}
	testkit.Must(t, saveMerge(l, files[0], result))
	testkit.Must(t, l.ReplaceCensus(ctx, map[string]int{}, nil))
	testkit.Must(t, saveMerge(l, files[0], result))
	if got, want := itemKeys(t, l, files[0]), []string{"raiden shogun", "coat"}; !sameKeys(got, want) {
		t.Errorf("a census replaced whole: %v, want %v", got, want)
	}
}

// sameKeys compares two lists of keys whatever their order.
func sameKeys(got, want []string) bool {
	seen := map[string]int{}
	for _, k := range got {
		seen[k]++
	}
	for _, k := range want {
		seen[k]--
	}
	for _, n := range seen {
		if n != 0 {
			return false
		}
	}
	return len(got) == len(want)
}

// dueTags lists the tags due for the classifier, in order, and their
// tickets.
func dueTags(t *testing.T, l Store) ([]c.TagID, []c.ClassifierTicket) {
	t.Helper()
	tickets, err := l.ClassifierDue(ctx, 100)
	testkit.Must(t, err)
	out := []c.TagID{}
	for _, tk := range tickets {
		out = append(out, tk.Tag)
	}
	return out, tickets
}

// fitAll clears every tag due, as a fit does.
func fitAll(t *testing.T, l Store) {
	t.Helper()
	_, tickets := dueTags(t, l)
	for _, tk := range tickets {
		testkit.Must(t, l.ClearClassifierDue(ctx, tk))
	}
}

func testExamplesAndDescriptionsMarkTagsDue(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	tags := makeTags(t, l, "hatsune miku", "coat")
	fitAll(t, l)
	got, _ := dueTags(t, l)
	testkit.Same(t, "after a fit", got, nil)

	testkit.Must(t, l.SetState(ctx, 0, files[:1], tags[0], c.TagConfirmed))
	testkit.Must(t, l.SetTagDescription(ctx, 0, tags[1], "a long coat"))
	got, tickets := dueTags(t, l)
	testkit.Same(t, "a confirm and a description", got, tags)

	testkit.Must(t, l.SetState(ctx, 0, files[1:], tags[0], c.TagRejected)) // during the fit
	for _, tk := range tickets {
		testkit.Must(t, l.ClearClassifierDue(ctx, tk))
	}
	got, _ = dueTags(t, l)
	testkit.Same(t, "a mark made during the fit keeps the tag due", got, tags[:1])
	fitAll(t, l)

	suggested := c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[1], State: c.TagSuggested, Confidence: 0.7}}}
	testkit.Must(t, saveMerge(l, files[0], suggested))
	got, _ = dueTags(t, l)
	testkit.Same(t, "a suggestion is no example", got, nil)

	testkit.Must(t, l.MarkClassifierDue(ctx, []c.TagID{tags[1], 9999}))
	got, _ = dueTags(t, l)
	testkit.Same(t, "marked by hand", got, tags[1:])
}

func testClassifierRulesAreKeptPerModel(t *testing.T, l Store) {
	tags := makeTags(t, l, "hatsune miku", "coat")
	at := t0.Add(time.Minute)
	rule := c.ClassifierRule{
		Tag: tags[0], Model: siglip, Kind: c.RuleCentroid, Weights: []float32{0.25, -1.5, 3},
		Bias: 0.1, CalibA: 2, CalibB: -1, Positives: 5, Version: 1, FittedAt: at,
	}
	testkit.Must(t, l.PutClassifierRule(ctx, rule))
	testkit.Must(t, l.PutClassifierRule(ctx, c.ClassifierRule{Tag: tags[1], Model: siglip, Kind: c.RulePhrase, Weights: []float32{1}, CalibA: 1, Version: 1, FittedAt: at}))
	testkit.Must(t, l.PutClassifierRule(ctx, c.ClassifierRule{Tag: tags[0], Model: "siglip-base", Kind: c.RulePhrase, Weights: []float32{1}, Version: 1, FittedAt: at}))
	rule.Kind, rule.Positives, rule.Negatives = c.RuleLinear, 9, 5
	testkit.Must(t, l.PutClassifierRule(ctx, rule)) // a refit replaces it

	got, err := l.ClassifierRules(ctx, siglip)
	testkit.Must(t, err)
	if len(got) != 2 || got[0].Tag != tags[0] || got[1].Tag != tags[1] {
		t.Fatalf("rules %+v", got)
	}
	if got[0].FittedAt.Equal(at) {
		got[0].FittedAt = at
	}
	if !reflect.DeepEqual(got[0], rule) {
		t.Errorf("read back:\n got %+v\nwant %+v", got[0], rule)
	}
	testkit.Must(t, l.DeleteClassifierRule(ctx, tags[1], siglip))
	testkit.Must(t, l.DeleteTag(ctx, 0, tags[0]))
	if got, err := l.ClassifierRules(ctx, siglip); err != nil || len(got) != 0 {
		t.Errorf("after deleting a rule and a tag: %+v %v", got, err)
	}
	if err := l.PutClassifierRule(ctx, c.ClassifierRule{Tag: 9999, Model: siglip}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a rule of an unknown tag: %v", err)
	}
}

// photo is the photo tagger's condition (ADR 0047 §3).
var photo = c.RoleCondition{TagType: c.TagMedium, TagName: "photo", Min: 0.5, Model: siglip}

func photoTag(t *testing.T, l Store) c.TagID {
	t.Helper()
	media, err := l.Tags(ctx, c.TagMedium)
	testkit.Must(t, err)
	for _, m := range media {
		if m.Name == "photo" {
			return m.ID
		}
	}
	t.Fatal("no medium photo")
	return 0
}

// The rule of the nearest folder, then the owner's confirm or reject, then
// the condition score; no score waits.
func testFilesMatchingInItsOrder(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	ids := map[string]c.FileID{}
	for _, f := range []string{"/lib/a.png", "/lib/b.png", "/lib/c.png", "/lib/d.png", "/lib/e.png", "/lib/cos/x/f.png", "/lib/cos/g.png"} {
		dir, name := splitPath(f)
		ids[name] = scanOne(t, l, dir, name, 1, "")
	}
	tag := photoTag(t, l)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids["a.png"]}, tag, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids["b.png"]}, tag, c.TagRejected))
	testkit.Must(t, l.PutConditionScores(ctx, tag, siglip, map[c.FileID]float32{ids["c.png"]: 0.7, ids["d.png"]: 0.2, ids["f.png"]: 0.1}))
	testkit.Must(t, l.PutConditionScores(ctx, tag, "siglip-base", map[c.FileID]float32{ids["e.png"]: 0.9}))
	cos, err := l.DirByPath(ctx, p("/lib/cos"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetRoleRule(ctx, 0, cos.ID, c.RoleTaggerImagePhoto, c.RoleAlways))

	all := []c.FileID{ids["a.png"], ids["b.png"], ids["c.png"], ids["d.png"], ids["e.png"], ids["f.png"], ids["g.png"], 9999}
	got, err := l.FilesMatching(ctx, all, c.RoleTaggerImagePhoto, photo)
	testkit.Must(t, err)
	want := map[c.FileID]c.Matching{
		ids["a.png"]: c.MatchYes, ids["b.png"]: c.MatchNo, ids["c.png"]: c.MatchYes, ids["d.png"]: c.MatchNo,
		ids["e.png"]: c.MatchUndecided, ids["f.png"]: c.MatchYes, ids["g.png"]: c.MatchYes,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("matching:\n got %v\nwant %v", got, want)
	}

	x, err := l.DirByPath(ctx, p("/lib/cos/x"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetRoleRule(ctx, 0, x.ID, c.RoleTaggerImagePhoto, c.RoleNever))
	got, err = l.FilesMatching(ctx, all, c.RoleTaggerImagePhoto, photo)
	testkit.Must(t, err)
	if got[ids["f.png"]] != c.MatchNo || got[ids["g.png"]] != c.MatchYes {
		t.Errorf("the nearest folder's rule counts: %v", got)
	}
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids["f.png"]}, tag, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids["g.png"]}, tag, c.TagRejected))
	got, err = l.FilesMatching(ctx, all, c.RoleTaggerImagePhoto, photo)
	testkit.Must(t, err)
	if got[ids["f.png"]] != c.MatchYes || got[ids["g.png"]] != c.MatchNo {
		t.Errorf("the owner's answer on a file beats a folder's rule: %v", got)
	}
	other, err := l.FilesMatching(ctx, all[:1], c.RoleTaggerImage, c.RoleCondition{TagType: c.TagMedium, TagName: "no such medium", Min: 0.5})
	testkit.Must(t, err)
	if other[ids["a.png"]] != c.MatchNo {
		t.Errorf("a condition on a tag that does not exist: %v", other)
	}
	if err := l.SetRoleRule(ctx, 0, 9999, c.RoleTaggerImagePhoto, c.RoleNever); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a rule of an unknown folder: %v", err)
	}
}

// splitPath cuts a path in its folder and its name.
func splitPath(path string) (string, string) {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[:i], path[i+1:]
		}
	}
	return "", path
}

func testConditionScoresAreReplaced(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	tag := photoTag(t, l)
	testkit.Must(t, l.PutConditionScores(ctx, tag, siglip, map[c.FileID]float32{files[0]: 0.25, files[1]: 0.75, 9999: 1}))
	testkit.Must(t, l.PutConditionScores(ctx, tag, siglip, map[c.FileID]float32{files[0]: 0.5}))
	got, err := l.ConditionScores(ctx, tag, siglip, append(files, 9999))
	testkit.Must(t, err)
	if !reflect.DeepEqual(got, map[c.FileID]float32{files[0]: 0.5, files[1]: 0.75}) {
		t.Errorf("scores %v", got)
	}
	if err := l.PutConditionScores(ctx, 9999, siglip, map[c.FileID]float32{files[0]: 1}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("scores of an unknown tag: %v", err)
	}
	testkit.Must(t, l.DeleteTag(ctx, 0, tag))
	if got, err := l.ConditionScores(ctx, tag, siglip, files); err != nil || len(got) != 0 {
		t.Errorf("the scores of a deleted tag: %v %v", got, err)
	}
}

func roleRules(t *testing.T, l Store) []c.RoleRule {
	t.Helper()
	out, err := l.RoleRules(ctx)
	testkit.Must(t, err)
	return out
}

// A folder's photo rule is one step of undo, and so is its change.
func testAPhotoRuleIsOneStepOfUndo(t *testing.T, l Store) {
	lib := markLibrary(t, l, "/lib")
	cos, err := l.EnsureDir(ctx, p("/lib/cos"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetRoleRule(ctx, 0, lib, c.RoleTaggerImagePhoto, c.RoleNever))

	step := newStep(t, l, "role.rule")
	testkit.Must(t, l.SetRoleRule(ctx, step, cos.ID, c.RoleTaggerImagePhoto, c.RoleAlways))
	want := []c.RoleRule{
		{Dir: lib, Path: p("/lib"), Role: c.RoleTaggerImagePhoto, Mode: c.RoleNever},
		{Dir: cos.ID, Path: p("/lib/cos"), Role: c.RoleTaggerImagePhoto, Mode: c.RoleAlways},
	}
	if got := roleRules(t, l); !reflect.DeepEqual(got, want) {
		t.Fatalf("rules:\n got %+v\nwant %+v", got, want)
	}
	res, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if res.State != c.StepUndone {
		t.Fatalf("undone: %+v", res)
	}
	if got := roleRules(t, l); !reflect.DeepEqual(got, want[:1]) {
		t.Errorf("after the undo: %+v", got)
	}
	res, err = l.RedoStep(ctx, step)
	testkit.Must(t, err)
	if got := roleRules(t, l); res.State != c.StepDone || !reflect.DeepEqual(got, want) {
		t.Errorf("after the redo: %+v %+v", res, got)
	}

	change := newStep(t, l, "role.rule")
	testkit.Must(t, l.SetRoleRule(ctx, change, lib, c.RoleTaggerImagePhoto, ""))
	if got := roleRules(t, l); !reflect.DeepEqual(got, want[1:]) {
		t.Errorf("a rule taken off: %+v", got)
	}
	_, err = l.UndoStep(ctx, change)
	testkit.Must(t, err)
	if got := roleRules(t, l); !reflect.DeepEqual(got, want) {
		t.Errorf("a rule taken off, undone: %+v", got)
	}
}

func dismissed(t *testing.T, l Store, files ...c.FileID) []c.LookalikePair {
	t.Helper()
	out, err := l.LookalikeDismissed(ctx, files)
	testkit.Must(t, err)
	return out
}

func testLookalikeAnswersAreKeptAndUndone(t *testing.T, l Store) {
	files := libFiles(t, l, 4)
	medoid := files[0]
	step := newStep(t, l, "lookalike.notAlike")
	testkit.Must(t, l.DismissLookalikes(ctx, step, medoid, files))
	group := []c.LookalikePair{{File: files[1], Anchor: medoid}, {File: files[2], Anchor: medoid}, {File: files[3], Anchor: medoid}}
	if got := dismissed(t, l); !reflect.DeepEqual(got, group) {
		t.Fatalf("not alike: %+v", got)
	}
	if got := dismissed(t, l, files[2]); !reflect.DeepEqual(got, group[1:2]) {
		t.Errorf("one file's: %+v", got)
	}
	_, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if got := dismissed(t, l); len(got) != 0 {
		t.Errorf("undone: %+v", got)
	}
	_, err = l.RedoStep(ctx, step)
	testkit.Must(t, err)

	takeOut := newStep(t, l, "lookalike.takeOut")
	testkit.Must(t, l.DismissLookalikes(ctx, takeOut, files[3], []c.FileID{files[1]}))
	if got := dismissed(t, l, files[3]); len(got) != 2 {
		t.Errorf("as file and as anchor: %+v", got)
	}
	if err := l.DismissLookalikes(ctx, 0, medoid, []c.FileID{9999}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
	gone(t, l, files[1])
	_, err = l.RemoveMissing(ctx, files[1:2])
	testkit.Must(t, err)
	if got := dismissed(t, l); !reflect.DeepEqual(got, group[1:]) {
		t.Errorf("a removed file's answers go: %+v", got)
	}
}

// The export writes a file's look-alike answers, and the anchor each
// names; an import writes them back.
func testLookalikeAnswersAreExported(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	testkit.Must(t, l.DismissLookalikes(ctx, 0, files[0], files[1:2]))
	ids, err := l.ExportIDs(ctx, 0)
	testkit.Must(t, err)
	testkit.Same(t, "the file taken out and its anchor", ids, files[:2])
	out, err := l.ExportFiles(ctx, files)
	testkit.Must(t, err)
	if len(out) != 3 || !reflect.DeepEqual(out[1].NotAlike, []c.FileID{files[0]}) || len(out[0].NotAlike) != 0 {
		t.Errorf("exported %+v", out)
	}
	step := newStep(t, l, "import")
	_, err = l.ImportFiles(ctx, step, []c.ImportFile{{File: files[2], NotAlike: []c.FileID{files[0], 9999}}})
	testkit.Must(t, err)
	if got := dismissed(t, l, files[2]); !reflect.DeepEqual(got, []c.LookalikePair{{File: files[2], Anchor: files[0]}}) {
		t.Errorf("imported %+v", got)
	}
	_, err = l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if got := dismissed(t, l, files[2]); len(got) != 0 {
		t.Errorf("the import undone: %+v", got)
	}
}

// A new library has the medium tags of ADR 0013, AI-generated among them,
// each with its phrase, each due for the classifier.
func testTheMediumTagsAreSeeded(t *testing.T, l Store) {
	media, err := l.Tags(ctx, c.TagMedium)
	testkit.Must(t, err)
	want := map[string]string{
		"photo": "a photograph", "illustration": "a digital illustration or painting",
		"sketch": "a rough pencil or ink sketch", "3D render": "a 3D rendered image",
		"screenshot": "a screenshot of a computer screen, an app or a game", "pixel art": "pixel art",
		"AI-generated": "an AI-generated image",
	}
	got := map[string]string{}
	ids := []c.TagID{}
	for _, m := range media {
		got[m.Name] = m.Description
		ids = append(ids, m.ID)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("seeded %v", got)
	}
	slices.Sort(ids)
	due, _ := dueTags(t, l)
	testkit.Same(t, "due for the classifier", due, ids)
}

// The anchors of the look-alike answers are counted with the export: of
// the files of a collection too, though the anchor is not in it; not for
// the answer of a deleted file.
func testTheAnchorsOfLookalikeAnswersAreExported(t *testing.T, l Store) {
	files := libFiles(t, l, 5)
	testkit.Must(t, l.DismissLookalikes(ctx, 0, files[0], files[1:3]))
	testkit.Must(t, l.DismissLookalikes(ctx, 0, files[3], files[4:5]))
	col := newCollection(t, l, "Armor")
	_, err := l.AddToCollection(ctx, 0, col.ID, files[1:2])
	testkit.Must(t, err)
	in, err := l.ExportIDs(ctx, col.ID)
	testkit.Must(t, err)
	testkit.Same(t, "the collection's file and its anchor", in, files[:2])
	testkit.Must(t, l.MarkDeleted(ctx, files[4:5], t0))
	all, err := l.ExportIDs(ctx, 0)
	testkit.Must(t, err)
	testkit.Same(t, "an anchor named only by a deleted file is left out", all, files[:3])
}

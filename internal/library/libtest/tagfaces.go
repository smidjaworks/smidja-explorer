package libtest

import (
	"context"
	"errors"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A person recognised by face (ADR 0065 §6): the tag's switch and the
// owner's answers for a face (board 147).
var tagFaceTests = map[string]func(*testing.T, Store){
	"RecogniseByFaceIsForAPersonOnly":       testRecogniseByFaceIsForAPersonOnly,
	"FaceAnswersAreKeptByTheBox":            testFaceAnswersAreKeptByTheBox,
	"FaceAnswersFollowTheirTagAndFile":      testFaceAnswersFollowTheirTagAndFile,
	"TheSwitchAndFaceAnswersMarkTagsDue":    testTheSwitchAndFaceAnswersMarkTagsDue,
	"TheSwitchAndFaceAnswersAreStepsOfUndo": testTheSwitchAndFaceAnswersAreStepsOfUndo,
	"UndoOfTheSwitchOrAFaceAnswerMarksDue":  testUndoOfTheSwitchOrAFaceAnswerMarksDue,
	"TagsSaidByFaceAreThoseWithAYes":        testTagsSaidByFaceAreThoseWithAYes,
}

// Two faces of one picture, and the first one as another detector would
// box it.
var (
	faceLeft      = c.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}
	faceLeftAgain = c.FaceBox{X: 0.11, Y: 0.21, W: 0.2, H: 0.3}
	faceRight     = c.FaceBox{X: 0.6, Y: 0.25, W: 0.2, H: 0.3}
)

func person(t *testing.T, l Store, name string) c.TagID {
	t.Helper()
	id, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagPerson, Name: name})
	testkit.Must(t, err)
	return id
}

func tagFaces(t *testing.T, l Store, tag c.TagID) []c.TagFace {
	t.Helper()
	got, err := l.TagFaces(ctx, tag)
	testkit.Must(t, err)
	return got
}

func fileFaces(t *testing.T, l Store, file c.FileID) []c.TagFace {
	t.Helper()
	got, err := l.FileTagFaces(ctx, file)
	testkit.Must(t, err)
	return got
}

func sameFaces(t *testing.T, what string, got []c.TagFace, want ...c.TagFace) {
	t.Helper()
	testkit.Same(t, what, got, want)
}

func byFace(t *testing.T, l Store) []c.TagID {
	t.Helper()
	got, err := l.TagsByFace(ctx)
	testkit.Must(t, err)
	return got
}

func testRecogniseByFaceIsForAPersonOnly(t *testing.T, l Store) {
	mira, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagPerson, Name: "Mira Hoshi", ByFace: true})
	testkit.Must(t, err)
	kai := person(t, l, "Kai")
	coat := makeTags(t, l, "coat")[0]
	if tagByID(t, l)[mira].ByFace || len(byFace(t, l)) != 0 {
		t.Error("a new tag is recognised by face; the switch is off at first")
	}
	if err := l.SetTagByFace(ctx, 0, coat, true); !errors.Is(err, c.ErrTagNotPerson) {
		t.Errorf("the switch on a general tag: %v; want ErrTagNotPerson", err)
	}
	testkit.Must(t, l.SetTagByFace(ctx, 0, coat, false))
	if err := l.SetTagByFace(ctx, 0, 999, true); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("the switch on an unknown tag: %v; want ErrNoRow", err)
	}
	testkit.Must(t, l.SetTagByFace(ctx, 0, mira, true))
	testkit.Must(t, l.SetTagByFace(ctx, 0, mira, true))
	testkit.Must(t, l.SetTagByFace(ctx, 0, kai, true))
	testkit.Same(t, "the tags by face", byFace(t, l), []c.TagID{mira, kai})
	_, err = l.PutTag(ctx, 0, c.Tag{ID: mira, Type: c.TagPerson, Name: "Mira"})
	testkit.Must(t, err)
	if got := tagByID(t, l)[mira]; !got.ByFace || got.Name != "Mira" {
		t.Errorf("renamed tag %+v: the switch must stay", got)
	}
	_, err = l.PutTag(ctx, 0, c.Tag{ID: kai, Type: c.TagArtist, Name: "Kai", ByFace: true})
	testkit.Must(t, err)
	if tagByID(t, l)[kai].ByFace {
		t.Error("a tag that is no longer a person kept the switch")
	}
	testkit.Must(t, l.SetTagByFace(ctx, 0, mira, false))
	testkit.Same(t, "after both are off", byFace(t, l), nil)
}

func testFaceAnswersAreKeptByTheBox(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	mira, kai := person(t, l, "Mira Hoshi"), person(t, l, "Kai")
	yes := func(f c.FileID, tag c.TagID, box c.FaceBox) c.TagFace {
		return c.TagFace{File: f, Tag: tag, Box: box, Answer: c.FaceYes}
	}
	no := func(f c.FileID, tag c.TagID, box c.FaceBox) c.TagFace {
		return c.TagFace{File: f, Tag: tag, Box: box, Answer: c.FaceNo}
	}
	testkit.Must(t, l.SetTagFace(ctx, 0, yes(b, mira, faceRight)))
	testkit.Must(t, l.SetTagFace(ctx, 0, yes(a, mira, faceRight)))
	testkit.Must(t, l.SetTagFace(ctx, 0, yes(a, mira, faceLeft)))
	testkit.Must(t, l.SetTagFace(ctx, 0, no(a, kai, faceLeft)))
	sameFaces(t, "a tag's answers, by file and box", tagFaces(t, l, mira),
		yes(a, mira, faceLeft), yes(a, mira, faceRight), yes(b, mira, faceRight))
	sameFaces(t, "a file's answers, by tag and box", fileFaces(t, l, a),
		yes(a, mira, faceLeft), yes(a, mira, faceRight), no(a, kai, faceLeft))

	testkit.Must(t, l.SetTagFace(ctx, 0, no(a, mira, faceLeftAgain)))
	sameFaces(t, "a second answer for the same face replaces the first", tagFaces(t, l, mira),
		no(a, mira, faceLeftAgain), yes(a, mira, faceRight), yes(b, mira, faceRight))
	sameFaces(t, "another tag's answer for the face stays", tagFaces(t, l, kai), no(a, kai, faceLeft))

	fine := c.FaceBox{X: 0.12345678, Y: 0.5, W: 0.25, H: 0.3000004}
	testkit.Must(t, l.SetTagFace(ctx, 0, yes(b, kai, fine)))
	sameFaces(t, "a box is stored to a millionth", tagFaces(t, l, kai),
		no(a, kai, faceLeft), yes(b, kai, c.FaceBox{X: 0.123457, Y: 0.5, W: 0.25, H: 0.3}))

	testkit.Must(t, l.ClearTagFace(ctx, 0, a, mira, faceLeft))
	testkit.Must(t, l.ClearTagFace(ctx, 0, a, mira, faceLeft)) // none is no error
	testkit.Must(t, l.ClearTagFace(ctx, 0, 999, 999, faceLeft))
	sameFaces(t, "after one is cleared", tagFaces(t, l, mira), yes(a, mira, faceRight), yes(b, mira, faceRight))
	sameFaces(t, "an unknown tag's answers", tagFaces(t, l, 999))
	sameFaces(t, "an unknown file's answers", fileFaces(t, l, 999))
}

func testFaceAnswersRefuseWhatIsNotAFace(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	mira := person(t, l, "Mira Hoshi")
	for _, box := range []c.FaceBox{{}, {X: -0.1, Y: 0, W: 0.2, H: 0.2}, {X: 0.9, Y: 0, W: 0.2, H: 0.2}, {X: 0, Y: 0.5, W: 0.2, H: 0.6}, {X: 0.1, Y: 0.1, W: 0, H: 0.2}} {
		if err := l.SetTagFace(ctx, 0, c.TagFace{File: a, Tag: mira, Box: box, Answer: c.FaceYes}); !errors.Is(err, c.ErrBadTagFace) {
			t.Errorf("the box %+v: %v; want ErrBadTagFace", box, err)
		}
	}
	if err := l.SetTagFace(ctx, 0, c.TagFace{File: a, Tag: mira, Box: faceLeft, Answer: "maybe"}); !errors.Is(err, c.ErrBadTagFace) {
		t.Errorf("an unknown answer: %v; want ErrBadTagFace", err)
	}
	for _, f := range []c.TagFace{{File: 999, Tag: mira}, {File: a, Tag: 999}} {
		f.Box, f.Answer = faceLeft, c.FaceNo
		if err := l.SetTagFace(ctx, 0, f); !errors.Is(err, c.ErrNoRow) {
			t.Errorf("an answer for %+v: %v; want ErrNoRow", f, err)
		}
	}
	sameFaces(t, "a refused answer wrote", tagFaces(t, l, mira))
}

func testFaceAnswersFollowTheirTagAndFile(t *testing.T, l Store) {
	testFaceAnswersRefuseWhatIsNotAFace(t, l)
	files := query(t, l, c.Query{Order: oldestFirst})
	a, b, cc := files[0], files[1], files[2]
	mira := tagByName(t, l, "Mira Hoshi")
	from, gone := person(t, l, "Mira H."), person(t, l, "Gone")
	testkit.Must(t, l.SetTagByFace(ctx, 0, from, true))
	set := func(f c.FileID, tag c.TagID, box c.FaceBox, answer c.FaceAnswer) c.TagFace {
		face := c.TagFace{File: f, Tag: tag, Box: box, Answer: answer}
		testkit.Must(t, l.SetTagFace(ctx, 0, face))
		return face
	}
	kept := set(a, mira, faceLeft, c.FaceNo)
	set(a, from, faceLeftAgain, c.FaceYes) // the same face: the kept tag's answer stays
	moved := set(a, from, faceRight, c.FaceYes)
	other := set(b, from, faceLeft, c.FaceYes)
	set(cc, gone, faceLeft, c.FaceYes)
	testkit.Must(t, l.MergeTags(ctx, 0, from, mira))
	testkit.Must(t, l.DeleteTag(ctx, 0, gone))
	moved.Tag, other.Tag = mira, mira
	sameFaces(t, "after the merge", tagFaces(t, l, mira), kept, moved, other)
	sameFaces(t, "a deleted tag's answers", fileFaces(t, l, cc))
	if !tagByID(t, l)[mira].ByFace {
		t.Error("the merged tag's switch did not come along")
	}

	testkit.Must(t, l.MergeDuplicate(ctx, 0, a, b)) // a's answers go to b, but for the face b has
	moved.File = b
	sameFaces(t, "after a's copy is removed", tagFaces(t, l, mira), other, moved)
}

// tagByName is the ID of the tag with the name.
func tagByName(t *testing.T, l Store, name string) c.TagID {
	t.Helper()
	for id, tag := range tagByID(t, l) {
		if tag.Name == name {
			return id
		}
	}
	t.Fatalf("no tag %q", name)
	return 0
}

func testTheSwitchAndFaceAnswersMarkTagsDue(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	mira, kai := person(t, l, "Mira Hoshi"), person(t, l, "Kai")
	due := func(what string, change func() error, want ...c.TagID) {
		t.Helper()
		fitAll(t, l)
		testkit.Must(t, change())
		got, _ := dueTags(t, l)
		testkit.Same(t, what, got, want)
	}
	face := c.TagFace{File: files[0], Tag: mira, Box: faceLeft, Answer: c.FaceYes}
	due("the switch on", func() error { return l.SetTagByFace(ctx, 0, mira, true) }, mira)
	due("the switch as it is", func() error { return l.SetTagByFace(ctx, 0, mira, true) })
	due("an answer", func() error { return l.SetTagFace(ctx, 0, face) }, mira)
	due("the answer as it is", func() error { return l.SetTagFace(ctx, 0, face) })
	face.Answer = c.FaceNo
	due("the other answer", func() error { return l.SetTagFace(ctx, 0, face) }, mira)
	due("an answer of another tag", func() error {
		return l.SetTagFace(ctx, 0, c.TagFace{File: files[1], Tag: kai, Box: faceRight, Answer: c.FaceNo})
	}, kai)
	due("an answer cleared", func() error { return l.ClearTagFace(ctx, 0, files[0], mira, faceLeftAgain) }, mira)
	due("none to clear", func() error { return l.ClearTagFace(ctx, 0, files[0], mira, faceLeft) })
	due("the switch off", func() error { return l.SetTagByFace(ctx, 0, mira, false) }, mira)
	due("answers moved by a merge", func() error { return l.MergeTags(ctx, 0, kai, mira) }, mira)
}

func testTheSwitchAndFaceAnswersAreStepsOfUndo(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b := f.files[0], f.files[1]
	mira, kai := person(t, l, "Mira Hoshi"), person(t, l, "Kai")
	set := func(file c.FileID, tag c.TagID, box c.FaceBox, answer c.FaceAnswer) func(c.StepID) error {
		return func(s c.StepID) error {
			return l.SetTagFace(ctx, s, c.TagFace{File: file, Tag: tag, Box: box, Answer: answer})
		}
	}
	steps := []struct {
		action string
		change func(step c.StepID) error
	}{
		{"tag.by_face", func(s c.StepID) error { return l.SetTagByFace(ctx, s, mira, true) }},
		{"face.yes", set(a, mira, faceLeft, c.FaceYes)},
		{"face.no", set(a, mira, faceLeftAgain, c.FaceNo)},
		{"face.yes", set(a, mira, faceRight, c.FaceYes)},
		{"face.yes", set(a, kai, faceLeft, c.FaceYes)},
		{"face.no", set(b, kai, faceLeft, c.FaceNo)},
		{"face.clear", func(s c.StepID) error { return l.ClearTagFace(ctx, s, a, mira, faceRight) }},
		{"tag.merge", func(s c.StepID) error { return l.MergeTags(ctx, s, mira, kai) }},
		{"tag.by_face", func(s c.StepID) error { return l.SetTagByFace(ctx, s, kai, false) }},
		{"dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, b, a) }},
		{"tag.delete", func(s c.StepID) error { return l.DeleteTag(ctx, s, kai) }},
	}
	for _, st := range steps {
		roundTrip(t, l, f.files, st.action, st.change)
	}
}

// An undo or a redo of the switch, or of an answer for a face, leaves the
// tag due as the change itself did, and names the table it wrote.
func testUndoOfTheSwitchOrAFaceAnswerMarksDue(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	mira := person(t, l, "Mira Hoshi")
	testkit.Must(t, l.SetTagByFace(ctx, 0, mira, true))
	face := c.TagFace{File: files[0], Tag: mira, Box: faceLeft, Answer: c.FaceYes}
	changes := []struct {
		what, table string
		change      func(step c.StepID) error
	}{
		{"an answer", "tag_faces", func(s c.StepID) error { return l.SetTagFace(ctx, s, face) }},
		{"an answer cleared", "tag_faces", func(s c.StepID) error { return l.ClearTagFace(ctx, s, files[0], mira, faceLeft) }},
		{"the switch", "tags", func(s c.StepID) error { return l.SetTagByFace(ctx, s, mira, false) }},
	}
	for _, ch := range changes {
		step := newStep(t, l, "face")
		testkit.Must(t, ch.change(step))
		for _, turn := range []struct {
			what string
			do   func(context.Context, c.StepID) (c.UndoResult, error)
		}{{"undone", l.UndoStep}, {"done again", l.RedoStep}} {
			fitAll(t, l)
			res, err := turn.do(ctx, step)
			testkit.Must(t, err)
			if !slices.Contains(res.Tables, ch.table) {
				t.Errorf("%s %s wrote %v; want %s among them", ch.what, turn.what, res.Tables, ch.table)
			}
			got, _ := dueTags(t, l)
			testkit.Same(t, ch.what+" "+turn.what, got, []c.TagID{mira})
		}
	}
}

func testTagsSaidByFaceAreThoseWithAYes(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	mira, kai, sora := person(t, l, "Mira Hoshi"), person(t, l, "Kai"), person(t, l, "Sora")
	testkit.Must(t, l.SetTagFace(ctx, 0, c.TagFace{File: a, Tag: sora, Box: faceLeft, Answer: c.FaceYes}))
	testkit.Must(t, l.SetTagFace(ctx, 0, c.TagFace{File: b, Tag: sora, Box: faceRight, Answer: c.FaceYes}))
	testkit.Must(t, l.SetTagFace(ctx, 0, c.TagFace{File: a, Tag: kai, Box: faceRight, Answer: c.FaceNo}))
	testkit.Must(t, l.SetTagFace(ctx, 0, c.TagFace{File: b, Tag: mira, Box: faceLeft, Answer: c.FaceYes}))
	got, err := l.TagsSaidByFace(ctx)
	testkit.Must(t, err)
	testkit.Same(t, "the tags with a yes, whatever the switch", got, []c.TagID{mira, sora})
	testkit.Must(t, l.ClearTagFace(ctx, 0, b, mira, faceLeft))
	got, err = l.TagsSaidByFace(ctx)
	testkit.Must(t, err)
	testkit.Same(t, "after the yes is taken back", got, []c.TagID{sora})
}

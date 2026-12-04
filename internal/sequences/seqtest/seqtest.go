// Package seqtest is the set of tests every contracts.SequenceFinder must
// pass (ADR 0061 §2). Each finder runs it over a folder made to hold
// sequences of every kind the rules know and pictures that are none, so a
// finder that finds otherwise still meets the same promises.
package seqtest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// Run runs every test, each with a finder of its own from open.
func Run(t *testing.T, open func(t *testing.T) c.SequenceFinder) {
	t.Helper()
	suite.Run(t, open, suite.Tests[c.SequenceFinder]{
		"ItIsNamedAndVersioned":          testItIsNamedAndVersioned,
		"TooFewPicturesAreNoSequence":    testTooFewPicturesAreNoSequence,
		"EachSequenceIsWellMade":         testEachSequenceIsWellMade,
		"APictureIsInOneSequenceAtMost":  testAPictureIsInOneSequenceAtMost,
		"TheOrderGivenChangesNothing":    testTheOrderGivenChangesNothing,
		"TheOwnersAnswersAreKept":        testTheOwnersAnswersAreKept,
		"NothingIsFoundWhenAllAreApart":  testNothingIsFoundWhenAllAreApart,
		"ACancelStopsIt":                 testACancelStopsIt,
		"ThePicturesGivenAreNotChanged":  testThePicturesGivenAreNotChanged,
		"SequencesAreListedByTheirFirst": testSequencesAreListedByTheirFirst,
		"AFolderOfVariantsIsNotOneChain": testAFolderOfVariantsIsNotOneChain,
		"OneBatchAloneIsNotSure":         testOneBatchAloneIsNotSure,
		"ACopyIsNeverAStep":              testACopyIsNeverAStep,
	})
}

var t0 = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

// pic is a picture of one canvas saved minutes after t0, with a vector
// when vec is given.
func pic(id c.FileID, name string, minutes int, vec ...float32) c.SequencePicture {
	return c.SequencePicture{
		SequenceInput: c.SequenceInput{
			ID: id, Name: name, CreatedAt: t0.Add(time.Duration(minutes) * time.Minute), MD5: fmt.Sprintf("md5-%d", id),
			Width: 1200, Height: 1600,
		},
		Vec: vec,
	}
}

// folder is a folder with a post's pages alike as steps, a stem's steps
// saved together, look-alikes saved together, a camera's names saved
// hours apart and pictures alike to none.
func folder() []c.SequencePicture {
	return []c.SequencePicture{
		pic(1, "123456789_p2.png", 0, 0.62, 0.78), pic(2, "123456789_p0.png", 500, 1, 0), pic(3, "123456789_p1.png", 900, 0.9, 0.436),
		pic(4, "knight_rough.png", 0), pic(5, "knight_final.png", 3), pic(6, "knight_02.png", 5), pic(7, "knight_01.png", 4),
		pic(8, "a.png", 60, 1, 0.1), pic(9, "b.png", 62, 1, 0.3), pic(10, "c.png", 400, 1, 0.2),
		pic(11, "photo_01.jpg", 0), pic(12, "photo_02.jpg", 600),
		pic(13, "lone.png", 1000, 0.1, 1), pic(14, "other.webp", 2000),
	}
}

// never keeps no pictures apart.
func never(c.FileID, c.FileID) bool { return false }

// find runs the finder with no cancel and fails the test on an error.
func find(t *testing.T, f c.SequenceFinder, pics []c.SequencePicture, not func(a, b c.FileID) bool) []c.FoundSequence {
	t.Helper()
	got, err := f.Find(context.Background(), pics, not)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	return got
}

func testItIsNamedAndVersioned(t *testing.T, f c.SequenceFinder) {
	name, version := f.Name(), f.Version()
	if name == "" || strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789") != "" {
		t.Errorf("name %q: want lower-case letters and digits", name)
	}
	if f.Version() < 1 {
		t.Errorf("version %d: want 1 or more", f.Version())
	}
	if f.Name() != name || f.Version() != version {
		t.Error("the name or version changes between calls")
	}
}

func testTooFewPicturesAreNoSequence(t *testing.T, f c.SequenceFinder) {
	if got := find(t, f, nil, never); len(got) != 0 {
		t.Errorf("found %+v in no pictures", got)
	}
	if got := find(t, f, folder()[:1], never); len(got) != 0 {
		t.Errorf("found %+v in one picture", got)
	}
}

func testEachSequenceIsWellMade(t *testing.T, f c.SequenceFinder) {
	given := map[c.FileID]bool{}
	for _, p := range folder() {
		given[p.ID] = true
	}
	for _, s := range find(t, f, folder(), never) {
		if err := c.CheckSequence(s.Name, s.Steps); err != nil {
			t.Errorf("%+v: %v", s, err)
		}
		if s.Confidence <= 0 || s.Confidence > 1 {
			t.Errorf("%+v: a confidence above 0 and at most 1", s)
		}
		for _, st := range s.Steps {
			if !given[st.File] || st.Offered {
				t.Errorf("%+v: step %+v is not a picture given, or is offered", s, st)
			}
		}
	}
}

func testAPictureIsInOneSequenceAtMost(t *testing.T, f c.SequenceFinder) {
	seen := map[c.FileID]bool{}
	for _, s := range find(t, f, folder(), never) {
		for _, st := range s.Steps {
			if seen[st.File] {
				t.Errorf("picture %d is in two sequences", st.File)
			}
			seen[st.File] = true
		}
	}
}

func testTheOrderGivenChangesNothing(t *testing.T, f c.SequenceFinder) {
	want := find(t, f, folder(), never)
	if again := find(t, f, folder(), never); !reflect.DeepEqual(again, want) {
		t.Errorf("twice: %+v, then %+v", want, again)
	}
	back := folder()
	slices.Reverse(back)
	if got := find(t, f, back, never); !reflect.DeepEqual(got, want) {
		t.Errorf("in reverse: %+v; want %+v", got, want)
	}
}

func testTheOwnersAnswersAreKept(t *testing.T, f c.SequenceFinder) {
	for _, s := range find(t, f, folder(), never) {
		a, b := s.Steps[0].File, s.Steps[1].File
		apart := func(x, y c.FileID) bool { return c.PairOf(x, y) == c.PairOf(a, b) }
		for _, s := range find(t, f, folder(), apart) {
			files := filesOf(s.Steps)
			if slices.Contains(files, a) && slices.Contains(files, b) {
				t.Errorf("%d and %d are apart, yet in %+v", a, b, s)
			}
		}
	}
}

func testNothingIsFoundWhenAllAreApart(t *testing.T, f c.SequenceFinder) {
	all := func(c.FileID, c.FileID) bool { return true }
	if got := find(t, f, folder(), all); len(got) != 0 {
		t.Errorf("found %+v with every pair apart", got)
	}
}

func testACancelStopsIt(t *testing.T, f c.SequenceFinder) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := f.Find(ctx, folder(), never)
	if !errors.Is(err, context.Canceled) || len(got) != 0 {
		t.Errorf("cancelled: %+v, %v; want nothing and context.Canceled", got, err)
	}
}

func testThePicturesGivenAreNotChanged(t *testing.T, f c.SequenceFinder) {
	pics := folder()
	find(t, f, pics, never)
	if !reflect.DeepEqual(pics, folder()) {
		t.Error("Find changed the pictures given")
	}
}

func testSequencesAreListedByTheirFirst(t *testing.T, f c.SequenceFinder) {
	got := find(t, f, folder(), never)
	if !slices.IsSortedFunc(got, func(a, b c.FoundSequence) int { return cmp.Compare(a.Steps[0].File, b.Steps[0].File) }) {
		t.Errorf("not by the first step's file: %+v", got)
	}
}

func testAFolderOfVariantsIsNotOneChain(t *testing.T, f c.SequenceFinder) {
	var pics []c.SequencePicture
	for i := range c.MaxSequenceSteps + 10 {
		pics = append(pics, pic(c.FileID(i+1), fmt.Sprintf("555_p%d.png", i), i, 1, float32(i)/1000))
	}
	for _, s := range find(t, f, pics, never) {
		if len(s.Steps) > c.MaxSequenceSteps {
			t.Errorf("a sequence of %d steps", len(s.Steps))
		}
	}
}

// testOneBatchAloneIsNotSure: pictures saved in one batch, of other
// canvases, with names that say no step and no vectors, are nothing the
// owner is shown (ADR 0061 §2: one weak signal never suggests).
func testOneBatchAloneIsNotSure(t *testing.T, f c.SequenceFinder) {
	var pics []c.SequencePicture
	for i := range 10 {
		p := pic(c.FileID(101+i), fmt.Sprintf("F%xaQAE.jpg", 0x3f00+i*31), 0)
		p.Batch, p.Width, p.Height = 4, 1000+100*i, 1000
		pics = append(pics, p)
	}
	for _, s := range find(t, f, pics, never) {
		if s.Confidence >= c.SequenceSureAt {
			t.Errorf("one batch alone is sure: %+v", s)
		}
	}
}

// testACopyIsNeverAStep: one picture saved twice, the same bytes, named
// as a program numbers a name taken, is never two steps (ADR 0061 §2).
func testACopyIsNeverAStep(t *testing.T, f c.SequenceFinder) {
	a, b := pic(201, "fox.png", 0, 1, 0), pic(202, "fox (1).png", 1, 1, 0)
	b.MD5, b.Bytes, a.Bytes, a.PHash, b.PHash = a.MD5, 1000, 1000, 0xF0F0, 0xF0F0
	pics := append(folder(), a, b)
	for _, s := range find(t, f, pics, never) {
		files := filesOf(s.Steps)
		if slices.Contains(files, a.ID) && slices.Contains(files, b.ID) {
			t.Errorf("a copy is two steps of %+v", s)
		}
	}
}

// filesOf lists the steps' files.
func filesOf(steps []c.SequenceStep) []c.FileID {
	out := make([]c.FileID, len(steps))
	for i, s := range steps {
		out[i] = s.File
	}
	return out
}

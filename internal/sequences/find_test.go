package sequences

import (
	"context"
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

var t0 = time.Date(2026, 12, 3, 21, 40, 0, 0, time.UTC)

// pic is a picture saved at minutes after t0, in no batch, without a vector.
func pic(id c.FileID, name string, minutes int) Picture {
	return Picture{SequenceInput: c.SequenceInput{ID: id, Name: name, CreatedAt: t0.Add(time.Duration(minutes) * time.Minute), MD5: name}}
}

func never(a, b c.FileID) bool { return false }

// Find is what Rules finds, with no cancel.
func Find(pics []Picture, not func(a, b c.FileID) bool) []Found {
	got, err := Rules{}.Find(context.Background(), pics, not)
	if err != nil {
		panic(err)
	}
	return got
}

// files are the files of each sequence found.
func files(found []Found) [][]c.FileID {
	out := [][]c.FileID{}
	for _, f := range found {
		ids := []c.FileID{}
		for _, s := range f.Steps {
			ids = append(ids, s.File)
		}
		out = append(out, ids)
	}
	return out
}

func TestAPostsPagesAreASequenceInTheirOrder(t *testing.T) {
	got := Find([]Picture{
		pic(1, "123456789_p2.png", 0), pic(2, "123456789_p0.png", 500), pic(3, "123456789_p1.png", 900),
		pic(4, "987_p0.png", 0),
	}, never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{2, 3, 1}}) {
		t.Fatalf("found %v", files(got))
	}
	if got[0].Name != "123456789" || got[0].FoundBy != "post,name" {
		t.Errorf("found %+v", got[0])
	}
}

func TestNamesNeedOneMoreSignal(t *testing.T) {
	got := Find([]Picture{
		pic(1, "knight_rough.png", 0), pic(2, "knight_final.png", 3), pic(3, "knight_02.png", 5), pic(4, "knight_01.png", 4),
		pic(5, "photo_01.jpg", 0), pic(6, "photo_02.jpg", 600),
	}, never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{1, 4, 3, 2}}) {
		t.Fatalf("found %v; want the knight by role and number, and no camera names saved hours apart", files(got))
	}
	roles := []c.StepRole{c.RoleSketch, c.RoleNone, c.RoleNone, c.RoleFinal}
	for i, s := range got[0].Steps {
		if s.Role != roles[i] {
			t.Errorf("step %d role %q; want %q", i, s.Role, roles[i])
		}
	}
	if got[0].FoundBy != "name,time" {
		t.Errorf("found by %q", got[0].FoundBy)
	}
}

func TestLikenessNeedsTheTimeAndNoDuplicate(t *testing.T) {
	a, b, far, twin := pic(1, "a.png", 0), pic(2, "b.png", 2), pic(3, "c.png", 300), pic(4, "d.png", 3)
	a.Vec, b.Vec, far.Vec = []float32{1, 0.1}, []float32{1, 0.3}, []float32{1, 0.2}
	twin.Vec, twin.MD5 = []float32{1, 0.1}, a.MD5
	if got := Find([]Picture{a, twin}, never); len(got) != 0 {
		t.Errorf("an exact duplicate is no step: %v", files(got))
	}
	got := Find([]Picture{a, b, far}, never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{1, 2}}) {
		t.Fatalf("found %v; want a and b only", files(got))
	}
	if got[0].FoundBy != "time,likeness" || got[0].Name != "a" {
		t.Errorf("found %+v", got[0])
	}
	b.Vec = []float32{0.1, 1}
	if got := Find([]Picture{a, b}, never); len(got) != 0 {
		t.Errorf("unlike pictures saved together: %v", files(got))
	}
}

func TestABatchIsTheTime(t *testing.T) {
	a, b := pic(1, "knight_01.png", 0), pic(2, "knight_02.png", 2)
	a.Batch, b.Batch = 7, 8
	if got := Find([]Picture{a, b}, never); len(got) != 0 {
		t.Errorf("two batches are not one time: %v", files(got))
	}
	b.Batch, b.CreatedAt = 7, t0.Add(time.Hour)
	if got := Find([]Picture{a, b}, never); len(got) != 1 {
		t.Errorf("one batch is one time: %v", files(got))
	}
}

func TestTheOwnersAnswersKeepPicturesApart(t *testing.T) {
	pics := []Picture{pic(1, "1_p0.png", 0), pic(2, "1_p1.png", 0), pic(3, "1_p2.png", 0)}
	not := func(a, b c.FileID) bool { return c.PairOf(a, b) == c.PairOf(2, 3) }
	if got := files(Find(pics, not)); !reflect.DeepEqual(got, [][]c.FileID{{1, 2}}) {
		t.Errorf("found %v; want 3 left out", got)
	}
	all := func(a, b c.FileID) bool { return true }
	if got := Find(pics, all); len(got) != 0 {
		t.Errorf("found %v after Not a sequence", files(got))
	}
}

func TestTooManyStepsAreAFolderOfVariants(t *testing.T) {
	var pics []Picture
	for i := range c.MaxSequenceSteps + 1 {
		pics = append(pics, pic(c.FileID(i+1), "v_"+string(rune('a'+i%26))+string(rune('a'+i/26))+"_01.png", i))
		pics[i].Name = "var_" + time.Duration(i).String() + ".png"
	}
	if got := Find(pics, never); len(got) != 0 {
		t.Errorf("a chain of %d: %v", len(pics), files(got))
	}
}

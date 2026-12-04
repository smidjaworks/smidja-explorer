package sequences

import (
	"context"
	"math"
	"reflect"
	"strconv"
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

// turned is a vector at an angle of turns × the angle whose cosine is
// 0.9 from (1, 0): pictures one turn apart are alike as steps, two not.
func turned(turns int) []float32 {
	a := float64(turns) * math.Acos(0.9)
	return []float32{float32(math.Cos(a)), float32(math.Sin(a))}
}

// drawn gives the pictures one canvas and a vector each, turned by their
// place: neighbours alike as steps are.
func drawn(pics ...Picture) []Picture {
	for i := range pics {
		pics[i].Width, pics[i].Height, pics[i].Vec = 1200, 1600, turned(i)
	}
	return pics
}

func TestAPostsPagesAlikeAreASequenceInTheirOrder(t *testing.T) {
	pics := drawn(pic(1, "123456789_p0.png", 500), pic(2, "123456789_p1.png", 900), pic(3, "123456789_p2.png", 0))
	pics = append(pics, pic(4, "987_p0.png", 0))
	got := Find(pics, never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{1, 2, 3}}) {
		t.Fatalf("found %v", files(got))
	}
	if got[0].Name != "123456789" || got[0].FoundBy != "post,likeness" || got[0].Confidence < c.SequenceSureAt {
		t.Errorf("found %+v", got[0])
	}
}

func TestOneSignalAloneNeverFindsOne(t *testing.T) {
	pages := []Picture{pic(1, "5_p0.png", 0), pic(2, "5_p1.png", 0)}
	numbered := []Picture{pic(3, "wallpaper_01.jpg", 0), pic(4, "wallpaper_02.jpg", 1)}
	alike := drawn(pic(5, "miku a.png", 0), pic(6, "miku b.png", 1))
	for _, set := range [][]Picture{pages, numbered, alike} {
		if got := Find(set, never); len(got) != 0 {
			t.Errorf("found %v: the post, the name with the time, or likeness with the time", files(got))
		}
	}
}

func TestRoleWordsAreEnough(t *testing.T) {
	pics := []Picture{
		pic(1, "knight_rough.png", 0), pic(2, "knight_final.png", 3000), pic(3, "knight_02.png", 5), pic(4, "knight_01.png", 4),
		pic(5, "photo_01.jpg", 0), pic(6, "photo_02.jpg", 1),
	}
	for i := range pics {
		pics[i].Width, pics[i].Height = 1200, 1600
	}
	got := Find(pics, never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{1, 2}, {4, 3}}) {
		t.Fatalf("found %v; want the knight's sketch and final, and its numbered steps", files(got))
	}
	if got[0].Steps[0].Role != c.RoleSketch || got[0].Steps[1].Role != c.RoleFinal || got[0].Confidence < c.SequenceSureAt {
		t.Errorf("found %+v", got[0])
	}
}

func TestNumberedStepsAreFoundByTheirNames(t *testing.T) {
	got := Find(drawn(pic(1, "knight_01.png", 0), pic(2, "knight_02.png", 60), pic(3, "knight_03.png", 900)), never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{1, 2, 3}}) || got[0].FoundBy != "name,likeness" {
		t.Fatalf("found %+v", got)
	}
	plain := []Picture{pic(1, "knight 01.png", 0), pic(2, "knight 02.png", 60), pic(3, "knight 04.png", 900)}
	for i := range plain {
		plain[i].Width, plain[i].Height = 1200, 1600
	}
	got = Find(plain, never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{1, 2, 3}}) || got[0].FoundBy != "name" || got[0].Confidence < c.SequenceSureAt {
		t.Fatalf("with no vectors: %+v", got)
	}
}

func TestACopyOrAnotherCanvasIsNoStep(t *testing.T) {
	a, copied := pic(1, "art.jpg", 0), pic(2, "art (1).jpg", 1)
	a.Vec, copied.Vec = []float32{1, 0}, []float32{1, 0.01}
	if got := Find([]Picture{a, copied}, never); len(got) != 0 {
		t.Errorf("a picture saved twice: %v", files(got))
	}
	pics := drawn(pic(3, "7_p0.png", 0), pic(4, "7_p1.png", 0))
	pics[1].Width = 3000
	if got := Find(pics, never); len(got) != 0 {
		t.Errorf("two canvases: %v", files(got))
	}
}

func TestAFewAlikeAmongAPostsManyPagesAreNotSure(t *testing.T) {
	pics := drawn(pic(1, "8_p0.png", 0), pic(2, "8_p1.png", 0))
	for i := range 8 {
		p := pic(c.FileID(10+i), "8_p"+strconv.Itoa(2+i)+".png", 0)
		p.Width, p.Height, p.Vec = 1200, 1600, turned(3+2*i)
		pics = append(pics, p)
	}
	for _, f := range Find(pics, never) {
		if f.Confidence >= c.SequenceSureAt {
			t.Errorf("two pages alike of ten are sure: %+v", f)
		}
	}
}

func TestTheOwnersAnswersKeepPicturesApart(t *testing.T) {
	pics := drawn(pic(1, "1_p0.png", 0), pic(2, "1_p1.png", 0), pic(3, "1_p2.png", 0))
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

// canvas gives the pictures one canvas.
func canvas(pics ...Picture) []Picture {
	for i := range pics {
		pics[i].Width, pics[i].Height = 1200, 1600
	}
	return pics
}

func TestANameAndItsNumberInBracketsAreSteps(t *testing.T) {
	got := Find(canvas(pic(1, "drawing (2).png", 9), pic(2, "drawing.png", 0), pic(3, "drawing (1).png", 5)), never)
	if !reflect.DeepEqual(files(got), [][]c.FileID{{2, 3, 1}}) || got[0].Name != "drawing" || got[0].Confidence < c.SequenceSureAt {
		t.Fatalf("found %+v", got)
	}
}

func TestNamesAProgramOrACameraGivesAreNoSteps(t *testing.T) {
	for _, names := range [][2]string{
		{"image (1).png", "image (2).png"},
		{"download (3).jpg", "download (4).jpg"},
		{"IMG_2041.JPG", "IMG_2042.JPG"},
		{"Untitled-1.png", "Untitled-2.png"},
		{"Screenshot 2026-12-04 at 10.22.31.png", "Screenshot 2026-12-04 at 10.22.32.png"},
		{"DSC_0001.jpg", "DSC_0002.jpg"},
		{"20261204_01.png", "20261204_02.png"},
		{"0a1b2c3d4e5f60718293_1.png", "0a1b2c3d4e5f60718293_2.png"},
	} {
		if got := Find(canvas(pic(1, names[0], 0), pic(2, names[1], 1)), never); len(got) != 0 {
			t.Errorf("%v: found %v", names, files(got))
		}
	}
	for _, stem := range []string{"new drawing", "knight", "photo of a fox"} {
		if Generic(stem) {
			t.Errorf("%q is generic", stem)
		}
	}
}

func TestACopyIsNeverAStepWhateverTheNames(t *testing.T) {
	same := canvas(pic(1, "x.png", 0), pic(2, "x (1).png", 1))
	same[1].MD5 = same[0].MD5
	near := canvas(pic(3, "y_1.png", 0), pic(4, "y_2.png", 1))
	near[0].PHash, near[1].PHash = 0xF0F0_F0F0_F0F0_F0F0, 0xF0F0_F0F0_F0F0_F0F3
	for _, set := range [][]Picture{same, near} {
		if got := Find(set, never); len(got) != 0 {
			t.Errorf("a copy: %v", files(got))
		}
	}
}

func TestAnotherCanvasOrNumbersFarApartAreNoSteps(t *testing.T) {
	sizes := canvas(pic(1, "name (1).png", 0), pic(2, "name (2).png", 1))
	sizes[1].Width, sizes[1].Height = 1920, 1080
	far := canvas(pic(3, "tree 3.png", 0), pic(4, "tree 200.png", 1))
	unknown := []Picture{pic(5, "fox 1.png", 0), pic(6, "fox 2.png", 1)}
	for _, set := range [][]Picture{sizes, far, unknown} {
		if got := Find(set, never); len(got) != 0 {
			t.Errorf("found %v", files(got))
		}
	}
}

func TestTheVersionFollowsTheTable(t *testing.T) {
	w := Default
	w.W[FeaturePalette] = 1.5
	if (Rules{}).Version() != (Rules{Table: Default}).Version() || (Rules{}).Version() == (Rules{Table: w}).Version() {
		t.Error("the version does not follow the table")
	}
	if (Rules{}).Version()/1_000_000 != RulesVersion {
		t.Errorf("version %d", (Rules{}).Version())
	}
}

func TestExplainRecordsTheFeaturesInTheirOrder(t *testing.T) {
	pics := canvas(pic(1, "knight_01.png", 0), pic(2, "knight_02.png", 1))
	r := (Rules{}).Explain(pics[0], pics[1])
	if len(r.Features) != len(FeatureNames) || r.Features[FeatureNumber] != 1 || r.Features[FeatureSameSize] != 1 ||
		r.Gap != 1 || r.Cosine != -1 || r.Confidence < c.SequenceSureAt || r.Version != RulesVersion {
		t.Errorf("explained %+v", r)
	}
}

package sequences

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The fixtures of the precision test: folders made to look like the
// owner's, each with the sequences that are truly steps of one drawing.
// Vectors are made in a space of fixDim dimensions, so the cosines are
// the ones asked for, give or take a little.

const fixDim = 256

// fixFolder is one folder of the fixtures and its true sequences.
type fixFolder struct {
	name  string
	pics  []Picture
	truth [][]c.FileID
}

// fixMaker hands out the IDs, the times and the vectors of the fixtures.
type fixMaker struct {
	r    *rand.Rand
	next c.FileID
}

func newFixMaker() *fixMaker { return &fixMaker{r: rand.New(rand.NewPCG(61, 2026))} }

// unit is a random vector of length 1.
func (m *fixMaker) unit() []float32 {
	v := make([]float64, fixDim)
	for i := range v {
		v[i] = m.r.NormFloat64()
	}
	return normal(v)
}

func normal(v []float64) []float32 {
	var s float64
	for _, x := range v {
		s += x * x
	}
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(x / math.Sqrt(s))
	}
	return out
}

// near is a vector whose cosine to base is about cos.
func (m *fixMaker) near(base []float32, cos float64) []float32 {
	noise := m.unit()
	v := make([]float64, fixDim)
	for i := range v {
		v[i] = cos*float64(base[i]) + math.Sqrt(1-cos*cos)*float64(noise[i])
	}
	return normal(v)
}

// pic is a picture of the fixtures.
func (m *fixMaker) pic(name string, at time.Time, batch c.BatchID, w, h int, vec []float32) Picture {
	m.next++
	return Picture{
		SequenceInput: c.SequenceInput{
			ID: m.next, Name: name, CreatedAt: at, MD5: fmt.Sprintf("md5-%d", m.next), Batch: batch, Width: w, Height: h,
		},
		Vec: vec,
	}
}

// steps are the vectors of the steps of one drawing: each step alike to
// the one before at about cos, so the sketch and the final are further
// apart.
func (m *fixMaker) steps(n int, cos float64) [][]float32 {
	out := [][]float32{m.unit()}
	for range n - 1 {
		out = append(out, m.near(out[len(out)-1], cos))
	}
	return out
}

// subject is n vectors of different pictures of one subject: each alike
// to the subject at a cosine between lo and hi, so to each other at
// about their product.
func (m *fixMaker) subject(n int, lo, hi float64) [][]float32 {
	base := m.unit()
	out := make([][]float32, n)
	for i := range out {
		out[i] = m.near(base, lo+(hi-lo)*m.r.Float64())
	}
	return out
}

// size is one of the sizes artists and sites use.
func (m *fixMaker) size() (int, int) {
	sizes := [][2]int{{2480, 3508}, {1920, 1080}, {1200, 1600}, {2048, 2048}, {1000, 1414}, {3000, 2000}, {850, 1200}}
	s := sizes[m.r.IntN(len(sizes))]
	return s[0], s[1]
}

var fixT0 = time.Date(2026, 11, 20, 21, 0, 0, 0, time.UTC)

// fixtures are the folders of the precision test.
func fixtures() []fixFolder {
	m := newFixMaker()
	return []fixFolder{
		oneBatchOfDownloads(m), aPostThatIsASet(m), numberedWallpapers(m), lookAlikesSavedTogether(m),
		reDownloads(m), cameraPhotos(m), trueSteps(m), stepsAmongOthers(m),
		theOwnersSteps(m), theOwnersOtherKnight(m), clueSteps(m), theOwnersNonSequences(m),
	}
}

// oneBatchOfDownloads: 40 unrelated pictures of two or three artists
// saved in one batch, with the sites' names: pixiv posts of one page,
// danbooru's, twitter's.
func oneBatchOfDownloads(m *fixMaker) fixFolder {
	f := fixFolder{name: "one batch of unrelated downloads"}
	vecs := slices.Concat(m.subject(15, 0.75, 0.92), m.subject(15, 0.75, 0.92), m.subject(10, 0.6, 0.9))
	for i, v := range vecs {
		w, h := m.size()
		at := fixT0.Add(time.Duration(i) * 20 * time.Second)
		var name string
		switch i % 3 {
		case 0:
			name = fmt.Sprintf("%d_p0.png", 110000000+i*7919)
		case 1:
			name = fmt.Sprintf("__character_%d_drawn_by_artist__%x.jpg", i, 0xa1b2c3+i)
		default:
			name = fmt.Sprintf("F%xaQAE%d.jpg", 0x3f00+i*31, i)
		}
		f.pics = append(f.pics, m.pic(name, at, 1, w, h, v))
	}
	return f
}

// aPostThatIsASet: a post of ten pages that are ten different pictures of
// one character, most on one canvas, saved in one batch.
func aPostThatIsASet(m *fixMaker) fixFolder {
	f := fixFolder{name: "a post's pages that are a set, not steps"}
	for i, v := range m.subject(10, 0.82, 0.95) {
		w, h := 2480, 3508
		if i%4 == 3 {
			w, h = m.size()
		}
		f.pics = append(f.pics, m.pic(fmt.Sprintf("98765432_p%d.png", i), fixT0.Add(time.Duration(i)*time.Second), 2, w, h, v))
	}
	return f
}

// numberedWallpapers: twelve numbered files of one size from one pack,
// different pictures, saved together.
func numberedWallpapers(m *fixMaker) fixFolder {
	f := fixFolder{name: "numbered files of a pack, not steps"}
	for i, v := range m.subject(12, 0.6, 0.9) {
		f.pics = append(f.pics, m.pic(fmt.Sprintf("wallpaper_%02d.jpg", i+1), fixT0.Add(time.Duration(i)*time.Second), 3, 1920, 1080, v))
	}
	return f
}

// lookAlikesSavedTogether: twenty variants of one character, very alike,
// saved within minutes without a batch, names with no step token.
func lookAlikesSavedTogether(m *fixMaker) fixFolder {
	f := fixFolder{name: "look-alikes saved together"}
	for i, v := range m.subject(20, 0.92, 0.97) {
		w, h := 1200, 1600
		if i%3 == 0 {
			w, h = m.size()
		}
		f.pics = append(f.pics, m.pic(fmt.Sprintf("miku %x.png", 0xbeef+i*977), fixT0.Add(time.Duration(i)*time.Minute), 0, w, h, v))
	}
	return f
}

// reDownloads: pictures saved twice, the copy a smaller size of the same
// picture with " (1)" after its name.
func reDownloads(m *fixMaker) fixFolder {
	f := fixFolder{name: "pictures saved twice"}
	for i := range 6 {
		v := m.unit()
		at := fixT0.Add(time.Duration(i) * time.Hour)
		f.pics = append(f.pics,
			m.pic(fmt.Sprintf("art%d.jpg", i), at, 0, 2000, 3000, v),
			m.pic(fmt.Sprintf("art%d (1).jpg", i), at.Add(time.Minute), 0, 1000, 1500, m.near(v, 0.995)))
	}
	return f
}

// cameraPhotos: thirty photos of a walk, some taken in bursts.
func cameraPhotos(m *fixMaker) fixFolder {
	f := fixFolder{name: "a camera's photos"}
	base := m.unit()
	for i := range 30 {
		v := m.near(base, 0.6)
		if i%5 != 0 {
			v = m.near(f.pics[len(f.pics)-1].Vec, 0.9) // a burst
		}
		f.pics = append(f.pics, m.pic(fmt.Sprintf("IMG_%04d.JPG", 2031+i), fixT0.Add(time.Duration(i)*10*time.Second), 0, 4032, 3024, v))
	}
	return f
}

// trueSteps: the steps of drawings, as artists post and save them.
func trueSteps(m *fixMaker) fixFolder {
	f := fixFolder{name: "steps of drawings"}
	add := func(names []string, gap time.Duration, batch c.BatchID, w, h int, vecs [][]float32) {
		var ids []c.FileID
		at := fixT0.Add(time.Duration(len(f.pics)) * time.Hour)
		for i, n := range names {
			var v []float32
			if vecs != nil {
				v = vecs[i]
			}
			f.pics = append(f.pics, m.pic(n, at.Add(time.Duration(i)*gap), batch, w, h, v))
			ids = append(ids, m.next)
		}
		f.truth = append(f.truth, ids)
	}
	add([]string{"22222222_p0.png", "22222222_p1.png", "22222222_p2.png", "22222222_p3.png", "22222222_p4.png"}, time.Second, 4, 2480, 3508, m.steps(5, 0.9))
	add([]string{"knight_sketch.png", "knight_lines.png", "knight_flats.png", "knight_final.png"}, 2*time.Minute, 0, 1200, 1600, m.steps(4, 0.88))
	add([]string{"dragon_01.png", "dragon_02.png", "dragon_03.png", "dragon_04.png", "dragon_05.png", "dragon_06.png"}, 30*time.Second, 5, 2000, 2000, m.steps(6, 0.91))
	add([]string{"elf_rough.png", "elf_final.png"}, 24*time.Hour, 0, 1000, 1414, nil)
	add([]string{"33333333_p0.jpg", "33333333_p1.jpg", "33333333_p2.jpg"}, time.Second, 6, 1600, 2400, m.steps(3, 0.86))
	add([]string{"witch wip 1.png", "witch wip 2.png", "witch wip 3.png"}, 5*time.Minute, 0, 3000, 4000, m.steps(3, 0.9))
	return f
}

// stepsAmongOthers: one drawing's steps in a folder of other pictures of
// its artist, saved in one batch, with a post of two pages of different
// pictures beside it.
func stepsAmongOthers(m *fixMaker) fixFolder {
	f := fixFolder{name: "steps among other pictures"}
	steps := m.steps(4, 0.9)
	var truth []c.FileID
	for i, v := range steps {
		f.pics = append(f.pics, m.pic(fmt.Sprintf("44444444_p%d.png", i), fixT0.Add(time.Duration(i)*time.Second), 7, 2480, 3508, v))
		truth = append(truth, m.next)
	}
	f.truth = [][]c.FileID{truth}
	for i, v := range m.subject(12, 0.8, 0.93) {
		w, h := m.size()
		f.pics = append(f.pics, m.pic(fmt.Sprintf("%d_p0.png", 55000000+i), fixT0.Add(time.Duration(10+i)*time.Second), 7, w, h, v))
	}
	for i, v := range m.subject(2, 0.8, 0.85) {
		f.pics = append(f.pics, m.pic(fmt.Sprintf("66666666_p%d.png", i), fixT0.Add(time.Duration(30+i)*time.Second), 7, 2480, 3508, v))
	}
	return f
}

// fixScore is how a finder did on the fixtures: the sequences it would
// suggest, those that are a true sequence (most of its steps, and most
// of the found sequence's steps true), and the true ones there were.
type fixScore struct {
	suggested, right, truth, recalled int
}

// matches: the found steps and the true ones share at least 80 % of the
// larger.
func matches(found Found, truth []c.FileID) bool {
	both := 0
	for _, st := range found.Steps {
		if slices.Contains(truth, st.File) {
			both++
		}
	}
	return float64(both) >= 0.8*float64(max(len(found.Steps), len(truth)))
}

// score runs the finder over each folder; only what reaches the sureness
// the app suggests at counts.
func score(t *testing.T, f c.SequenceFinder) (fixScore, map[string]int) {
	t.Helper()
	var s fixScore
	wrong := map[string]int{}
	for _, folder := range fixtures() {
		found, err := f.Find(context.Background(), folder.pics, never)
		if err != nil {
			t.Fatal(err)
		}
		s.truth += len(folder.truth)
		hit := map[int]bool{}
		for _, x := range found {
			if x.Confidence < c.SequenceSureAt {
				continue
			}
			s.suggested++
			at := slices.IndexFunc(folder.truth, func(tr []c.FileID) bool { return matches(x, tr) })
			if at >= 0 {
				s.right++
				hit[at] = true
			} else {
				wrong[folder.name]++
			}
		}
		s.recalled += len(hit)
	}
	return s, wrong
}

// TestPrecisionOnTheFixtures holds the rules to suggesting only what they
// are almost sure of: on folders like the owner's, nearly every
// suggestion is a true sequence, and most true sequences are found.
func TestPrecisionOnTheFixtures(t *testing.T) {
	s, wrong := score(t, Rules{})
	precision := float64(s.right) / float64(max(1, s.suggested))
	recall := float64(s.recalled) / float64(s.truth)
	t.Logf("suggested %d, right %d (precision %.2f); true %d, found %d (recall %.2f); wrong by folder %v",
		s.suggested, s.right, precision, s.truth, s.recalled, recall, wrong)
	// RulesVersion 1 suggested 20 here, 6 of them right (precision 0.30,
	// recall 0.86): a post alone, a name with the time, likeness with the
	// time each made one.
	if precision < 0.95 || recall < 0.85 {
		t.Errorf("precision %.2f, recall %.2f; want at least 0.95 and 0.85", precision, recall)
	}
}

// TestEachClueOnTheFixtures logs what each clue does on the fixtures:
// the precision and recall with its weight at 0. The image clues an
// image model is not needed for, the layout and the palette, each find a
// sequence the names alone do not.
func TestEachClueOnTheFixtures(t *testing.T) {
	all, _ := score(t, Rules{})
	for f, name := range FeatureNames {
		w := Default
		w.W[f] = 0
		s, _ := score(t, Rules{Table: w})
		t.Logf("without %-10s precision %.2f, recall %.2f", name, float64(s.right)/float64(max(1, s.suggested)), float64(s.recalled)/float64(s.truth))
		if (Feature(f) == FeatureLayout || Feature(f) == FeaturePalette) && s.recalled >= all.recalled {
			t.Errorf("without %s the rules still find %d of %d", name, s.recalled, all.recalled)
		}
	}
}

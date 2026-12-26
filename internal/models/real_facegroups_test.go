package models

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/faces/facegroups"
)

// The groups of unnamed faces (ADR 0070) on real faces, with
// REFLIB_TEST_FACES and REFLIB_TEST_RUNTIME set as for the gate of ADR
// 0065 §9: every photo under photos\<person>, people with many photos
// and people with one, through the real worker, the detector and each
// recogniser, then grouped with no one named. It reports, for a few cuts,
// how pure the groups are, and holds the entry's own cut to a floor. Not
// a timing run. Public photos only, never the owner's.

const (
	// groupPurity is the least share of the grouped faces that lie in a
	// group of their own person, at the entry's cut. Two photos of the
	// set are filed under one person and show, by both recognisers,
	// another of the set; they are counted as wrong all the same.
	groupPurity = 0.998
	// groupMixed is the most groups in a hundred that may hold two people.
	groupMixed = 1.5
	// groupFound is the least share of the faces of people with MinSize
	// photos or more that are in a group.
	groupFound = 0.80
	// groupFew is how many photos of a person the second reading keeps:
	// people the library has little of, where a face's nearest are mostly
	// other people and the cut alone keeps them apart. groupFewPurity is
	// the purity held there.
	groupFew       = 4
	groupFewPurity = 0.995
)

// groupFace is one face of the set: whose it is, and its vector.
type groupFace struct {
	who string
	vec []float32
}

// groupPeople are every person's photos, by name.
func groupPeople(t *testing.T, dir string) (names []string, photos [][]string) {
	t.Helper()
	people, err := os.ReadDir(filepath.Join(dir, "photos"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range people {
		files, _ := filepath.Glob(filepath.Join(dir, "photos", p.Name(), "*.jpg"))
		slices.Sort(files)
		if len(files) > 0 {
			names, photos = append(names, p.Name()), append(photos, files)
		}
	}
	if len(names) < 2 {
		t.Skip("fewer than two people with photos")
	}
	return names, photos
}

// groupFaces are the set's faces as a recogniser reads them, each photo's
// face nearest its middle.
func groupFaces(t *testing.T, r c.FaceRecogniser, names []string, found [][]c.FaceInput) []groupFace {
	t.Helper()
	var out []groupFace
	for p, vecs := range gateEmbed(t, r, found) {
		for _, v := range vecs {
			out = append(out, groupFace{who: names[p], vec: v})
		}
	}
	return out
}

// groupFirst are the first n faces of each person.
func groupFirst(faces []groupFace, n int) []groupFace {
	var out []groupFace
	seen := map[string]int{}
	for _, f := range faces {
		if seen[f.who]++; seen[f.who] <= n {
			out = append(out, f)
		}
	}
	return out
}

// groupScore is how the groups of a cut stand against the people.
type groupScore struct {
	groups, mixed, grouped, right int
	wanted, found, split          int
}

func (s groupScore) purity() float64 { return share(s.right, s.grouped) }

func share(n, of int) float64 {
	if of == 0 {
		return 1
	}
	return float64(n) / float64(of)
}

func (s groupScore) String() string {
	return fmt.Sprintf("%d groups, %d mixed, purity %.2f%% of %d grouped, %.1f%% of %d groupable faces left out, %d people over several groups",
		s.groups, s.mixed, 100*s.purity(), s.grouped, 100*(1-share(s.found, s.wanted)), s.wanted, s.split)
}

// groupAt groups the faces at a cut and scores the groups. Face i is
// picture i+1's first face.
func groupAt(t *testing.T, faces []groupFace, cut float64) groupScore {
	t.Helper()
	p := &facegroups.Points{}
	count := map[string]int{}
	for i, f := range faces {
		p.Put(c.FaceRef{File: c.FileID(i + 1), Face: 1}, f.vec)
		count[f.who]++
	}
	state, err := facegroups.Build(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	var s groupScore
	for _, n := range count {
		if n >= facegroups.MinSize {
			s.wanted += n
		}
	}
	groupsOf := map[string]int{}
	for _, g := range state.Groups(facegroups.Options{Cut: float32(cut)}) {
		who, most := groupMajority(faces, g)
		s.groups++
		s.grouped += g.Size
		s.right += most
		groupsOf[who]++
		if most != g.Size {
			s.mixed++
		}
		for _, m := range g.Members {
			if count[faces[m.File-1].who] >= facegroups.MinSize {
				s.found++
			}
		}
	}
	for _, n := range groupsOf {
		if n > 1 {
			s.split++
		}
	}
	return s
}

// groupMajority is the person most of a group's faces are, and how many.
func groupMajority(faces []groupFace, g c.FaceGroup) (who string, most int) {
	by := map[string]int{}
	for _, m := range g.Members {
		by[faces[m.File-1].who]++
	}
	for name, n := range by {
		if n > most || (n == most && name < who) {
			who, most = name, n
		}
	}
	return who, most
}

func TestTheFaceGroupsWithTheRealModels(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	s, device := gateSupervisor(t)
	names, photos := groupPeople(t, dir)
	_, yunet, ok := gateEntry(t, dir, "yunet-2023mar", device)
	if !ok {
		t.Fatal("the detector's file is not there")
	}
	found, missed := gateDetect(t, NewWorkerFaceDetector(yunet, s), photos)
	t.Logf("%d people; no face that counts in %d photos", len(names), missed)
	for _, id := range []string{"sface-2021dec", "auraface-v1"} {
		entry, e, ok := gateEntry(t, dir, id, device)
		if !ok {
			t.Logf("%s: not there, left out", id)
			continue
		}
		faces := groupFaces(t, NewWorkerFaceRecogniser(e, s), names, found)
		own := entry.Faces.Group.Cut
		few := groupFirst(faces, groupFew)
		for _, cut := range []float64{own - 0.15, own - 0.10, own - 0.05, own, own + 0.05, own + 0.10} {
			t.Logf("%s, %d faces, cut %.2f: %s", id, len(faces), cut, groupAt(t, faces, cut))
			t.Logf("%s, %d faces, %d of a person at most, cut %.2f: %s", id, len(few), groupFew, cut, groupAt(t, few, cut))
		}
		at := groupAt(t, faces, own)
		if at.purity() < groupPurity || 100*share(at.mixed, at.groups) > groupMixed || share(at.found, at.wanted) < groupFound {
			t.Errorf("%s at its cut %.2f: %s", id, own, at)
		}
		if at := groupAt(t, few, own); at.purity() < groupFewPurity {
			t.Errorf("%s at its cut %.2f, %d of a person at most: %s", id, own, groupFew, at)
		}
	}
}

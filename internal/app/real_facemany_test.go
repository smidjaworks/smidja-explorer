package app

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"reflib/internal/classify"

	c "reflib/internal/contracts"
)

// The match by face with many examples (ADR 0065 §7, §9), with the real
// worker and models as TestTheFaceMatchsScoresWithTheRealModels: the
// people of the public set with manyLeast photos or more, manyMost of
// each at most, the last manyHeld of each never confirmed and looked
// for, among manyStrangers people with one photo each, who are no one's.
// With 5, 15, 30 and 50 photos confirmed, for the people who have as
// many, and then with each person's 5 and 10 highest pictures of other
// people rejected, which are left out of the count from then: a person's
// own photos stay found, whatever was rejected, and the pictures of
// other people at the evidence's floor or more do not grow with the
// examples. A few of those pictures score as the person's own in every
// round: the set files a photo of several people under one name. Public
// photos only, copied to a folder of the test's.
const (
	manyLeast     = 35
	manyMost      = 55
	manyHeld      = 5
	manyStrangers = 400
	manyOwn       = 95.0 // of a hundred own photos at the evidence's floor or more
	// manyMore is how many more pictures of other people may be at the
	// evidence's floor or more with more examples than with five, for
	// the people who are in every round.
	manyMore = 1
)

var manyKnown = []int{5, 15, 30, 50}

// manyRejects are how many pictures of other people are rejected for
// each person, one round after another.
var manyRejects = []int{5, 10}

// manyRig is the rig of the run: each person's photos by their place in
// the files, the strangers after them.
type manyRig struct {
	*modelRig
	cl         *Classifier
	recogniser string
	first      []int // each person's first file
	count      []int // and how many photos
	tags       []c.TagID
	confirmed  []int                         // how many of each person's photos are confirmed
	rejected   map[c.TagID]map[c.FileID]bool // the pictures rejected for each person
}

// manyPhotos copies the photos into a folder of the test's: "p<person>_<n>.jpg"
// for the people with manyLeast or more, "x<n>.jpg" for a stranger; it
// gives the folder and how many photos each person has.
func manyPhotos(t *testing.T, dir string) (string, []int) {
	t.Helper()
	people, err := os.ReadDir(filepath.Join(dir, "photos"))
	must(t, err)
	root := t.TempDir()
	var counts []int
	strangers := 0
	for _, p := range people {
		files, _ := filepath.Glob(filepath.Join(dir, "photos", p.Name(), "*.jpg"))
		sort.Strings(files)
		switch {
		case len(files) >= manyLeast:
			files = files[:min(len(files), manyMost)]
			for n, f := range files {
				copyPhoto(t, f, filepath.Join(root, fmt.Sprintf("p%02d_%02d.jpg", len(counts), n)))
			}
			counts = append(counts, len(files))
		case len(files) == 1 && strangers < manyStrangers:
			copyPhoto(t, files[0], filepath.Join(root, fmt.Sprintf("x%03d.jpg", strangers)))
			strangers++
		}
	}
	if len(counts) < 2 {
		t.Skip("fewer than two people with enough photos")
	}
	return root, counts
}

func copyPhoto(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	must(t, err)
	must(t, os.WriteFile(to, data, 0o644))
}

func TestTheFaceMatchWithManyExamplesWithTheRealModels(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	root, counts := manyPhotos(t, dir)
	for _, recogniser := range []string{sfaceID, auraID} {
		t.Run(recogniser, func(t *testing.T) { manyMatch(t, dir, root, recogniser, counts) })
	}
}

func manyMatch(t *testing.T, dir, root, recogniser string, counts []int) {
	r, cl := realRig(t, dir, root, recogniser)
	k := &manyRig{
		modelRig: r, cl: cl, recogniser: recogniser, count: counts,
		tags: make([]c.TagID, len(counts)), confirmed: make([]int, len(counts)), rejected: map[c.TagID]map[c.FileID]bool{},
	}
	at := 0
	for _, n := range counts {
		k.first, at = append(k.first, at), at+n
	}
	t.Logf("%s: %d people with %d to %d photos, the last %d of each looked for, and %d pictures of strangers",
		recogniser, len(counts), manyLeast, manyMost, manyHeld, len(r.files)-at)
	withFive := 0
	for i, known := range manyKnown {
		for p := range k.tags {
			k.confirm(t, p, known)
		}
		k.settle(t)
		wrong := k.report(t, known, fmt.Sprintf("%2d confirmed", known))
		if i == 0 {
			withFive = wrong
		}
		if wrong > withFive+manyMore {
			t.Errorf("%s, %d confirmed: %d pictures of other people at the floor or more, %d with five", recogniser, known, wrong, withFive)
		}
	}
	for _, n := range manyRejects {
		k.reject(t, n)
		k.settle(t)
		k.report(t, 0, fmt.Sprintf("all confirmed, %2d rejected", n))
	}
}

// has says whether a person has photos enough for known confirmed ones
// beside those looked for.
func (k *manyRig) has(p, known int) bool { return k.count[p] >= known+manyHeld }

// confirm confirms a person's photos up to known, when the person has as
// many, for the person's tag, made at the first.
func (k *manyRig) confirm(t *testing.T, p, known int) {
	t.Helper()
	if !k.has(p, known) {
		return
	}
	files := k.files[k.first[p]+k.confirmed[p] : k.first[p]+known]
	if k.confirmed[p] == 0 {
		k.tags[p] = k.person(t, fmt.Sprintf("person %02d", p), files...)
	} else {
		must(t, k.lib.SettleTags(tctx, 0, files, []c.TagDecision{{Tag: k.tags[p], State: c.TagConfirmed}}))
	}
	k.confirmed[p] = known
}

// settle runs the jobs, the match and the merge until nothing is left.
func (k *manyRig) settle(t *testing.T) {
	t.Helper()
	for range 20 { // the rig's drain takes a hundred turns at most
		running := k.describe.running()
		must(t, k.describe.fill(tctx, running))
		n, err := k.describe.turn(tctx, running)
		must(t, err)
		if n == 0 {
			break
		}
		for range 98 {
			if n, err = k.describe.turn(tctx, running); err != nil || n == 0 {
				break
			}
		}
		must(t, err)
	}
	k.drain(t)
	must(t, k.cl.pass(tctx))
	must(t, k.cl.pass(tctx))
	k.mergeAll(t)
}

// scored are the rules by tag and every picture's face vectors.
func (k *manyRig) scored(t *testing.T) (map[c.TagID]c.ClassifierRule, map[c.FileID][]c.ViewVector) {
	t.Helper()
	vecs, err := k.vecs.GetVectors(tctx, k.recogniser, k.files)
	must(t, err)
	fitted, err := k.lib.ClassifierRules(tctx, k.recogniser)
	must(t, err)
	return keyed(fitted, func(x c.ClassifierRule) c.TagID { return x.Tag }), vecs
}

// own says whether the file is one of the person's photos.
func (k *manyRig) own(p, file int) bool { return file >= k.first[p] && file < k.first[p]+k.count[p] }

// held says whether the file is one of the person's photos looked for.
func (k *manyRig) held(p, file int) bool {
	return k.own(p, file) && file >= k.first[p]+k.count[p]-manyHeld
}

// reject rejects, for each person, the pictures of other people the
// person's rule scores highest, until n are rejected for the person.
func (k *manyRig) reject(t *testing.T, n int) {
	t.Helper()
	rules, vecs := k.scored(t)
	for p, tag := range k.tags {
		rule, ok := rules[tag]
		if !ok {
			continue
		}
		if k.rejected[tag] == nil {
			k.rejected[tag] = map[c.FileID]bool{}
		}
		var others []c.FileID
		score := map[c.FileID]float64{}
		for i, f := range k.files {
			if !k.own(p, i) && !k.rejected[tag][f] {
				others, score[f] = append(others, f), faceBest(rule, vecs[f])
			}
		}
		slices.SortStableFunc(others, func(a, b c.FileID) int { return cmp.Compare(score[b], score[a]) })
		more := others[:n-len(k.rejected[tag])]
		for _, f := range more {
			k.rejected[tag][f] = true
		}
		must(t, k.lib.SettleTags(tctx, 0, more, []c.TagDecision{{Tag: tag, State: c.TagRejected}}))
	}
}

// faceBest is the rule's score of a picture's best face, by the centre
// each is nearest.
func faceBest(rule c.ClassifierRule, faces []c.ViewVector) float64 {
	best := 0.0
	for _, f := range faces {
		if f.View.Kind == c.ViewFace {
			best = max(best, classify.FaceScore(rule, f.Vec))
		}
	}
	return best
}

// manyRow are the scores of the people of one row of the report.
type manyRow struct {
	people      int
	own, others []float64
}

// report says how the photos looked for and the pictures of other people
// score: for the people with known confirmed (0 is every person, each
// with all it has), and for those who are in every round, so the rounds
// compare. It holds the person's own photos to be found, and gives how
// many pictures of other people are at the evidence's floor or more for
// the people of every round.
func (k *manyRig) report(t *testing.T, known int, round string) int {
	t.Helper()
	rules, vecs := k.scored(t)
	suggest := k.core.faceSuggestsAt()
	rows := map[string]*manyRow{"the people of this round": {}, "the people of every round": {}}
	for p, tag := range k.tags {
		rule, ok := rules[tag]
		if !ok || (known > 0 && !k.has(p, known)) {
			continue
		}
		var own, others []float64
		for i, f := range k.files {
			switch {
			case k.held(p, i):
				own = append(own, faceBest(rule, vecs[f]))
			case !k.own(p, i) && !k.rejected[tag][f]:
				others = append(others, faceBest(rule, vecs[f]))
			}
		}
		for name, row := range rows {
			if name == "the people of this round" || k.has(p, manyKnown[len(manyKnown)-1]) {
				row.people, row.own, row.others = row.people+1, append(row.own, own...), append(row.others, others...)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		row := rows[name]
		slices.Sort(row.own)
		slices.Sort(row.others)
		t.Logf("%s | %s | %s: %2d | own photos %3d: at %.2f or more %5.1f %%, at %.2f or more %5.1f %%, 5th %.2f 50th %.2f | others' pictures %5d: at %.2f or more %3d, at %.2f or more %3d, 95th %.2f highest %.2f",
			k.recogniser, round, name, row.people, len(row.own),
			classify.ExampleFloor, shareAt(row.own, classify.ExampleFloor), suggest, shareAt(row.own, suggest), at(row.own, 5), at(row.own, 50),
			len(row.others), classify.ExampleFloor, countAt(row.others, classify.ExampleFloor), suggest, countAt(row.others, suggest), at(row.others, 95), at(row.others, 100))
	}
	all := rows["the people of this round"]
	if found := shareAt(all.own, classify.ExampleFloor); found < manyOwn {
		t.Errorf("%s, %s: %.1f %% of a person's own photos at the floor or more (%.0f wanted)", k.recogniser, round, found, manyOwn)
	}
	return countAt(rows["the people of every round"].others, classify.ExampleFloor)
}

// countAt is how many of the values are at the bar or more.
func countAt(values []float64, bar float64) int {
	n := 0
	for _, v := range values {
		n += count(v >= bar)
	}
	return n
}

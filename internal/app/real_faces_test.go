package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
	"time"

	"reflib/internal/classify"
	"reflib/internal/models"
	"reflib/internal/vectors"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The match by face end to end (ADR 0065 §7) with the real worker and the
// real face models, through the app's jobs on in-memory stores: only with
// REFLIB_TEST_FACES and REFLIB_TEST_RUNTIME set as for the gate of
// internal/models/real_faces_test.go. Each person's first photos are
// confirmed for a tag recognised by face; the report says how many of the
// others the match finds, and how many pictures of other people it names.
// It fails when the jobs do not run or nothing is found. Public photos
// only, copied to a folder of the test's; never the owner's.

const (
	realPeople = 10 // people, by name
	realEach   = 8  // photos of each
	realKnown  = 5  // of them confirmed; the rest are looked for
)

// realPhotos copies realEach photos of realPeople people into a folder of
// the test's, a file "<person>_<n>.jpg" each, and gives the folder.
func realPhotos(t *testing.T, dir string) string {
	t.Helper()
	return realPhotosOf(t, dir, realPeople, realEach)
}

// realPhotosOf copies the first each photos of the first people who have
// as many into a folder of the test's, a file "<person>_<n>.jpg" each, in
// the order of the names, and gives the folder.
func realPhotosOf(t *testing.T, dir string, most, each int) string {
	t.Helper()
	people, err := os.ReadDir(filepath.Join(dir, "photos"))
	must(t, err)
	root, taken := t.TempDir(), 0
	for _, p := range people {
		files, _ := filepath.Glob(filepath.Join(dir, "photos", p.Name(), "*.jpg"))
		sort.Strings(files)
		if len(files) < each || taken == most {
			continue
		}
		for n, f := range files[:each] {
			data, err := os.ReadFile(f)
			must(t, err)
			must(t, os.WriteFile(filepath.Join(root, fmt.Sprintf("%02d_%02d.jpg", taken, n)), data, 0o644))
		}
		taken++
	}
	if taken < 2 {
		t.Skip("fewer than two people with enough photos")
	}
	return root
}

// realWorker runs the built worker with REFLIB_TEST_RUNTIME loaded, and
// says the device its models load on.
func realWorker(t *testing.T) (*worker.Supervisor, string) {
	t.Helper()
	exe, err := filepath.Abs(filepath.Join("..", "..", "bin", worker.ExeName))
	must(t, err)
	runtime := os.Getenv("REFLIB_TEST_RUNTIME")
	if _, err := os.Stat(exe); err != nil || runtime == "" {
		t.Skip("the worker is not built, or REFLIB_TEST_RUNTIME is not set")
	}
	s := worker.NewSupervisor(exe, io.Discard, nil)
	go s.Run()
	t.Cleanup(s.Stop)
	got, err := s.LoadRuntime(tctx, c.LoadRuntimeParams{Dir: runtime})
	must(t, err)
	if len(got.Providers) > 0 && got.Providers[0] == "cuda" {
		return s, "cuda"
	}
	return s, "cpu"
}

// realRig is the model rig with the catalogue's detector and recogniser
// run by the real worker, the photos of root as its library, and the
// classifier running the match. The detector looks at every picture.
func realRig(t *testing.T, dir, root, recogniser string) (*modelRig, *Classifier) {
	t.Helper()
	sup, device := realWorker(t)
	r := newModelRig(t, 0)
	r.realWorker, r.realFaces = sup, map[string]models.Entry{}
	cat, err := models.BuiltIn()
	must(t, err)
	folders := map[string]string{yunetID: "yunet", sfaceID: "sface", auraID: "auraface"}
	for id, role := range map[string]c.ModelRole{yunetID: c.RoleDetectorFace, recogniser: c.RoleRecogniserFace} {
		e, ok := cat.Entry(id)
		if !ok {
			t.Fatalf("the catalogue does not offer %s", id)
		}
		run := e.Runner(filepath.Join(dir, folders[id]), nil)
		run.Load.Device = device
		if _, err := os.Stat(filepath.Join(run.Load.Dir, run.Load.ImageFile)); err != nil {
			t.Skipf("%s is not there", id)
		}
		r.realFaces[id] = run
		r.install(t, run.Info, role)
	}
	reads := embedderInfo(siglipID) // the classifier's pass runs beside an image model
	reads.Inputs = append(reads.Inputs, c.ViewText)
	r.install(t, reads, c.RoleEmbedderImage)
	r.photos(t, root)
	r.core.Vectors = r.vecs
	cl := NewClassifier(r.lib, r.vecs, vectors.NewLoader(r.vecs))
	r.core.UseClassifier(cl)
	return r, cl
}

// photos makes the pictures of root the rig's library, each read and
// claimed, by name.
func (r *modelRig) photos(t *testing.T, root string) {
	t.Helper()
	d, err := r.lib.EnsureDir(tctx, root)
	must(t, err)
	must(t, r.lib.SetLibrary(tctx, d.ID, true))
	names, err := os.ReadDir(root)
	must(t, err)
	entries := make([]c.ScanEntry, len(names))
	for i, n := range names {
		entries[i] = c.ScanEntry{Name: n.Name(), Kind: c.KindImage, Size: int64(i + 1), CreatedAt: time.Unix(int64(i), 0), ModifiedAt: time.Unix(int64(i), 0)}
	}
	must(t, r.lib.UpsertScan(tctx, root, entries))
	r.dir = d.ID
	r.files, err = r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	for i, id := range r.files {
		must(t, r.lib.SetProbe(tctx, id, c.ProbeInfo{Width: 4, Height: 4, MD5: fmt.Sprintf("photo-%d", i)}))
		_, err := r.lib.ClaimNew(tctx, id)
		must(t, err)
	}
}

func TestTheMatchByFaceWithTheRealModels(t *testing.T) {
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	root := realPhotos(t, dir)
	for _, recogniser := range []string{sfaceID, auraID} {
		t.Run(recogniser, func(t *testing.T) { realMatch(t, dir, root, recogniser) })
	}
}

// realMatch confirms each person's first photos, runs the jobs and the
// match, and reports what the match names.
func realMatch(t *testing.T, dir, root, recogniser string) {
	r, cl := realRig(t, dir, root, recogniser)
	people := len(r.files) / realEach
	tags := make([]c.TagID, people)
	for p := range people {
		tags[p] = r.person(t, fmt.Sprintf("person %02d", p), r.files[p*realEach:p*realEach+realKnown]...)
	}
	start := time.Now()
	r.drain(t)
	looked, err := r.vecs.CountFaces(tctx, yunetID)
	must(t, err)
	read, err := r.vecs.CountVectors(tctx, recogniser)
	must(t, err)
	t.Logf("%d people, %d photos: %d looked at, %d with a face, %d faces, %d read, in %v",
		people, len(r.files), looked.Files, looked.WithFaces, looked.Faces, read, time.Since(start).Round(time.Millisecond))
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx))
	r.mergeAll(t)
	rules, err := r.lib.ClassifierRules(tctx, recogniser)
	must(t, err)
	if len(rules) != people {
		t.Errorf("%d rules for %d people", len(rules), people)
	}
	realReport(t, r, recogniser, tags)
}

// realTally counts what the match says of the pictures not confirmed.
type realTally struct {
	own, ownUnsure, ownSuggested          int // a person's other photos: all, at Not sure or more, suggested
	others, othersUnsure, othersSuggested int // every other person's photos, per tag
	ownP, othersP                         []float64
}

func realReport(t *testing.T, r *modelRig, recogniser string, tags []c.TagID) {
	t.Helper()
	have, err := r.lib.EvidenceOf(tctx, c.ProducerFaceMatch, r.files)
	must(t, err)
	rules := r.merge.Rules()
	var n realTally
	for i, f := range r.files {
		person, known := i/realEach, i%realEach < realKnown
		matched := classify.MatchedFaces(have[f], recogniser)
		for p, tag := range tags {
			m, hit := matched[tag]
			conf := r.suggested(t, f, tag)
			switch {
			case p == person && !known:
				n.own++
				n.ownP = append(n.ownP, m.P)
				n.ownUnsure += count(hit && conf >= rules.Unsure)
				n.ownSuggested += count(hit && conf >= rules.Suggest)
			case p != person:
				n.others++
				if hit {
					n.othersP = append(n.othersP, m.P)
				}
				n.othersUnsure += count(hit && conf >= rules.Unsure)
				n.othersSuggested += count(hit && conf >= rules.Suggest)
			}
		}
	}
	slices.Sort(n.ownP)
	slices.Sort(n.othersP)
	t.Logf("%s: of %d photos of the person not confirmed, %d at Not sure or more, %d suggested; scores %.2f",
		recogniser, n.own, n.ownUnsure, n.ownSuggested, n.ownP)
	t.Logf("%s: of %d pairs of a person and another's photo, %d at Not sure or more, %d suggested; scores %.2f",
		recogniser, n.others, n.othersUnsure, n.othersSuggested, n.othersP)
	if n.ownUnsure == 0 {
		t.Errorf("%s: the match found none of the %d photos", recogniser, n.own)
	}
}

func count(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

// The calibration of the match's scores (ADR 0065 §9), a report only: it
// changes no constant and fails only when no rule is fitted. SFace on people
// with calEach public photos or more; each person's last calHeld photos
// are never confirmed and are what is looked for, with 5, 8 and 15 of the
// others confirmed. For each: the merged estimate of a person's own
// photos and of every other person's, how many are suggestions at the
// merge's bar now, and how many would be were the face rule's calibrated
// score counted at a trust of 0.95 under a cap of 0.9.
const (
	calPeople = 30
	calEach   = 20
	calHeld   = 5
	// The trust and the cap asked about, beside the recogniser's 0.85 and
	// the rank's 0.8.
	calTrust = 0.95
	calCap   = 0.9
)

var calKnown = []int{5, 8, 15}

func TestTheFaceMatchsScoresWithTheRealModels(t *testing.T) {
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	root := realPhotosOf(t, dir, calPeople, calEach)
	r, cl := realRig(t, dir, root, sfaceID)
	people := len(r.files) / calEach
	tags := make([]c.TagID, people)
	confirm := func(p, from, to int) {
		files := r.files[p*calEach+from : p*calEach+to]
		if from == 0 {
			tags[p] = r.person(t, fmt.Sprintf("person %02d", p), files...)
			return
		}
		must(t, r.lib.SettleTags(tctx, 0, files, []c.TagDecision{{Tag: tags[p], State: c.TagConfirmed}}))
	}
	t.Logf("%s: %d people with %d photos, the last %d of each looked for", sfaceID, people, calEach, calHeld)
	from := 0
	for _, known := range calKnown {
		for p := range people {
			confirm(p, from, known)
		}
		from = known
		r.drain(t)
		must(t, cl.pass(tctx))
		must(t, cl.pass(tctx))
		r.mergeAll(t)
		calReport(t, r, tags, known)
	}
}

// calScores are the scores of one kind of pair: the rule's calibrated
// score of each picture's best face, whatever the floor of the evidence,
// and the merge's estimate (0 for a pair it does not name).
type calScores struct{ p, merged []float64 }

func (s *calScores) add(p, merged float64) {
	s.p, s.merged = append(s.p, p), append(s.merged, max(merged, 0))
}

// shareAt is how many of the values are at the bar or more, of a hundred.
func shareAt(values []float64, bar float64) float64 {
	n := 0
	for _, v := range values {
		n += count(v >= bar)
	}
	return 100 * float64(n) / float64(max(len(values), 1))
}

// at is the value at a hundredth of the sorted values.
func at(sorted []float64, hundredth int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[min(len(sorted)-1, len(sorted)*hundredth/100)]
}

// recounted is the estimate of each score were it counted at the trust
// under the cap; a score under the evidence's floor is not written, so it
// counts for nothing.
func recounted(p []float64, trust, limit float64) []float64 {
	out := make([]float64, len(p))
	for i, v := range p {
		if v >= classify.ExampleFloor {
			out[i] = min(limit, trust*v)
		}
	}
	return out
}

// bestScore is the rule's score of a picture's best face.
func bestScore(rule c.ClassifierRule, faces []c.ViewVector) float64 {
	best := 0.0
	for _, f := range faces {
		if f.View.Kind == c.ViewFace && len(f.Vec) == len(rule.Weights) {
			best = max(best, classify.Score(rule, f.Vec))
		}
	}
	return best
}

func calReport(t *testing.T, r *modelRig, tags []c.TagID, known int) {
	t.Helper()
	vecs, err := r.vecs.GetVectors(tctx, sfaceID, r.files)
	must(t, err)
	fitted, err := r.lib.ClassifierRules(tctx, sfaceID)
	must(t, err)
	rules := keyed(fitted, func(x c.ClassifierRule) c.TagID { return x.Tag })
	var own, others calScores
	for i, f := range r.files {
		if i%calEach < calEach-calHeld {
			continue
		}
		for p, tag := range tags {
			rule, ok := rules[tag]
			if !ok {
				continue
			}
			if p == i/calEach {
				own.add(bestScore(rule, vecs[f]), r.suggested(t, f, tag))
			} else {
				others.add(bestScore(rule, vecs[f]), r.suggested(t, f, tag))
			}
		}
	}
	kinds, bars := calRules(fitted), r.merge.Rules()
	for _, row := range []struct {
		what string
		s    calScores
	}{{"own photos", own}, {"others' photos", others}} {
		score, merged := slices.Sorted(slices.Values(row.s.p)), slices.Sorted(slices.Values(row.s.merged))
		alt := recounted(row.s.p, calTrust, calCap)
		t.Logf("%2d confirmed (%s) | %-14s | %4d pairs | rule's score 5th %.2f 25th %.2f 50th %.2f 75th %.2f 95th %.2f max %.2f | merged 5th %.2f 50th %.2f 95th %.2f max %.2f | now: Not sure+ %5.1f %%, suggested %5.1f %% | at %.2f under %.2f: Not sure+ %5.1f %%, suggested %5.1f %%",
			known, kinds, row.what, len(score), at(score, 5), at(score, 25), at(score, 50), at(score, 75), at(score, 95), at(score, 100),
			at(merged, 5), at(merged, 50), at(merged, 95), at(merged, 100),
			shareAt(merged, bars.Unsure), shareAt(merged, bars.Suggest), calTrust, calCap, shareAt(alt, bars.Unsure), shareAt(alt, bars.Suggest))
	}
	if len(fitted) == 0 {
		t.Errorf("with %d confirmed no tag has a rule", known)
	}
}

// calRules says how many of the rules are of each kind.
func calRules(rules []c.ClassifierRule) string {
	kinds := map[c.RuleKind]int{}
	for _, rule := range rules {
		kinds[rule.Kind]++
	}
	return fmt.Sprintf("%d centroid, %d linear", kinds[c.RuleCentroid], kinds[c.RuleLinear])
}

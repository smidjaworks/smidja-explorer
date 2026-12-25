package app

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The loose ends of phase 4 found by its integration (cmd/modelrig): the
// classifier tells the scheduler the conditions it wrote, a file whose
// photo condition turned to no loses the photo tagger's evidence then, and
// the census runs when the taggers' jobs run out.

// photoRig is a rig with the embedder and the photo tagger in their roles,
// the classifier wired as the shell wires it, and file 0 tagged as a photo.
func photoRig(t *testing.T) (*modelRig, *Classifier, c.TagID) {
	t.Helper()
	r := newModelRig(t, 3)
	ctx := tctx
	photo, err := r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	must(t, err)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.whens[joyID] = &models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}
	r.install(t, taggerInfo(joyID, 0.8), c.RoleTaggerImagePhoto)
	cl := NewClassifier(r.lib, r.vecs, nil)
	r.core.UseClassifier(cl)
	must(t, r.lib.PutConditionScores(ctx, photo, siglipID, map[c.FileID]float32{r.files[0]: 0.9, r.files[1]: 0.2, r.files[2]: 0.2}))
	r.describe.Kick()
	r.drain(t)
	if len(r.evidenceOf(t, r.files[0], joyID)) != 1 {
		t.Fatal("the photo was not tagged by the photo tagger")
	}
	return r, cl, photo
}

func TestTheClassifierKicksTheSchedulerWithTheConditionsItWrote(t *testing.T) {
	t.Parallel()
	r, cl, photo := photoRig(t)
	ctx := tctx
	drainWake(r.describe)
	must(t, cl.putConditions(ctx, siglipID, map[c.TagID]map[c.FileID]float32{photo: {r.files[1]: 0.95}}))
	select {
	case <-r.describe.Wake:
	default:
		t.Fatal("the scheduler was not woken by the new condition scores")
	}
	r.describe.mu.Lock()
	queued := append([]c.FileID(nil), r.describe.recheck...)
	r.describe.mu.Unlock()
	if len(queued) != 1 || queued[0] != r.files[1] {
		t.Errorf("files to look at again: %v", queued)
	}
	r.drain(t)
	if len(r.evidenceOf(t, r.files[1], joyID)) != 1 {
		t.Error("a file that turned to photo was not tagged after the kick")
	}
}

func TestAFileThatStopsBeingAPhotoLosesThePhotoTaggersEvidenceAtOnce(t *testing.T) {
	t.Parallel()
	r, cl, photo := photoRig(t)
	ctx := tctx
	r.mergeAll(t)
	must(t, cl.putConditions(ctx, siglipID, map[c.TagID]map[c.FileID]float32{photo: {r.files[0]: 0.1, r.files[2]: 0.1}}))
	must(t, r.describe.recheckConditions(ctx, r.roles.Registry().Running(c.KindImage)))
	if n := len(r.evidenceOf(t, r.files[0], joyID)); n != 0 {
		t.Errorf("the photo tagger's rows on a file no longer a photo: %d", n)
	}
	counts, err := r.lib.CountModelJobs(ctx, c.ProducerTagger, joyID)
	must(t, err)
	if counts.Pending != 0 || counts.Running != 0 {
		t.Errorf("a job was needed to remove the evidence: %+v", counts)
	}
	lost, err := r.lib.IsMergeDue(ctx, r.files[0])
	must(t, err)
	other, err := r.lib.IsMergeDue(ctx, r.files[2])
	must(t, err)
	if !lost || other {
		t.Errorf("due for the merge: the file that lost evidence %v, one that had none %v", lost, other)
	}
}

// failingEvidence is a library whose evidence cannot be read.
type failingEvidence struct{ c.Library }

func (failingEvidence) FilesWithEvidence(context.Context, string, string, []c.FileID) ([]c.FileID, error) {
	return nil, errors.New("the disk is gone")
}

// Files a failure left unhandled are kept with those that came in since,
// each once, and looked at again after a while, not at every turn.
func TestFilesWhoseConditionsCannotBeLookedAtAreKept(t *testing.T) {
	t.Parallel()
	r, cl, photo := photoRig(t)
	d, running := r.describe, r.roles.Registry().Running(c.KindImage)
	must(t, cl.putConditions(tctx, siglipID, map[c.TagID]map[c.FileID]float32{photo: {r.files[0]: 0.1}}))
	lib := d.lib
	d.lib = failingEvidence{lib}
	if err := d.recheckConditions(tctx, running); err == nil {
		t.Fatal("the failure was not returned")
	}
	d.ConditionsChanged([]c.FileID{r.files[0], r.files[2]})
	must(t, d.recheckConditions(tctx, running)) // held: the store is not asked again yet
	d.lib = lib
	d.mu.Lock()
	d.recheckAt = time.Time{}
	d.mu.Unlock()
	must(t, d.recheckConditions(tctx, running))
	if n := len(r.evidenceOf(t, r.files[0], joyID)); n != 0 {
		t.Errorf("the photo tagger's rows on a file no longer a photo: %d", n)
	}
	d.ConditionsChanged(r.files[:2])
	d.takeRecheck()
	d.ConditionsChanged(r.files[1:3])
	d.recheckLater(r.files[:2])
	if got := d.takeRecheck(); !slices.Equal(got, r.files[:3]) {
		t.Errorf("kept %v, want each once %v", got, r.files[:3])
	}
}

func TestTheCensusRunsWhenTheTaggersJobsRunOut(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 25)
	ctx := tctx
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	census := NewCensus(r.lib, r.roles.Registry)
	must(t, census.maybeRun(ctx))                               // the first run, for the taggers in their roles
	r.labelRows(t, pixaiID, r.files, []int32{4}, []uint16{900}) // new_thing on 25 files
	census.Tagged(len(r.files))
	must(t, census.maybeRun(ctx))
	r.mergeAll(t)
	if r.hasNewName(t, "new thing") {
		t.Fatal("the census ran before the jobs ran out or censusEvery files")
	}
	census.Drained()
	must(t, census.maybeRun(ctx))
	r.mergeAll(t)
	if !r.hasNewName(t, "new thing") {
		t.Error("a name on 25 files is not listed once the jobs ran out")
	}
	census.Drained()
	census.mu.Lock()
	due := census.due
	census.mu.Unlock()
	if due {
		t.Error("the census is due again with nothing tagged since")
	}
}

// drainWake empties the scheduler's wake channel.
func drainWake(d *Describe) {
	select {
	case <-d.Wake:
	default:
	}
}

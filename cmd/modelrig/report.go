package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/feature/modelmanager"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/merge"
	"reflib/internal/models"
	"reflib/internal/platform"
	"reflib/internal/vectors"
	"reflib/internal/vectors/sqlitevec"

	c "reflib/internal/contracts"
)

// The report: what the backlog wrote into the data folder, checked
// against what phase 4 promises (ADR 0047). Run it with
// the app stopped. Each check prints one line, "ok" or "FAIL".

// censusAt is the census's confidence from which a file counts for a key
// (internal/app/census.go).
const censusAt = 0.5

// rig is the data folder's stores and what the report reads them with.
type rig struct {
	lib    *sqlitelib.Library
	vecs   *sqlitevec.Store
	reg    *models.Registry
	files  []c.File          // the library's images
	unread map[c.FileID]bool // those the worker could not read: never probed, never described
	fails  int
}

func runReport(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	data := dataFlag(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *data == "" {
		return errors.New("-data is required")
	}
	r, closeAll, err := openRig(ctx, *data)
	if err != nil {
		return err
	}
	defer closeAll()
	for _, check := range []func(context.Context) error{
		r.embeddings, r.pixai, r.joytag, r.conditions, r.suggestions, r.census, r.similar, r.groups,
	} {
		if err := check(ctx); err != nil {
			return err
		}
	}
	if r.fails > 0 {
		return fmt.Errorf("%d checks failed", r.fails)
	}
	fmt.Println("modelrig: every check held")
	return nil
}

// openRig opens the data folder's library and vectors, and builds the
// registry of the models in their roles as the app does.
func openRig(ctx context.Context, data string) (*rig, func(), error) {
	lib, err := openLibrary(ctx, data)
	if err != nil {
		return nil, nil, err
	}
	vecs, err := sqlitevec.Open(ctx, filepath.Join(data, sqlitevec.FileName))
	if err != nil {
		_ = lib.Close()
		return nil, nil, err
	}
	closeAll := func() { _ = vecs.Close(); _ = lib.Close() }
	r := &rig{lib: lib, vecs: vecs}
	if err := r.load(ctx); err != nil {
		closeAll()
		return nil, nil, err
	}
	return r, closeAll, nil
}

// load builds the registry and reads the library's images.
func (r *rig) load(ctx context.Context) error {
	mgr, err := modelmanager.NewManager(r.lib, platform.New(), platform.NewFiles(), "", c.NewRun(time.Now()))
	if err != nil {
		return err
	}
	roles := app.NewModelRoles(r.lib, mgr.Reader(), app.WorkerRunners(nil))
	if err := roles.Rebuild(ctx); err != nil {
		return err
	}
	r.reg = roles.Registry()
	ids, err := r.lib.QueryIDs(ctx, c.Query{WholeLibrary: true, ShowHidden: true})
	if err != nil {
		return err
	}
	all, err := r.lib.Files(ctx, ids)
	if err != nil {
		return err
	}
	r.unread = map[c.FileID]bool{}
	for _, f := range all {
		if f.Kind != c.KindImage {
			continue
		}
		r.files = append(r.files, f)
		if !f.Probed {
			r.unread[f.ID] = true
			fmt.Printf("     %s could not be read\n", f.Name)
		}
	}
	fmt.Printf("modelrig: %d images in the library, %d unreadable\n", len(r.files), len(r.unread))
	return nil
}

// verdict prints one check's line.
func (r *rig) verdict(ok bool, format string, args ...any) {
	word := "ok  "
	if !ok {
		word = "FAIL"
		r.fails++
	}
	fmt.Printf("%s %s\n", word, fmt.Sprintf(format, args...))
}

func (r *rig) ids() []c.FileID {
	out := make([]c.FileID, len(r.files))
	for i, f := range r.files {
		out[i] = f.ID
	}
	return out
}

// roleModel is the model in a role.
func (r *rig) roleModel(role c.ModelRole) (c.ModelInfo, error) {
	for _, ro := range r.reg.Roles() {
		if ro.Name == role && !ro.Pending {
			return ro.Info(), nil
		}
	}
	return c.ModelInfo{}, fmt.Errorf("no model holds %s", role)
}

// jobCounts prints a model's describe jobs by state.
func (r *rig) jobCounts(ctx context.Context, info c.ModelInfo) (c.JobCounts, error) {
	n, err := r.lib.CountModelJobs(ctx, info.Producer, info.ID)
	if err == nil {
		fmt.Printf("     jobs of %s: %d pending, %d running, %d failed\n", info.ID, n.Pending, n.Running, n.Failed)
	}
	return n, err
}

// embeddings: every image has its marker and its vector, but those the
// worker could not read.
func (r *rig) embeddings(ctx context.Context) error {
	emb, err := r.roleModel(c.RoleEmbedderImage)
	if err != nil {
		return err
	}
	marked, err := markedSet(ctx, r.lib, emb.ID)
	if err != nil {
		return err
	}
	has, err := r.vecs.HasVectors(ctx, emb.ID, r.ids())
	if err != nil {
		return err
	}
	var missing, mismatch int
	for _, f := range r.files {
		if !marked[f.ID] && !r.unread[f.ID] {
			missing++
		}
		if marked[f.ID] != has[f.ID] {
			mismatch++
		}
	}
	jobs, err := r.jobCounts(ctx, emb)
	if err != nil {
		return err
	}
	r.verdict(mismatch == 0 && missing == 0 && jobs.Pending+jobs.Running+jobs.Failed == 0,
		"embeddings: %d of %d readable images have a marker and a vector; %d missing; %d marker and vector apart",
		len(marked), len(r.files)-len(r.unread), missing, mismatch)
	return nil
}

func markedSet(ctx context.Context, lib *sqlitelib.Library, model string) (map[c.FileID]bool, error) {
	out := map[c.FileID]bool{}
	after := c.FileID(0)
	for {
		page, err := lib.MarkedFiles(ctx, model, after, 1000)
		if err != nil || len(page) == 0 {
			return out, err
		}
		for _, f := range page {
			out[f] = true
		}
		after = page[len(page)-1]
	}
}

// evidenceKinds counts, per file, the kinds of one model's evidence.
func (r *rig) evidenceKinds(ctx context.Context, model string) (map[c.FileID][]c.EvidenceKind, error) {
	out := map[c.FileID][]c.EvidenceKind{}
	for _, f := range r.files {
		ev, err := r.lib.EvidenceFor(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		for _, e := range ev {
			if e.Model == model {
				out[f.ID] = append(out[f.ID], e.Kind)
			}
		}
	}
	return out, nil
}

// pixai: the tagger's evidence is label_scores on every image it read.
func (r *rig) pixai(ctx context.Context) error {
	tagger, err := r.roleModel(c.RoleTaggerImage)
	if err != nil {
		return err
	}
	kinds, err := r.evidenceKinds(ctx, tagger.ID)
	if err != nil {
		return err
	}
	other := 0
	for _, ks := range kinds {
		for _, k := range ks {
			if k != c.EvidenceLabelScores {
				other++
			}
		}
	}
	jobs, err := r.jobCounts(ctx, tagger)
	if err != nil {
		return err
	}
	r.verdict(other == 0 && len(kinds)+len(r.unread) == len(r.files) && jobs.Pending+jobs.Failed == 0,
		"%s: label_scores on %d of %d images, %d rows of another kind", tagger.ID, len(kinds), len(r.files), other)
	return nil
}

// photoMatching answers the photo tagger's condition for every image.
func (r *rig) photoMatching(ctx context.Context) (map[c.FileID]c.Matching, *models.When, error) {
	emb, err := r.roleModel(c.RoleEmbedderImage)
	if err != nil {
		return nil, nil, err
	}
	for _, ro := range r.reg.Roles() {
		if ro.Name != c.RoleTaggerImagePhoto || ro.When == nil {
			continue
		}
		cond := c.RoleCondition{TagType: ro.When.TagType, TagName: ro.When.TagName, Min: ro.When.Min, Model: emb.ID}
		m, err := r.lib.FilesMatching(ctx, r.ids(), ro.Name, cond)
		return m, ro.When, err
	}
	return nil, nil, errors.New("no photo tagger with a condition")
}

// joytag: the photo tagger read exactly the images its condition matches.
func (r *rig) joytag(ctx context.Context) error {
	photo, err := r.roleModel(c.RoleTaggerImagePhoto)
	if err != nil {
		return err
	}
	match, when, err := r.photoMatching(ctx)
	if err != nil {
		return err
	}
	kinds, err := r.evidenceKinds(ctx, photo.ID)
	if err != nil {
		return err
	}
	var yes, undecided, wrong, missing int
	for _, f := range r.files {
		switch match[f.ID] {
		case c.MatchYes:
			yes++
			if len(kinds[f.ID]) == 0 {
				missing++
			}
		case c.MatchUndecided:
			if !r.unread[f.ID] {
				undecided++
			}
		}
		if len(kinds[f.ID]) > 0 && match[f.ID] != c.MatchYes {
			wrong++
		}
	}
	if _, err := r.jobCounts(ctx, photo); err != nil {
		return err
	}
	r.verdict(wrong == 0 && missing == 0 && undecided == 0,
		"%s: %s %s at %.2f matches %d images; evidence on %d; %d without the condition, %d matching without evidence, %d undecided",
		photo.ID, when.TagType, when.TagName, when.Min, yes, len(kinds), wrong, missing, undecided)
	return nil
}

// conditions: the classifier wrote the photo score of every embedded
// image.
func (r *rig) conditions(ctx context.Context) error {
	emb, err := r.roleModel(c.RoleEmbedderImage)
	if err != nil {
		return err
	}
	tag, err := r.tagNamed(ctx, c.TagMedium, "photo")
	if err != nil {
		return err
	}
	scores, err := r.lib.ConditionScores(ctx, tag.ID, emb.ID, r.ids())
	if err != nil {
		return err
	}
	marked, err := markedSet(ctx, r.lib, emb.ID)
	if err != nil {
		return err
	}
	over := 0
	for _, s := range scores {
		if s >= 0.5 {
			over++
		}
	}
	r.verdict(len(scores) == len(marked), "condition scores: %d images scored for photo, %d embedded; %d at 0.5 or more",
		len(scores), len(marked), over)
	return nil
}

func (r *rig) tagNamed(ctx context.Context, t c.TagType, name string) (c.Tag, error) {
	tags, err := r.lib.Tags(ctx, t)
	if err != nil {
		return c.Tag{}, err
	}
	for _, tag := range tags {
		if strings.EqualFold(tag.Name, name) {
			return tag, nil
		}
	}
	return c.Tag{}, fmt.Errorf("no %s tag %q", t, name)
}

// suggestions: the merge suggested tags and wrote review items.
func (r *rig) suggestions(ctx context.Context) error {
	counts, err := r.lib.SuggestedCounts(ctx, c.NsfwAll)
	if err != nil {
		return err
	}
	total := 0
	for _, n := range counts {
		total += n
	}
	byKind := map[c.ReviewKind]int{}
	for _, k := range []c.ReviewKind{c.ReviewConflict, c.ReviewUnsure, c.ReviewUnresolved, c.ReviewNewTag} {
		items, err := r.lib.ReviewItems(ctx, k, 1_000_000)
		if err != nil {
			return err
		}
		byKind[k] = len(items)
	}
	r.verdict(total > 0 && byKind[c.ReviewUnsure]+byKind[c.ReviewUnresolved]+byKind[c.ReviewConflict] > 0,
		"merge: %d suggestions of %d tags; review items: %d unsure, %d unresolved, %d conflicts, %d new tags",
		total, len(counts), byKind[c.ReviewUnsure], byKind[c.ReviewUnresolved], byKind[c.ReviewConflict], byKind[c.ReviewNewTag])
	return nil
}

// census: no review item waits on a name below the gate, and the gate
// held names back.
func (r *rig) census(ctx context.Context) error {
	counts, err := r.countKeys(ctx)
	if err != nil {
		return err
	}
	items, err := r.lib.ReviewItems(ctx, c.ReviewUnresolved, 1_000_000)
	if err != nil {
		return err
	}
	listed := map[string]bool{}
	early := 0
	for _, it := range items {
		if c.CensusGated(it) {
			listed[it.Key] = true
			if counts[it.Key] < c.CensusMin {
				early++
			}
		}
	}
	rare, rareListed := 0, 0
	for k, n := range counts {
		if n < c.CensusMin {
			rare++
			if listed[k] {
				rareListed++
			}
		}
	}
	stored, err := r.lib.CensusCounts(ctx, slices.Collect(mapKeys(counts)))
	if err != nil {
		return err
	}
	r.verdict(early == 0 && rareListed == 0 && rare > 0 && len(stored) == len(counts),
		"census: %d names counted (%d stored), %d under %d files held back, %d names listed for review, %d listed under the gate",
		len(counts), len(stored), rare, c.CensusMin, len(listed), early)
	return nil
}

// countKeys counts the taggers' new names per file as the census does.
func (r *rig) countKeys(ctx context.Context) (map[string]int, error) {
	rules := merge.DefaultRules()
	for _, m := range app.MergeModels(r.reg) {
		if m.Producer == c.ProducerTagger {
			rules.Models = append(rules.Models, m)
		}
	}
	empty := merge.NewVocabulary(nil, nil, nil)
	counts := map[string]int{}
	after := c.FileID(0)
	for {
		rows, err := r.lib.EvidenceAfter(ctx, c.ProducerTagger, after, 500)
		if err != nil || len(rows) == 0 {
			return counts, err
		}
		for start := 0; start < len(rows); {
			end := start
			for end < len(rows) && rows[end].File == rows[start].File {
				end++
			}
			for _, cand := range merge.Candidates(rows[start:end], empty, rules) {
				if cand.Confidence >= censusAt {
					counts[cand.Key]++
				}
			}
			start = end
		}
		after = rows[len(rows)-1].File
	}
}

func mapKeys(m map[string]int) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// lookalikes is the service the UI calls, over the report's stores.
func (r *rig) lookalikes() *lookalikes.LookalikeService {
	core := app.NewCore(r.lib, platform.New(), platform.NewFiles(), c.NewRun(time.Now()))
	core.Vectors = r.vecs
	core.Held = vectors.NewLoader(r.vecs)
	return lookalikes.NewLookalikeService(lookalikes.NewLookalikes(core.Base))
}

// similar: find similar answers each photo-like image with its two near
// copies first.
func (r *rig) similar(ctx context.Context) error {
	svc := r.lookalikes()
	byName := map[string]c.FileID{}
	for _, f := range r.files {
		byName[f.Name] = f.ID
	}
	asked, found := 0, 0
	for i := range photoCount {
		base := fmt.Sprintf("photo_%02d", i)
		id, ok := byName[base+".jpg"]
		if !ok {
			continue
		}
		res, err := svc.FindSimilar(ctx, api.SimilarQuery{Files: []int64{int64(id)}, Limit: 5})
		if err != nil {
			return err
		}
		asked++
		if topTwo(res, base) {
			found++
		}
		if i < 3 {
			printSimilar(base, res)
		}
	}
	r.verdict(asked == photoCount && found == asked, "find similar: %d of %d images have their two near copies first", found, asked)
	return nil
}

// topTwo says whether the first two found are the image's near copies.
func topTwo(res api.SimilarResult, base string) bool {
	if len(res.Files) < 2 {
		return false
	}
	names := []string{res.Files[0].Name, res.Files[1].Name}
	slices.Sort(names)
	return names[0] == base+"_crop.jpg" && names[1] == base+"_small.jpg"
}

func printSimilar(base string, res api.SimilarResult) {
	parts := make([]string, len(res.Files))
	for i, f := range res.Files {
		parts[i] = fmt.Sprintf("%s %.3f", f.Name, res.Similarity[i])
	}
	fmt.Printf("     %s: %s\n", base, strings.Join(parts, ", "))
}

// groups: look-alike groups formed, among them the photo-like families.
func (r *rig) groups(ctx context.Context) error {
	svc := r.lookalikes()
	page, err := svc.LookalikeGroups(ctx, api.LookalikesLargest, 0, 1000)
	if err != nil {
		return err
	}
	groupOf := map[string]int64{}
	for _, g := range page.Groups {
		members, err := svc.LookalikeGroupFiles(g.ID)
		if err != nil {
			return err
		}
		files := make([]api.FileRow, len(members))
		for i, m := range members {
			files[i] = m.File
			groupOf[m.File.Name] = g.ID
		}
		printGroup(files)
	}
	together := 0
	for i := range photoCount {
		if familyTogether(groupOf, fmt.Sprintf("photo_%02d", i)) {
			together++
		}
	}
	r.verdict(page.Total > 0 && together == photoCount,
		"look-alike groups: %d at tau %.2f; %d of %d photo-like images in one group with their copies "+
			"(a copy the duplicates screen holds counts as its original)", page.Total, page.Tau, together, photoCount)
	return nil
}

// familyTogether says whether the members of an image's family that are
// in look-alike groups are all in one; a near duplicate of the image is in
// none, as its duplicates group counts as one file.
func familyTogether(groupOf map[string]int64, base string) bool {
	groups := map[int64]bool{}
	for _, name := range []string{base + ".jpg", base + "_small.jpg", base + "_crop.jpg"} {
		if g, ok := groupOf[name]; ok {
			groups[g] = true
		}
	}
	return len(groups) == 1
}

func printGroup(files []api.FileRow) {
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Name)
	}
	fmt.Printf("     group of %d: %s\n", len(files), strings.Join(names, ", "))
}

package app

import (
	"context"
	"slices"
	"time"

	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The lazy backlog's filler (ADR 0047 §17): at most describeKeep pending
// jobs per model, made from the files after the model's cursor that have
// no evidence of it and whose new-file claim has settled. A conditional
// role's files are asked once per read whether they match: a file that
// does not is passed over, one not decided yet waits for a later read.
// Such files stay due and fill whole pages, so a filler reads on through
// pages that gave no job (walkPages) instead of one a turn.

// fillPages is how many pages without a job a filler reads on through in
// one turn before the loop looks at its other work again.
const fillPages = 20

// walkPages has read take the next page until one gave a job, the end came
// or the work is held; with pages left after most of them, more than one,
// the loop goes on at once.
func (d *Describe) walkPages(ctx context.Context, most int, read func() (made int, end bool, err error)) error {
	for range most {
		made, end, err := read()
		if err != nil || end || made > 0 {
			return err
		}
		if ctx.Err() != nil || !d.mayRun() {
			return ctx.Err()
		}
	}
	if most > 1 {
		d.jobLoop.Kick()
	}
	return nil
}

// pagesOf is how many pages a model's filler may read on through now: one
// once it read on to the end within libraryAgain, since what is left due
// then does not match and need not be walked again at every look.
func (d *Describe) pagesOf(model string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	if at, ok := d.passed[model]; ok && time.Since(at) < libraryAgain {
		return 1
	}
	return fillPages
}

// fill tops up each running model's jobs.
func (d *Describe) fill(ctx context.Context, running []models.Role) error {
	cond := conditionModel(running)
	for _, role := range running {
		if err := d.fillOne(ctx, role, cond); err != nil {
			return err
		}
	}
	if err := d.fillFaceExamples(ctx, running, cond); err != nil {
		return err
	}
	if err := d.fillLeftovers(ctx, running); err != nil {
		return err
	}
	return d.fillMatches(ctx, running)
}

// conditionModel is the embedding model whose condition scores count: the
// active embedder's.
func conditionModel(running []models.Role) string {
	for _, role := range running {
		if role.Embedder != nil && !role.Pending && role.ReadsImages() {
			return role.Info().ID
		}
	}
	return ""
}

// fillOne tops up one model's jobs from its cursor; a read that comes
// back short has reached the end, and the cursor starts again from the
// first file at the next kick.
// A page is one read of the filler (fillPage).
func (d *Describe) fillOne(ctx context.Context, role models.Role, cond string) error {
	info := role.Info()
	if d.isCaught(info.ID) || (role.Embedder != nil && d.vectorsOf(info) == nil) || !d.backlogOf(role) {
		return nil
	}
	counts, err := d.lib.CountModelJobs(ctx, info.Producer, info.ID)
	if err != nil || counts.Pending >= describeKeep {
		return err
	}
	most := d.pagesOf(info.ID)
	return d.walkPages(ctx, most, func() (int, bool, error) {
		made, end, err := d.fillPage(ctx, role, cond)
		if err == nil && end && most > 1 {
			d.mu.Lock()
			d.passed[info.ID] = time.Now()
			d.mu.Unlock()
		}
		return made, end, err
	})
}

// fillPage makes the jobs of the next page of files due after the model's
// cursor: how many, and whether the page was the last.
func (d *Describe) fillPage(ctx context.Context, role models.Role, cond string) (made int, end bool, err error) {
	info := role.Info()
	after, err := d.cursor(ctx, info.ID)
	if err != nil {
		return 0, false, err
	}
	files, err := d.lib.DescribeDue(ctx, c.DescribeScan{
		Producer: info.Producer, Model: info.ID, Kinds: info.FileKinds, Exts: d.exts(),
		After: after, Limit: describeRead, Needs: needs(role),
	})
	if err != nil {
		return 0, false, err
	}
	next := c.FileID(0)
	if len(files) == describeRead {
		next = files[len(files)-1]
	} else {
		d.setCaught(info.ID)
	}
	if made, err = d.ensure(ctx, role, cond, files, c.PriorityBacklog); err != nil {
		return 0, false, err
	}
	return made, next == 0, d.setCursor(ctx, info.ID, next)
}

// ensure makes the jobs of the files for a role, and says how many: of
// those the worker decodes that match its condition when it has one.
func (d *Describe) ensure(ctx context.Context, role models.Role, cond string, files []c.FileID, priority c.Priority) (int, error) {
	files, err := d.decodable(ctx, files)
	if err != nil {
		return 0, err
	}
	files, err = d.matching(ctx, role, cond, files)
	if err != nil || len(files) == 0 {
		return 0, err
	}
	info := role.Info()
	jobs := conv.Map(files, func(f c.FileID) c.Job {
		return c.Job{File: f, Kind: c.JobDescribe, Producer: info.Producer, Model: info.ID, Priority: priority, Rank: role.Rank}
	})

	if err := d.lib.Ensure(ctx, jobs, false); err != nil {
		return 0, err
	}
	d.jobLoop.Kick()
	return len(jobs), nil
}

// decodable are the files of an extension the worker decodes: libvips
// reads a camera raw as its small preview or not at all, and a describe
// job would store that poor reading as the file's evidence. A file an
// extension makes the picture of waits until it has.
func (d *Describe) decodable(ctx context.Context, ids []c.FileID) ([]c.FileID, error) {
	if len(ids) == 0 {
		return ids, nil
	}
	files, err := d.lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	var out []c.FileID
	exts := d.exts()
	for _, f := range files {
		if slices.Contains(exts, c.FileExt(f.Name)) && (d.HasPicture == nil || d.HasPicture(f)) {
			out = append(out, f.ID)
		}
	}
	return out, nil
}

// matching are the files a role runs on: every one for a role without a
// condition; otherwise those the condition matches.
func (d *Describe) matching(ctx context.Context, role models.Role, cond string, files []c.FileID) ([]c.FileID, error) {
	if role.Recogniser != nil {
		return d.facesFound(ctx, files)
	}
	if role.When == nil || len(files) == 0 {
		return files, nil
	}
	answers, err := d.matches(ctx, role, cond, files)
	if err != nil {
		return nil, err
	}
	var out []c.FileID
	for _, f := range files {
		if answers[f] == c.MatchYes {
			out = append(out, f)
		}
	}
	return out, nil
}

// roleCondition is a role's When as the store checks it.
func roleCondition(w *models.When, model string) c.RoleCondition {
	return c.RoleCondition{TagType: w.TagType, TagName: w.TagName, Min: w.Min, Model: model}
}

// EnsureFiles gives files whose new-file claim just settled their jobs at
// once, at PriorityNew, outside the cursors: each model in a role that
// reads them and has no evidence of them yet (ADR 0047 §17), and the asks
// that hold them.
func (d *Describe) EnsureFiles(ctx context.Context, files []c.FileID) error {
	if err := d.claimedInAsks(ctx, files); err != nil {
		return err
	}
	running := d.running()
	if len(running) == 0 || len(files) == 0 {
		return nil
	}
	have, err := d.described(ctx, files)
	if err != nil {
		return err
	}
	if err := d.followNew(ctx, d.undescribed(files, have)); err != nil {
		return err
	}
	cond := conditionModel(running)
	for _, role := range running {
		info := role.Info()
		if !d.backlogOf(role) {
			continue
		}
		var due []c.FileID
		for _, f := range files {
			if !have[f][info.Producer+"\x00"+info.ID] {
				due = append(due, f)
			}
		}
		if _, err := d.ensure(ctx, role, cond, due, c.PriorityNew); err != nil {
			return err
		}
	}
	return nil
}

// undescribed are the files without a description of the model in use, by
// what each has evidence of: a file that came back to a followed folder
// with its description is not described again.
func (d *Describe) undescribed(files []c.FileID, have map[c.FileID]map[string]bool) []c.FileID {
	role, ok := d.roles().Captioner()
	if !ok {
		return files
	}
	key := c.ProducerCaptioner + "\x00" + role.Info().ID
	return slices.DeleteFunc(slices.Clone(files), func(f c.FileID) bool { return have[f][key] })
}

// described is, per file, the producers and models it has evidence of.
func (d *Describe) described(ctx context.Context, files []c.FileID) (map[c.FileID]map[string]bool, error) {
	out := map[c.FileID]map[string]bool{}
	for _, f := range files {
		ev, err := d.lib.EvidenceFor(ctx, f)
		if err != nil {
			return nil, err
		}
		out[f] = map[string]bool{}
		for _, e := range ev {
			out[f][e.Producer+"\x00"+e.Model] = true
		}
	}
	return out, nil
}

func (d *Describe) isCaught(model string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.caught[model]
}

func (d *Describe) setCaught(model string) {
	d.mu.Lock()
	d.caught[model] = true
	d.mu.Unlock()
}

// cursor is the last file the model's filler read, 0 for none.
// A cursor that does not read starts from the first file.
func (d *Describe) cursor(ctx context.Context, model string) (c.FileID, error) {
	return readSetting[c.FileID](ctx, d.lib, settingCursor+model)
}

func (d *Describe) setCursor(ctx context.Context, model string, id c.FileID) error {
	return writeSetting(ctx, d.lib, settingCursor+model, id)
}

// needs is the producer whose evidence a file must have before the role
// reads it: the text model reads the descriptions, the owner's too
// (DescribeScan.Needs).
func needs(role models.Role) string {
	switch {
	case role.ReadsDescriptions():
		return c.ProducerCaptioner
	case role.Recogniser != nil: // it reads the faces a detector found
		return c.ProducerFaceDetector
	}
	return ""
}

package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// Conditions that changed (ADR 0047 §3): the classifier tells the
// scheduler the files whose condition scores it wrote. The scheduler looks
// again at once instead of at its next poll: a file that now matches a
// conditional role gets its job, and one that no longer matches loses the
// role's evidence then, not only when a job of it comes up again, which a
// file already described never has.

// recheckChunk is how many files one look at the changed conditions takes.
const recheckChunk = 1000

// ConditionsChanged says the files' condition scores were written: the
// fillers look again, and the conditional roles' evidence on files that no
// longer match is deleted before the next batch.
func (d *Describe) ConditionsChanged(files []c.FileID) {
	if len(files) == 0 {
		return
	}
	d.mu.Lock()
	d.recheck = append(d.recheck, files...)
	d.mu.Unlock()
	d.Kick()
}

// takeRecheck takes the files whose conditions changed, at most
// recheckChunk.
func (d *Describe) takeRecheck() []c.FileID {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := min(len(d.recheck), recheckChunk)
	out := slices.Clone(d.recheck[:n])
	d.recheck = d.recheck[n:]
	return out
}

// recheckLater puts files a failure left unhandled back on the list, each
// once with those that came in meanwhile, and holds the list for
// backlogRetry: a turn that finds jobs is followed by the next at once.
func (d *Describe) recheckLater(files []c.FileID) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.recheck = conv.Distinct(slices.Concat(files, d.recheck))
	d.recheckAt = time.Now().Add(backlogRetry)
}

// recheckHeld says the list waits after a failure.
func (d *Describe) recheckHeld() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return time.Now().Before(d.recheckAt)
}

// recheckConditions deletes the conditional roles' evidence on the files
// whose conditions changed and no longer match, a chunk at a time. The
// files of a chunk that failed are looked at again later.
func (d *Describe) recheckConditions(ctx context.Context, running []models.Role) error {
	if d.recheckHeld() {
		return nil
	}
	cond := conditionModel(running)
	for files := d.takeRecheck(); len(files) > 0; files = d.takeRecheck() {
		if err := d.recheckFiles(ctx, running, cond, files); err != nil {
			d.recheckLater(files)
			return err
		}
	}
	return nil
}

// recheckFiles is recheckConditions for one chunk of files.
func (d *Describe) recheckFiles(ctx context.Context, running []models.Role, cond string, files []c.FileID) error {
	for _, role := range running {
		if role.When == nil {
			continue
		}
		if err := d.dropUnmatched(ctx, role, cond, files); err != nil {
			return err
		}
	}
	return nil
}

// dropUnmatched deletes the role's evidence on those of the files that
// hold it and no longer match its condition.
func (d *Describe) dropUnmatched(ctx context.Context, role models.Role, cond string, files []c.FileID) error {
	info := role.Info()
	have, err := d.lib.FilesWithEvidence(ctx, info.Producer, info.ID, files)
	if err != nil || len(have) == 0 {
		return err
	}
	answers, err := d.matches(ctx, role, cond, have)
	if err != nil {
		return err
	}
	for _, f := range have {
		if answers[f] != c.MatchNo {
			continue
		}
		if err := d.lib.DeleteEvidence(ctx, f, info.Producer, info.ID); err != nil && !errors.Is(err, c.ErrNoRow) {
			return err
		}
	}
	return nil
}

// RulesChanged looks again at files after a folder's rule of a role
// changed: the jobs of those that now match and have no evidence of the
// role's model are made (due), and the evidence of those that hold it and
// no longer match is deleted (dropped). A role without a model does
// nothing.
func (d *Describe) RulesChanged(ctx context.Context, name c.ModelRole, files []c.FileID) (due, dropped int, err error) {
	running := d.running()
	cond := conditionModel(running)
	for _, role := range running {
		if role.Name != name || role.When == nil || !d.backlogOf(role) {
			continue
		}
		for start := 0; start < len(files); start += recheckChunk {
			chunk := files[start:min(start+recheckChunk, len(files))]
			n, m, err := d.rematch(ctx, role, cond, chunk)
			if err != nil {
				return due, dropped, err
			}
			due, dropped = due+n, dropped+m
		}
	}
	d.jobLoop.Kick()
	return due, dropped, nil
}

// rematch is RulesChanged for one chunk of files and one role.
func (d *Describe) rematch(ctx context.Context, role models.Role, cond string, files []c.FileID) (made, dropped int, err error) {
	info := role.Info()
	have, err := d.lib.FilesWithEvidence(ctx, info.Producer, info.ID, files)
	if err != nil {
		return 0, 0, err
	}
	answers, err := d.matches(ctx, role, cond, files)
	if err != nil {
		return 0, 0, err
	}
	held := map[c.FileID]bool{}
	for _, f := range have {
		held[f] = true
	}
	var due []c.FileID
	for _, f := range files {
		switch {
		case answers[f] == c.MatchYes && !held[f]:
			due = append(due, f)
		case answers[f] == c.MatchNo && held[f]:
			if err := d.lib.DeleteEvidence(ctx, f, info.Producer, info.ID); err != nil && !errors.Is(err, c.ErrNoRow) {
				return 0, 0, err
			}
			dropped++
		}
	}
	_, err = d.ensure(ctx, role, cond, due, c.PriorityNew)
	return len(due), dropped, err
}

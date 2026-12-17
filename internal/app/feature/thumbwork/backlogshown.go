package thumbwork

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"

	c "reflib/internal/contracts"
)

// The screen makes what it shows before the backlog does (ADR 0026), and a
// folder of videos, read two at a time, keeps it ahead for minutes. Each
// thumbnail it makes ends the file's job at once and goes among the
// Processed files, so the Queue counts what is done as it is done.

// Shown ends the job of a file whose thumbnail the screen had made, and
// tells the work log of it. It is Thumbs.Shown.
func (b *Backlog) Shown(ctx context.Context, id c.FileID, version string, asked time.Time) {
	if err := b.shown(ctx, id, version, asked); err != nil && ctx.Err() == nil && !b.stop(err) {
		logger.Error("end the job of a thumbnail the screen made", "file", id, "err", err)
	}
}

func (b *Backlog) shown(ctx context.Context, id c.FileID, version string, asked time.Time) error {
	jobs, err := b.lib.JobsFor(ctx, c.JobThumbnail, []c.FileID{id})
	if err != nil {
		return err
	}
	if len(jobs) > 0 && jobs[0].State == c.JobRunning {
		return nil // taken: the backlog ends it, and tells of it
	}
	files, err := b.lib.Files(ctx, []c.FileID{id})
	if err != nil || len(files) == 0 {
		return err
	}
	path, err := b.lib.Path(ctx, id)
	if err != nil {
		return err
	}
	task := job.WorkTask{Lane: api.LaneThumbnail, Kind: string(c.JobThumbnail)}
	b.Work.Did(task, job.LaneFile(files[0], path), asked, job.Finished(0, 0))
	if len(jobs) == 0 || jobs[0].State != c.JobPending {
		return nil
	}
	if filled, err := b.thumbs.filled(ctx, files[0], version); err != nil || !filled {
		return err
	}
	err = b.lib.Complete(ctx, jobs[0].ID)
	if errors.Is(err, c.ErrNoRow) {
		return nil // the backlog took it meanwhile and ended it
	}
	if err == nil {
		b.count()
	}
	return err
}

// filled says the normal thumbnail of version, just stored, left nothing of
// what Fill makes of f: f is read, it and the settings did not change
// meanwhile, and it has no large thumbnail of another version.
func (t *Thumbs) filled(ctx context.Context, f c.File, version string) (bool, error) {
	if t.probes(f, c.ThumbNormal) || t.version(f) != version {
		return false, nil
	}
	large, ok, err := t.Store.StoredVersion(ctx, f.ID, c.ThumbLarge)
	return err == nil && (!ok || large == version), err
}

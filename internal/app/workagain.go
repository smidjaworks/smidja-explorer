package app

import (
	"context"
	"errors"

	"reflib/internal/api"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// Try again on a row of Processed files (board 95): the file's work goes
// back first in its line; a description is asked for as "Describe now"
// asks.

// errNoLane is a row whose model holds no role now.
var errNoLane = errors.New("the model of the work holds no role now")

// workAgain puts the file's work of the kind back in its line.
func (k *Core) workAgain(ctx context.Context, file int64, kind, model string) error {
	id := c.FileID(file)
	if kind == api.LaneThumbnail || kind == string(c.JobThumbnail) {
		job := c.Job{File: id, Kind: c.JobThumbnail, Priority: c.PrioritySelection}
		if err := k.Lib.Ensure(ctx, []c.Job{job}, true); err != nil {
			return err
		}
		if k.Backlog != nil {
			k.Backlog.Kick()
		}
		return nil
	}
	if k.Describe == nil {
		return errNoLane
	}
	return k.Describe.Again(ctx, id, c.JobKind(kind), model)
}

// Again puts a file's work of the kind for the model first in its line.
func (d *Describe) Again(ctx context.Context, file c.FileID, kind c.JobKind, model string) error {
	role, ok := d.roleOf(model)
	switch {
	case !ok:
		return errNoLane
	case kind == c.JobMatch || kind == c.JobResolve:
		return d.ensureTask(ctx, role, kind, []c.FileID{file}, c.PrioritySelection, "")
	case role.Captioner != nil:
		_, err := d.Now(ctx, []c.FileID{file})
		return err
	}
	info := role.Info()
	job := c.Job{File: file, Kind: c.JobDescribe, Producer: info.Producer, Model: info.ID, Priority: c.PrioritySelection, Rank: role.Rank}
	if err := d.lib.Ensure(ctx, []c.Job{job}, true); err != nil {
		return err
	}
	d.Kick()
	return nil
}

// roleOf is the role the model holds now.
func (d *Describe) roleOf(model string) (models.Role, bool) {
	for _, r := range d.roles().Roles() {
		if r.Info().ID == model {
			return r, true
		}
	}
	return models.Role{}, false
}

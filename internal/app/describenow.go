package app

import (
	"context"
	"errors"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// "Describe now" (board 83, 85): the pictures the owner picks go first in
// the description model's line, at the selection's priority; the line says
// how many of them are done until they all are. While a full-screen
// program or the battery holds the models, Go says so and the UI asks
// first; on yes the models run past those holds until the picked
// pictures are described.

// errNoCaptioner: no description model is in use.
var errNoCaptioner = errors.New("no description model is in use")

// picked are the files of "Describe now" not described yet, how many were
// picked since the set was last empty, and what to do once it empties.
type picked struct {
	files map[c.FileID]bool
	total int
	done  func() // nil does nothing
}

// Now puts the files first in the description model's line, and says how
// many it queued: the images the worker decodes.
func (d *Describe) Now(ctx context.Context, files []c.FileID) (int, error) {
	role, ok := d.roles().Captioner()
	if !ok {
		return 0, errNoCaptioner
	}
	files, err := d.decodable(ctx, files)
	if err != nil || len(files) == 0 {
		return 0, err
	}
	info := role.Info()
	jobs := conv.Map(files, func(f c.FileID) c.Job {
		return c.Job{File: f, Kind: c.JobDescribe, Producer: info.Producer, Model: info.ID, Priority: c.PrioritySelection, Rank: role.Rank}
	})
	if err := d.lib.Ensure(ctx, jobs, true); err != nil {
		return 0, err
	}
	d.pick(files)
	d.Kick()
	return len(files), nil
}

// pick adds files to the picked ones.
func (d *Describe) pick(files []c.FileID) {
	d.mu.Lock()
	if d.picked.files == nil {
		d.picked.files = map[c.FileID]bool{}
	}
	for _, f := range files {
		if !d.picked.files[f] {
			d.picked.files[f] = true
			d.picked.total++
		}
	}
	d.mu.Unlock()
	d.Jobs.Changed()
}

// WhenPicked has done called once the picked files are all described:
// the end of the run past the holds that "Describe now" asked for.
func (d *Describe) WhenPicked(done func()) {
	d.mu.Lock()
	empty := len(d.picked.files) == 0
	if !empty {
		d.picked.done = done
	}
	d.mu.Unlock()
	if empty {
		done()
	}
}

// unpick takes files off the picked ones: described, failed for good, or
// gone. When none is left, the count starts again and done is called.
func (d *Describe) unpick(files ...c.FileID) {
	d.mu.Lock()
	if len(d.picked.files) == 0 {
		d.mu.Unlock()
		return
	}
	for _, f := range files {
		delete(d.picked.files, f)
	}
	var done func()
	if len(d.picked.files) == 0 {
		done = d.picked.done
		d.picked = picked{}
	}
	d.mu.Unlock()
	d.Jobs.Changed()
	if done != nil {
		done()
	}
}

// pickedNow is the line's Now while picked files are left: how many were
// picked and how many of them are described.
func (d *Describe) pickedNow() (api.JobNow, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	left := len(d.picked.files)
	if left == 0 {
		return api.JobNow{}, false
	}
	return api.JobNow{Code: api.NowPicked, Count: d.picked.total, Done: d.picked.total - left}, true
}

// DescribeService is api.DescribeAPI.
type DescribeService struct{ core *Core }

var _ api.DescribeAPI = (*DescribeService)(nil)

func NewDescribeService(core *Core) *DescribeService { return &DescribeService{core: core} }

func errNoDescriptionModel() error {
	return fail(api.APIUnavailable, api.ReasonNoDescriptionModel, "No description model is in use", nil)
}

// Now puts the files first in the description model's line; while a
// full-screen program or the battery holds the models, it asks first, and
// with pastHolds runs the models past them until the files are described.
func (s *DescribeService) Now(files []int64, pastHolds bool) (api.DescribeNow, error) {
	k := s.core
	if k.Describe == nil {
		return api.DescribeNow{}, errNoDescriptionModel()
	}
	n, err := k.Describe.Now(context.Background(), conv.Typed[c.FileID](files))
	switch {
	case errors.Is(err, errNoCaptioner):
		return api.DescribeNow{}, errNoDescriptionModel()
	case err != nil:
		return api.DescribeNow{}, storeError(err, errNotBuilt())
	}
	out := api.DescribeNow{Queued: n}
	hold := k.heavyHeld()
	if n == 0 || (hold != api.ReasonGame && hold != api.ReasonBattery) {
		return out, nil
	}
	if !pastHolds {
		out.Ask = hold
		return out, nil
	}
	k.Governor.RunNowPastHolds()
	k.Describe.WhenPicked(k.Governor.EndRunNow)
	return out, nil
}

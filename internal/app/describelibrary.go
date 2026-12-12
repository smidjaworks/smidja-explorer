package app

import (
	"context"
	"errors"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The whole-library switch of the descriptions (board 97, ADR 0047 §17,
// 0059 §3): off at first, also for a library already being described, so
// the description model describes only what the owner asks for; on, its
// backlog describes every library picture, newest first, after the asks,
// and new pictures as they arrive. The other models' backlogs, and the
// text model's reading of every description written, do not change. Off,
// the description model's jobs below PriorityAsked, made by an earlier
// run or while the switch was on, are dropped: at the start, when it is
// switched off, and any such job a turn takes.

// settingDescribeAll keeps the switch; a library that never set it has it
// off.
const settingDescribeAll = "describe.library"

// loadDescribeAll reads the switch and the asks kept from the last run.
func (d *Describe) loadDescribeAll(ctx context.Context) {
	on, err := readSetting[bool](ctx, d.lib, settingDescribeAll)
	if err != nil {
		describeLog.Error("the whole-library switch", "err", err)
	}
	d.describeAll.Store(on)
	if err := d.loadAsks(ctx); err != nil {
		describeLog.Error("the asks kept", "err", err)
	}
	if err := d.dropUnasked(ctx); err != nil {
		describeLog.Error("the whole library's jobs", "err", err)
	}
}

// dropUnasked deletes, with the switch off, the description model's
// pending jobs nobody asked for: those below PriorityAsked.
func (d *Describe) dropUnasked(ctx context.Context) error {
	if d.describeAll.Load() {
		return nil
	}
	n, err := d.lib.CancelJobsBelow(ctx, c.JobDescribe, c.ProducerCaptioner, c.PriorityAsked)
	if n > 0 {
		describeLog.Info("the whole-library switch is off: descriptions nobody asked for taken out of the line", "n", n)
	}
	return err
}

// unasked are the jobs a turn took that run: with the switch off, the
// description model's nobody asked for are ended instead.
func (d *Describe) unasked(ctx context.Context, jobs []c.Job) []c.Job {
	if d.describeAll.Load() {
		return jobs
	}
	out := jobs[:0:0]
	for _, j := range jobs {
		if j.Kind == c.JobDescribe && j.Producer == c.ProducerCaptioner && j.Priority < c.PriorityAsked {
			if err := d.lib.Complete(ctx, j.ID); err != nil {
				describeLog.Error("a description nobody asked for", "err", err)
			}
			continue
		}
		out = append(out, j)
	}
	return out
}

// SetDescribeAll switches describing the whole library on or off.
func (d *Describe) SetDescribeAll(ctx context.Context, on bool) error {
	if err := writeSetting(ctx, d.lib, settingDescribeAll, on); err != nil {
		return err
	}
	d.describeAll.Store(on)
	if err := d.dropUnasked(ctx); err != nil {
		return err
	}
	d.Kick()
	d.Jobs.Changed()
	return nil
}

// backlogOf says the role's backlog runs: every role's but the
// description model's while the switch is off.
func (d *Describe) backlogOf(role models.Role) bool {
	return role.Captioner == nil || d.describeAll.Load()
}

// captionerNow is the description model's line: what was asked while
// asks are open, with the done and total of their pictures; the picked
// files of "Suggest tags" otherwise; idle with the switch off, "Nothing
// asked".
func (d *Describe) captionerNow(st *api.JobStatus) {
	if now, done, total, ok := d.askedNow(); ok {
		st.Now, st.Done, st.Total = now, done, total
		return
	}
	if now, ok := d.pickedNow(); ok {
		st.Now = now
	}
	if st.State == api.JobIdle && !d.describeAll.Load() {
		st.Reason = api.JobNotAsked
	}
}

// ---- the service ----

// resolveScope is the files of a scope and its name: the picked files;
// a library folder's images, with its subfolders when asked; or the
// images a tag is on, by the owner or confirmed, with its suggestions
// when asked. Files hidden now are left out: the owner asks for what is seen.
func (k *Core) resolveScope(ctx context.Context, scope api.DescribeScope) ([]c.FileID, string, error) {
	switch scope.Kind {
	case api.ScopeDir:
		d, err := k.Dir(ctx, scope.Dir)
		if err != nil {
			return nil, "", err
		}
		q := c.Query{Dirs: []c.DirID{d.ID}, Recursive: scope.Below, InLibrary: true, Kinds: []c.MediaKind{c.KindImage}, Nsfw: k.Nsfw()}
		files, err := k.Lib.QueryIDs(ctx, q)
		return files, d.Path, err
	case api.ScopeTag:
		states := []c.TagState{c.TagConfirmed}
		if scope.Suggested {
			states = append(states, c.TagSuggested)
		}
		q := c.Query{WholeLibrary: true, AnyTags: []c.TagID{c.TagID(scope.Tag)}, TagStates: states, Kinds: []c.MediaKind{c.KindImage}, Nsfw: k.Nsfw()}
		files, err := k.Lib.QueryIDs(ctx, q)
		return files, k.tagNameOf(ctx, c.TagID(scope.Tag)), err
	}
	files, err := k.ShownFiles(ctx, conv.Typed[c.FileID](scope.Files))
	return files, "", err
}

// Plan says what Ask would do with a scope.
func (s *DescribeService) Plan(scope api.DescribeScope) (api.DescribePlan, error) {
	ctx := context.Background()
	k := s.core
	if k.Describe == nil || k.captionerID() == "" {
		return api.DescribePlan{}, errNoDescriptionModel()
	}
	files, name, err := k.resolveScope(ctx, scope)
	if err != nil {
		return api.DescribePlan{}, storeError(err, errFileUnknown())
	}
	todo, already, err := k.Describe.toDescribe(ctx, k.captionerID(), files, scope.Again)
	if err != nil {
		return api.DescribePlan{}, storeError(err, errNotBuilt())
	}
	pictures := len(todo)
	if !scope.Again {
		pictures += already
	}
	return api.DescribePlan{Pictures: pictures, Described: already, Seconds: k.Describe.seconds(len(todo)), Name: name}, nil
}

// Ask asks for the scope's pictures to be described; while a full-screen
// program or the battery holds the models it asks first, as Now.
func (s *DescribeService) Ask(scope api.DescribeScope) (api.DescribeAsked, error) {
	ctx := context.Background()
	k := s.core
	if k.Describe == nil {
		return api.DescribeAsked{}, errNoDescriptionModel()
	}
	files, name, err := k.resolveScope(ctx, scope)
	if err != nil {
		return api.DescribeAsked{}, storeError(err, errFileUnknown())
	}
	out, err := k.Describe.AskOf(ctx, scope, name, files)
	if err != nil {
		return out, askError(err)
	}
	out.Ask = k.askPastHolds(out.Queued, scope.Kind == api.ScopeFiles, scope.PastHolds)
	return out, nil
}

// askError is an error of an ask as the UI words it.
func askError(err error) error {
	if errors.Is(err, errNoCaptioner) {
		return errNoDescriptionModel()
	}
	return storeError(err, errNotBuilt())
}

// askPastHolds is the hold to ask about before picked pictures run past
// it, "" for none; with pastHolds the models run past it until they are
// described.
func (k *Core) askPastHolds(queued int, picked, pastHolds bool) string {
	hold := k.heavyHeld()
	if queued == 0 || !picked || (hold != api.ReasonGame && hold != api.ReasonBattery) {
		return ""
	}
	if !pastHolds {
		return hold
	}
	k.Governor.RunNowPastHolds()
	k.Describe.WhenPicked(k.Governor.EndRunNow)
	return ""
}

// Asks are the asks, the first asked first.
func (s *DescribeService) Asks() ([]api.DescribeAsk, error) {
	if s.core.Describe == nil {
		return []api.DescribeAsk{}, nil
	}
	return s.core.Describe.AsksNow(), nil
}

// Cancel takes the ask's pictures not described yet out of the line.
func (s *DescribeService) Cancel(id int64) error {
	if s.core.Describe == nil {
		return errNoDescriptionModel()
	}
	ok, err := s.core.Describe.CancelAsk(context.Background(), id)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	if !ok {
		return fail(api.APINotFound, api.ReasonAskUnknown, "This ask is over", nil)
	}
	return nil
}

// Library is the whole-library switch, with what is described and what
// the rest would take.
func (s *DescribeService) Library() (api.DescribeLibrary, error) {
	k := s.core
	if k.Describe == nil {
		return api.DescribeLibrary{Reason: api.ReasonNoDescriptionModel}, nil
	}
	out := api.DescribeLibrary{On: k.Describe.describeAll.Load()}
	model := k.captionerID()
	if model == "" {
		out.Reason = api.ReasonNoDescriptionModel
		return out, nil
	}
	got, err := k.Lib.CountDescriptions(context.Background(), model, thumbwork.ProbedExts(), c.NsfwAll) // the work left, hidden files too
	if err != nil {
		return out, storeError(err, errNotBuilt())
	}
	out.Described, out.Images = got.Described, got.Images
	out.Seconds = k.Describe.seconds(max(got.Images-got.Described, 0))
	return out, nil
}

// SetLibrary switches describing the whole library on or off.
func (s *DescribeService) SetLibrary(on bool) error {
	if s.core.Describe == nil {
		return errNoDescriptionModel()
	}
	return storeError(s.core.Describe.SetDescribeAll(context.Background(), on), errNotBuilt())
}

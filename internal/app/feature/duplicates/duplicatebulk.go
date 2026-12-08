package duplicates

import (
	"context"
	"log"
	"strconv"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// Keep the suggested copy in all exact groups (board 173, H2): one
// question with the totals, one step of undo. Only exact groups take part,
// the copies being the same bytes; near groups need eyes. The groups are
// those the list shows for the query, so a folder or a find narrows them.
// In each, the copy the list suggests stays and takes the others' tags,
// notes and sources; the others that are open pairs of it go to the
// recycle bin. Copies the owner marked Keep stay.

// StepKeepSuggested is the action of the step of the copies moved by
// KeepSuggestedInExact. It turns as a removal.
const StepKeepSuggested = "duplicates.keep_suggested"

// bulkGroup is one exact group as the bulk action takes it: the copy kept,
// the copies that go and their size, and the copies marked Keep left.
type bulkGroup struct {
	kept  c.File
	group listedGroup
	going []c.File
	bytes int64
	left  int
}

// exactPlan is the exact groups of the query with what would go of each;
// a group with nothing to go is left out.
func (k *Duplicates) exactPlan(ctx context.Context, q api.DuplicateQuery) ([]bulkGroup, error) {
	q.Kind = api.DuplicatesExact
	groups, err := k.queryGroups(ctx, q)
	if err != nil {
		return nil, err
	}
	listed, err := k.listedGroups(ctx, groups)
	if err != nil {
		return nil, err
	}
	byID, err := k.filesOfGroups(ctx, groups)
	if err != nil {
		return nil, err
	}
	var out []bulkGroup
	for _, l := range listed {
		if b := bulkOf(l, byID); len(b.going) > 0 {
			out = append(out, b)
		}
	}
	return out, nil
}

// bulkOf is what goes of one group: every open pair of the copy to keep.
func bulkOf(l listedGroup, byID map[c.FileID]c.File) bulkGroup {
	out := bulkGroup{kept: byID[l.keep], group: l}
	for _, id := range l.group.Files {
		f, ok := byID[id]
		switch {
		case id == l.keep || !ok:
		case l.group.Open(l.keep, id):
			out.going = append(out.going, f)
			out.bytes += f.Size
		case l.group.KeptCopy(id):
			out.left++
		}
	}
	return out
}

// ExactBulk is what KeepSuggestedInExact would do for the query, for its
// question.
func (k *Duplicates) ExactBulk(ctx context.Context, q api.DuplicateQuery) (api.DuplicateBulk, error) {
	plan, err := k.exactPlan(ctx, q)
	if err != nil {
		return api.DuplicateBulk{}, apierr.Store(err, apierr.FileUnknown())
	}
	var out api.DuplicateBulk
	for _, b := range plan {
		out.Groups++
		out.Copies += len(b.going)
		out.Bytes += b.bytes
		out.Left += b.left
	}
	return out, nil
}

// KeepSuggestedInExact keeps the suggested copy in every exact group the
// query shows and sends the other copies to the recycle bin, one at a
// time, folding what each had into the copy kept; all in one step of
// undo. Refused while deleting is off.
func (k *Duplicates) KeepSuggestedInExact(q api.DuplicateQuery) (api.DuplicateBulkResult, error) {
	ctx := k.Owner(c.ByDelete)
	if !k.DeleteAllowed(ctx) {
		return api.DuplicateBulkResult{}, base.ErrDeleteOff()
	}
	plan, err := k.exactPlan(ctx, q)
	if err != nil {
		return api.DuplicateBulkResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	copies := 0
	for _, b := range plan {
		copies += len(b.going)
	}
	step, err := k.Lib.NewStep(ctx, base.StepOf(StepKeepSuggested, copies, "groups", strconv.Itoa(len(plan))))
	if err != nil {
		return api.DuplicateBulkResult{}, apierr.Store(err, apierr.NotBuilt())
	}
	return k.removeInBulk(ctx, step, plan), nil
}

// removeInBulk moves the copies of every group of the plan in the step,
// then records their paths once and says what changed.
func (k *Duplicates) removeInBulk(ctx context.Context, step c.StepID, plan []bulkGroup) api.DuplicateBulkResult {
	var out api.DuplicateBulkResult
	var changes []c.PathChange
	var folded []c.FileID
	at := time.Now()
	for _, b := range plan {
		rm := &removal{kept: b.kept, group: b.group.group, step: step, at: at}
		moved := k.removeGroup(ctx, rm, b, &out)
		if moved > 0 {
			out.Groups++
		}
		changes = append(changes, rm.changes...)
		if rm.folded {
			folded = append(folded, b.kept.ID)
		}
	}
	k.bulkRemoved(ctx, step, changes, folded)
	return out
}

// removeGroup sends the copies of one group that go to the recycle bin
// and counts them in out; it says how many went.
func (k *Duplicates) removeGroup(ctx context.Context, rm *removal, b bulkGroup, out *api.DuplicateBulkResult) int {
	moved := 0
	for _, f := range b.going {
		r := k.removeCopy(ctx, rm, f, int64(f.ID))
		if r.Recycled {
			moved++
			out.Recycled++
			out.Bytes += f.Size
		} else {
			out.Left++
		}
	}
	return moved
}

// bulkRemoved records the paths of the copies that went in the step, and
// says what changed: the tags of the copies kept and the sources.
func (k *Duplicates) bulkRemoved(ctx context.Context, step c.StepID, changes []c.PathChange, folded []c.FileID) {
	if len(changes) > 0 {
		if err := k.Lib.AddPaths(context.WithoutCancel(ctx), step, changes); err != nil {
			log.Printf("undo: the step of %s was not kept: %v", StepKeepSuggested, err)
		} else {
			k.MarkStep(ctx, step)
		}
	}
	k.Undo.Send()
	if len(folded) == 0 {
		return
	}
	for _, id := range folded {
		k.TagsChanged.Add(int64(id))
	}
	k.SourcesChanged.Reset()
	if k.Reread != nil {
		k.Reread(ctx, folded)
	}
}

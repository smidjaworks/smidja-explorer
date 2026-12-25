package app

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The never-send rules across a merge of tags (ADR 0028, Privacy): the
// rules name tags by ID, and a merge gives a tag's files, and its name as
// an other name, to the tag that stays. When a tag merged away is on the
// list, the tag that stays is put on it before the merge, so nothing the
// owner kept back can be sent in between or after. The rule of the tag
// merged away stays stored: an undo brings the tag back with it. The tag
// that stayed is left on the list then, since the owner may have put it
// there meanwhile; a merge done again puts it on again.

// The actions of the merges' steps.
const (
	stepMerge     = "tag.merge"
	stepKindMerge = "tag.kindMerge"
	stepMergeMany = "tag.mergeMany"
)

// The arguments of a merge's step: the tags merged away and the one that
// stays, by ID, for its redo; and the state whose label says that the one
// that stays is never sent from here on.
const (
	argMerged      = "mergedIDs"
	argKept        = "keptID"
	argState       = "state"
	stateNeverSent = "neverSent"
)

// keepUnsent puts the tag into on the never-send list when a tag of from is
// on it, and says whether it was not there before. The tag NSFW is passed
// over in from: it is never merged away.
func (k *Core) keepUnsent(ctx context.Context, from []c.TagID, into c.TagID) (bool, error) {
	rules, err := k.neverSendRules(ctx)
	if err != nil {
		return false, tagError(err)
	}
	nsfw, err := k.Lib.NsfwTag(ctx)
	if err != nil {
		return false, tagError(err)
	}
	listed := func(t c.TagID) bool { return slices.Contains(rules.Tags, t) }
	if listed(into) || !slices.ContainsFunc(from, func(t c.TagID) bool { return t != nsfw && listed(t) }) {
		return false, nil
	}
	return true, tagError(k.changeRules(ctx, func(r *neverSend) { r.addTag(into, into == nsfw) }))
}

// mergeTurned keeps the tag that stays unsent when a merge is done again:
// the owner may have taken it off the list while the merge was undone.
func (k *Core) mergeTurned(ctx context.Context, st c.Step, back bool) {
	into, err := strconv.ParseInt(st.Args[argKept], 10, 64)
	if back || err != nil {
		return
	}
	_, err = k.keepUnsent(ctx, splitIDs(st.Args[argMerged]), c.TagID(into))
	logError("redo: the never-send rules of a merge", err)
}

// joinedIDs are tags' IDs as a step's argument keeps them.
func joinedIDs(ids []c.TagID) string {
	return strings.Join(conv.Map(ids, func(id c.TagID) string { return strconv.FormatInt(int64(id), 10) }), ",")
}

// splitIDs reads joinedIDs; what is no number is left out.
func splitIDs(text string) []c.TagID {
	var out []c.TagID
	for part := range strings.SplitSeq(text, ",") {
		if id, err := strconv.ParseInt(part, 10, 64); err == nil {
			out = append(out, c.TagID(id))
		}
	}
	return out
}

package app

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/conv"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The never-send rules across a merge and a split of tags (ADR 0028,
// Privacy): the
// rules name tags by ID, and a merge gives a tag's files, and its name as
// an other name, to the tag that stays. When a tag merged away is on the
// list, the tag that stays is put on it before the merge, so nothing the
// owner kept back can be sent in between or after. The rule of the tag
// merged away stays stored: an undo brings the tag back with it. The tag
// that stayed is left on the list then, since the owner may have put it
// there meanwhile; a merge done again puts it on again, before it is done.
//
// The tag an other name of a tag on the list becomes by "This is a different
// tag" is put on it too, in the split's step, before any file has the tag;
// an undo leaves it there, and a redo puts it on again.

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

// keepUnsent puts the tag into on the never-send list when a tag of from,
// merged into it, is on it, and says whether it was not there before. The
// tag NSFW is passed over in from: it is never merged away.
func (k *Core) keepUnsent(ctx context.Context, from []c.TagID, into c.TagID) (bool, error) {
	nsfw, err := k.Lib.NsfwTag(ctx)
	if err != nil {
		return false, tagError(err)
	}
	return k.unsentToo(ctx, slices.DeleteFunc(slices.Clone(from), func(t c.TagID) bool { return t == nsfw }), into)
}

// unsentToo puts the tag into on the never-send list when a tag of from is
// on it, and says whether it was not there before.
func (k *Core) unsentToo(ctx context.Context, from []c.TagID, into c.TagID) (bool, error) {
	rules, err := k.neverSendRules(ctx)
	if err != nil || !newlyUnsent(rules, from, into) {
		return false, tagError(err)
	}
	nsfw, err := k.Lib.NsfwTag(ctx)
	if err != nil {
		return false, tagError(err)
	}
	return true, tagError(k.changeRules(ctx, func(r *neverSend) { r.addTag(into, into == nsfw) }))
}

// newlyUnsent says whether into is not on the list and a tag of from is.
func newlyUnsent(rules neverSend, from []c.TagID, into c.TagID) bool {
	listed := func(t c.TagID) bool { return slices.Contains(rules.Tags, t) }
	return !listed(into) && slices.ContainsFunc(from, listed)
}

// mergeAgain keeps the tag that stays unsent before a merge is done again:
// the owner may have taken it off the list while the merge was undone. A
// merge whose rule cannot be kept is not done again.
func (k *Core) mergeAgain(ctx context.Context, st c.Step) error {
	kept, ok := st.Args[argKept]
	if !ok {
		return nil // a step made before the rules were kept
	}
	into, err := strconv.ParseInt(kept, 10, 64)
	if err != nil {
		return err
	}
	_, err = k.keepUnsent(ctx, splitIDs(st.Args[argMerged]), c.TagID(into))
	return err
}

// splitUnsent says whether the tag a split makes, or finds, comes to be
// never sent by it: its step's line says so.
func (k *Core) splitUnsent(ctx context.Context, sp split) (bool, error) {
	rules, err := k.neverSendRules(ctx)
	if err != nil {
		return false, tagError(err)
	}
	into, err := k.tagOf(ctx, sp.kind, sp.name)
	return newlyUnsent(rules, []c.TagID{sp.from.ID}, into), err
}

// tagOf is the tag of a kind and name; 0 for none.
func (k *Core) tagOf(ctx context.Context, kind c.TagType, name string) (c.TagID, error) {
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return 0, err
	}
	for id, t := range vocab {
		if t.Type == kind && tagkey.Fold(t.Name) == tagkey.Fold(name) {
			return id, nil
		}
	}
	return 0, nil
}

// splitAgain keeps the tag of a split unsent around a redo of it: before
// it when the tag was there without the split, else after it, once the redo
// has made the tag again.
func (k *Core) splitAgain(ctx context.Context, st c.Step) error {
	from, _, ok := splitArgs(st)
	kind := st.Args[argSplitKind]
	if !ok || kind == "" {
		return nil // a step made before the rules were kept
	}
	into, err := k.tagOf(ctx, c.TagType(kind), st.Args["name"])
	if err != nil || into == 0 {
		return err
	}
	_, err = k.unsentToo(ctx, []c.TagID{from}, into)
	return err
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

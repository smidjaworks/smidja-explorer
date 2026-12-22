package folderimport

import (
	"context"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The files an import skips as already in the library folder, tagged with
// the import's tags (board 219): what the plan counts of it, and the
// tagging, in a step of its own or in the copy's.

// sameKey names a tag the import gives as the plan knows it: its row, or
// the kind and name of one it makes, or a subfolder's name still to answer.
type sameKey string

func idKey(id c.TagID) sameKey { return sameKey("id|" + strconv.FormatInt(int64(id), 10)) }

func newKey(kind, name string) sameKey { return sameKey("new|" + kind + "|" + tagkey.Fold(name)) }

// plannedKey is the key of a tag typed for every file.
func plannedKey(t api.PlannedTag) sameKey {
	if t.Tag != 0 {
		return idKey(c.TagID(t.Tag))
	}
	return newKey(t.Kind, t.Name)
}

// nameKeyOf is the key of the tag a subfolder's name becomes; false for
// Not a tag. A name still to answer is a tag no file has.
func nameKeyOf(n api.FolderName) (sameKey, bool) {
	switch n.Becomes {
	case api.BecomesNone:
		return "", false
	case api.BecomesTag, api.BecomesAlias:
		return idKey(c.TagID(n.Tag)), true
	case api.BecomesNew:
		return newKey(n.Kind, n.Name), true
	}
	return sameKey("ask|" + strconv.Itoa(n.Level) + "|" + tagkey.Fold(n.Name)), true
}

// keysOfSame are the tags a file already there would be given, each once:
// those for every file, then those of the folders it is in.
func (p *importPlan) keysOfSame(rel string) []sameKey {
	out := conv.Map(p.Tags, plannedKey)
	for i, name := range levelsOf(rel) {
		if at, ok := p.names[nameKey{i + 1, tagkey.Fold(name)}]; ok {
			if k, gives := nameKeyOf(p.Names[at]); gives {
				out = append(out, k)
			}
		}
	}
	return conv.Distinct(out)
}

// confirmedOf reads the confirmed tags of the files already there, as
// keys, by file.
func (k *Importing) confirmedOf(ctx context.Context, same []api.SameFile) (map[c.FileID]map[sameKey]bool, error) {
	ids := make([]c.FileID, len(same))
	for i, f := range same {
		ids[i] = c.FileID(f.ThereID)
	}
	tags, err := k.Lib.TagsOf(ctx, ids)
	if err != nil {
		return nil, apierr.Store(err, apierr.FolderUnknown())
	}
	out := make(map[c.FileID]map[sameKey]bool, len(tags))
	for id, list := range tags {
		has := make(map[sameKey]bool, len(list))
		for _, tag := range list {
			has[idKey(tag)] = true
		}
		out[id] = has
	}
	return out, nil
}

// countSame counts, for the preview, what the files already there would
// get: each file's tags, each tag's files, and the files that have every
// tag already (board 219).
func (k *Importing) countSame(ctx context.Context, p *importPlan) error {
	has, err := k.confirmedOf(ctx, p.Same)
	if err != nil {
		return err
	}
	gets := map[sameKey]int{}
	for i := range p.Same {
		f := &p.Same[i]
		for _, key := range p.keysOfSame(f.Path) {
			if !has[c.FileID(f.ThereID)][key] {
				f.Gets++
				gets[key]++
			}
		}
		if f.Gets == 0 {
			p.SameTagged++
		}
	}
	for i := range p.Tags {
		p.Tags[i].SameGets = gets[plannedKey(p.Tags[i])]
	}
	for i := range p.Names {
		if key, gives := nameKeyOf(p.Names[i]); gives {
			p.Names[i].SameGets = gets[key]
		}
	}
	return nil
}

// sameByTag is, for each tag the run gives, the files already there that
// do not have it confirmed yet.
func (k *Importing) sameByTag(ctx context.Context, run *folderRun, same []api.SameFile) (map[c.TagID][]c.FileID, error) {
	has, err := k.confirmedOf(ctx, same)
	if err != nil {
		return nil, err
	}
	byTag := map[c.TagID][]c.FileID{}
	for _, f := range same {
		id := c.FileID(f.ThereID)
		for _, tag := range conv.Distinct(run.tagsOf(f.Path)) {
			if !has[id][idKey(tag)] {
				byTag[tag] = append(byTag[tag], id)
			}
		}
	}
	return byTag, nil
}

// tagSame confirms the run's tags on the files already there, as part of
// step.
func (k *Importing) tagSame(ctx context.Context, step c.StepID, run *folderRun, same []api.SameFile) error {
	byTag, err := k.sameByTag(ctx, run, same)
	if err != nil {
		return err
	}
	for tag, ids := range byTag {
		if err := k.Lib.SetState(ctx, step, ids, tag, c.TagConfirmed); err != nil {
			return apierr.Store(err, apierr.TagUnknown())
		}
		k.TagsChanged.Add(conv.Plain(ids)...)
	}
	return nil
}

// tagSameStep tags the files already there as a step of undo of its own,
// named as "Add the tags to these too" is (Q5).
func (k *Importing) tagSameStep(ctx context.Context, run *folderRun, same []api.SameFile) error {
	info := base.StepOf("import.tagSkipped", len(same), "from", run.plan.FromName, "count", strconv.Itoa(len(same)))
	return k.InStep(ctx, info, func(step c.StepID) error { return k.tagSame(ctx, step, run, same) })
}

// sameTaggedInStep tags the files a copy skipped in the copy's own step,
// when Start was asked to, so one undo takes back both (board 219, D2);
// it says whether it did.
func (k *Importing) sameTaggedInStep(ctx context.Context, step c.StepID) bool {
	x := &k.imports
	x.mu.Lock()
	run := x.run
	x.mu.Unlock()
	if run == nil || !run.tagSame || len(run.plan.Same) == 0 {
		return false
	}
	if err := k.tagSame(context.WithoutCancel(ctx), step, run, run.plan.Same); err != nil {
		logger.Error("tagging the files already there", "err", err)
		return false
	}
	return true
}

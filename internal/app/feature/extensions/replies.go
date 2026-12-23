package extensions

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// A command's replies (step 3.2; profiles/explorer.md §5.2, §5.4): each
// call's tags and claims written as it answers, checked first: tags.add
// for add, tags.remove for remove, sources.claim for claims, else refused
// as denied; a ref the call did not give, or gave only as held back,
// refused, and one that may no longer be given (mayWrite); a name the
// library lacks refused, unless the manifest declares it, when it is made
// with its kind on first use; a tag never sent refused as one the library
// lacks, as for the assistants. Only the files a tag changes are written
// and counted; a write the store failed is refused as failed. All the run's writes are one step of undo named
// after the extension and the command; the store's writes mark the
// counts' areas (ADR 0051). The last call's toast, open and view are
// kept. Never a file operation.

// stepAction is the action of a run's step of undo; its label names the
// extension and the command (args extension, command).
const stepAction = "extension.command"

// replyWriter writes what the replies of one extension say, at one hook
// point: a command's run, an action's press or a run of source.find has its
// own. It goes by what the extension is allowed (caller, read again before
// each reply's writes) and holds what was written, in one step of undo, and
// what was refused.
type replyWriter struct {
	caller
	hook    string // the hook point that answers: files.command, action or source.find
	call    string // the ID of the call whose reply is written
	label   string // the command's or the action's, in English: the step's name
	planned int    // how many files the step is about
	step    c.StepID
	names   map[string][]c.Tag // the library's tags by name and other name, read once
	never   map[c.TagID]bool   // the tags never sent, read again for each reply
	made    []string
	added   int
	removed int
	files   map[c.FileID]bool // those whose tags changed
	claims  int
	refused []api.ExtensionRefusal
	reread  []c.FileID // the files whose claims were kept, read again at the end (claims.go)
}

// writerFor writes the replies of e at hook, given what e's grant and
// folders let it now.
func writerFor(e c.Extension, m extensions.Manifest, hook string) *replyWriter {
	w := &replyWriter{caller: caller{m: m, preview: hook == extensions.HookSourceFind}, hook: hook, files: map[c.FileID]bool{}, refused: []api.ExtensionRefusal{}}
	w.goBy(e)
	return w
}

// answer takes in call i's reply: its tags and claims written, the last
// call's toast, open and view kept. They go by what the extension is
// allowed once the answer came (mayWrite). The writes are the extension's, in
// that call (base.AsExtension), so the loop guard of the events never
// sends them back to it.
func (x *Extensions) answer(r *commandRun, i int, a answered) {
	rep := a.rep
	if i == len(r.batches)-1 {
		r.last = rep
	}
	var given []c.FileID
	for _, f := range a.given {
		r.named = append(r.named, c.FileID(f.Ref))
		if !f.Held {
			given = append(given, c.FileID(f.Ref))
		}
	}
	r.gave = append(r.gave, given...)
	if rep.Tags == nil && len(rep.Claims) == 0 {
		return
	}
	ctx := base.AsExtension(context.WithoutCancel(r.ctx), r.ext.ID, a.call) // a write is never half made
	r.call = a.call
	x.writing.RLock()
	defer x.writing.RUnlock()
	refs := x.mayWrite(ctx, r.replyWriter, given)
	x.writeReply(ctx, r.replyWriter, refs, rep.Tags, rep.Claims)
}

// writeReply writes a reply's tags and claims, each of a file of given.
func (x *Extensions) writeReply(ctx context.Context, w *replyWriter, given map[c.FileID]bool, tags *extensions.TagWrite, claims []extensions.RefClaims) {
	if tags != nil {
		x.writePairs(ctx, w, given, tags.Add, extensions.PermTagsAdd)
		x.writePairs(ctx, w, given, tags.Remove, extensions.PermTagsRemove)
	}
	x.keepClaims(ctx, w, given, claims)
}

// writePairs writes the pairs of add (extensions.PermTagsAdd) or remove;
// the files of a write that failed are refused, not lost.
func (x *Extensions) writePairs(ctx context.Context, w *replyWriter, given map[c.FileID]bool, pairs []extensions.TagPairs, perm string) {
	if len(pairs) == 0 {
		return
	}
	if !extensions.Allowed(w.grant, perm) {
		x.denied(w, perm)
		return
	}
	for _, p := range pairs {
		files := w.onlyGiven(given, p.Refs)
		if len(files) == 0 {
			continue
		}
		for _, name := range conv.Distinct(p.Names) {
			if err := x.writeTag(ctx, w, files, name, perm == extensions.PermTagsAdd); err != nil {
				logger.Error("write an extension's tag", "extension", w.ext.ID, "tag", name, "err", err)
				w.refuseCount(api.RefusedFailed, len(files))
			}
		}
	}
}

// writeTag puts the tag of name on files, or takes it off; an error is
// the store's, a name refused is none.
func (x *Extensions) writeTag(ctx context.Context, w *replyWriter, files []c.FileID, name string, add bool) error {
	tag, ok, err := x.tagFor(ctx, w, name, add)
	if err != nil || !ok {
		return err
	}
	return x.put(ctx, w, files, tag, add)
}

// onlyGiven are the refs the call gave; the others are refused.
func (w *replyWriter) onlyGiven(given map[c.FileID]bool, refs []int64) []c.FileID {
	var out []c.FileID
	left := 0
	for _, ref := range conv.Distinct(refs) {
		if given[c.FileID(ref)] {
			out = append(out, c.FileID(ref))
		} else {
			left++
		}
	}
	if left > 0 {
		w.refuseCount(api.RefusedNotGiven, left)
	}
	return out
}

// denied refuses a write whose permission is not granted, and logs it.
func (x *Extensions) denied(w *replyWriter, perm string) {
	if !slices.ContainsFunc(w.refused, func(f api.ExtensionRefusal) bool { return f.Permission == perm }) {
		w.refused = append(w.refused, api.ExtensionRefusal{Why: api.RefusedDenied, Permission: perm, Names: []string{}})
	}
	logger.Warn("an extension's reply wrote what it was not granted", "extension", w.ext.ID, "permission", perm)
	x.logCall(Call{At: x.now(), Extension: w.ext.ID, Hook: w.hook, ID: w.call, Result: string(extensions.CodeDenied)})
}

// refuseCount counts n refused for why.
func (w *replyWriter) refuseCount(why string, n int) {
	for i := range w.refused {
		if w.refused[i].Why == why {
			w.refused[i].Count += n
			return
		}
	}
	w.refused = append(w.refused, api.ExtensionRefusal{Why: why, Count: n, Names: []string{}})
}

// refuseName notes a name refused for why, once.
func (w *replyWriter) refuseName(why, name string) {
	for i := range w.refused {
		if w.refused[i].Why == why {
			if !slices.Contains(w.refused[i].Names, name) {
				w.refused[i].Names = append(w.refused[i].Names, name)
			}
			return
		}
	}
	w.refused = append(w.refused, api.ExtensionRefusal{Why: why, Names: []string{name}})
}

// tagFor is the one tag a name means; under add, a name the library lacks
// that the manifest declares is made with its kind. Any other is refused,
// false. A tag never sent is none the extension can name: its name is
// refused as unknown, declared or not, and does not make another tag's
// name ambiguous.
func (x *Extensions) tagFor(ctx context.Context, w *replyWriter, name string, add bool) (c.TagID, bool, error) {
	if err := x.readTags(ctx, w); err != nil {
		return 0, false, err
	}
	key := tagkey.Alias(name)
	known := w.names[key]
	found := slices.DeleteFunc(slices.Clone(known), func(t c.Tag) bool { return w.never[t.ID] })
	switch {
	case len(found) == 1:
		return found[0].ID, true, nil
	case len(found) > 1:
		w.refuseName(api.RefusedAmbiguous, name)
		return 0, false, nil
	}
	declared, ok := declaredTag(w.m, key)
	if !add || !ok || len(known) > 0 {
		w.refuseName(api.RefusedUnknownTag, name)
		return 0, false, nil
	}
	id, err := x.makeTag(ctx, w, declared)
	return id, err == nil, err
}

// readTags reads the library's tags once for w, and the tags never sent
// once for each reply.
func (x *Extensions) readTags(ctx context.Context, w *replyWriter) error {
	if w.names == nil {
		names, err := x.tagNames(ctx)
		if err != nil {
			return err
		}
		w.names = names
	}
	if w.never == nil {
		_, never, err := x.heldBack(ctx, nil)
		if err != nil {
			return err
		}
		w.never = map[c.TagID]bool{} // read, though none may be
		maps.Copy(w.never, never)
	}
	return nil
}

// declaredTag is the tag the manifest declares by key.
func declaredTag(m extensions.Manifest, key string) (extensions.DeclaredTag, bool) {
	i := slices.IndexFunc(m.Tags, func(t extensions.DeclaredTag) bool { return tagkey.Alias(t.Name) == key })
	if i < 0 {
		return extensions.DeclaredTag{}, false
	}
	return m.Tags[i], true
}

// makeTag makes a declared tag in the run's step, so its undo takes it
// away again.
func (x *Extensions) makeTag(ctx context.Context, w *replyWriter, t extensions.DeclaredTag) (c.TagID, error) {
	step, err := x.stepOf(ctx, w)
	if err != nil {
		return 0, err
	}
	tag := c.Tag{Type: c.TagType(cmp.Or(t.Kind, string(c.TagGeneral))), Name: t.Name}
	id, err := x.store.PutTag(ctx, step, tag)
	if err != nil {
		return 0, err
	}
	tag.ID = id
	w.names[tagkey.Alias(t.Name)] = []c.Tag{tag}
	w.made = append(w.made, t.Name)
	return id, nil
}

// tagNames are the library's tags by name and other name, as a reply's
// names are matched.
func (x *Extensions) tagNames(ctx context.Context) (map[string][]c.Tag, error) {
	tags, err := x.store.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	aliases, err := x.store.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	byID := conv.Keyed(tags, func(t c.Tag) c.TagID { return t.ID })
	names := map[string][]c.Tag{}
	add := func(key string, t c.Tag) {
		if !slices.ContainsFunc(names[key], func(o c.Tag) bool { return o.ID == t.ID }) {
			names[key] = append(names[key], t)
		}
	}
	for _, t := range tags {
		add(tagkey.Alias(t.Name), t)
	}
	for _, a := range aliases {
		if t, ok := byID[a.Tag]; ok {
			add(a.Text, t)
		}
	}
	return names, nil
}

// stepOf is the run's one step of undo, made at its first write.
func (x *Extensions) stepOf(ctx context.Context, w *replyWriter) (c.StepID, error) {
	if w.step != 0 {
		return w.step, nil
	}
	info := base.StepOf(stepAction, w.planned, "extension", english(w.m.Name), "command", w.label, "id", w.ext.ID)
	step, err := x.store.NewStep(ctx, info)
	if err != nil {
		return 0, err
	}
	w.step = step
	return step, nil
}

// put puts a tag on those of files without it, confirmed, or takes it off
// those with it, in the run's step; none left, nothing is written.
func (x *Extensions) put(ctx context.Context, w *replyWriter, files []c.FileID, tag c.TagID, add bool) error {
	has, err := x.store.TagsOf(ctx, files)
	if err != nil {
		return err
	}
	files = slices.DeleteFunc(slices.Clone(files), func(f c.FileID) bool { return slices.Contains(has[f], tag) == add })
	if len(files) == 0 {
		return nil
	}
	step, err := x.stepOf(ctx, w)
	if err != nil {
		return err
	}
	if add {
		err = x.store.SetState(ctx, step, files, tag, c.TagConfirmed)
	} else {
		err = x.store.TakeOff(ctx, step, files, tag)
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		w.files[f] = true
	}
	if add {
		w.added += len(files)
	} else {
		w.removed += len(files)
	}
	return nil
}

// keepClaims keeps a reply's claims as the extension's results
// (keepResult), each of a file the call gave, with sources.claim; a file
// with a claim kept is counted.
func (x *Extensions) keepClaims(ctx context.Context, w *replyWriter, given map[c.FileID]bool, claims []extensions.RefClaims) {
	if len(claims) == 0 {
		return
	}
	if !extensions.Allowed(w.grant, extensions.PermClaim) {
		x.denied(w, extensions.PermClaim)
		return
	}
	for _, rc := range claims {
		if len(w.onlyGiven(given, []int64{rc.Ref})) == 0 {
			continue
		}
		n, err := x.keepResult(ctx, w, c.FileID(rc.Ref), extensions.SourceFindReply{Claims: rc.Claims})
		if err != nil {
			logger.Error("keep an extension's claims", "extension", w.ext.ID, "file", rc.Ref, "err", err)
			w.refuseCount(api.RefusedFailed, 1)
			continue
		}
		if n > 0 {
			w.claims++
		}
	}
}

// closeWrite ends w's writes: the UI told of the tags changed and
// of the new step.
func (x *Extensions) closeWrite(w *replyWriter) {
	if w.step == 0 {
		return
	}
	files := make([]int64, 0, len(w.files))
	for f := range w.files {
		files = append(files, int64(f))
	}
	slices.Sort(files)
	x.b.TagsChanged.Add(files...)
	x.b.Undo.Send()
}

// written is what w wrote, for the UI.
func (w *replyWriter) written() api.ExtensionWritten {
	return api.ExtensionWritten{
		Added: w.added, Removed: w.removed, Files: len(w.files), Made: conv.NotNil(w.made), Claims: w.claims, Step: int64(w.step),
	}
}

package extensions

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// A command's replies (step 3.2; profiles/explorer.md §5.2, §5.4): each
// call's tags and claims written as it answers, checked first: tags.add
// for add, tags.remove for remove, sources.claim for claims, else refused
// as denied; a ref the call did not give refused; a name the library
// lacks refused, unless the manifest declares it, when it is made with its
// kind on first use. All the run's writes are one step of undo named
// after the extension and the command; the store's writes mark the
// counts' areas (ADR 0051). The last call's toast, open and view are
// kept. Never a file operation.

// The permissions of a reply's writes.
const (
	permTagsAdd    = "tags.add"
	permTagsRemove = "tags.remove"
)

// ProducerExtension is the sent list's producer of what an extension was
// given; the host is the extension's id.
const ProducerExtension = "extension"

// stepAction is the action of a run's step of undo; its label names the
// extension and the command (args extension, command).
const stepAction = "extension.command"

// runWrite is what a run's replies wrote, in its one step of undo.
type runWrite struct {
	step    c.StepID
	names   map[string][]c.Tag // the library's tags by name and other name, read once a run
	made    []string
	added   int
	removed int
	files   map[c.FileID]bool
	claims  int
	refused []api.ExtensionRefusal
}

// writeOf is the run's writes, made the first time.
func (r *commandRun) writeOf() *runWrite {
	if r.write == nil {
		r.write = &runWrite{files: map[c.FileID]bool{}}
	}
	return r.write
}

// answer takes in call i's reply: its tags and claims written, the last
// call's toast, open and view kept. The writes are the extension's, in
// that call (base.AsExtension), so the loop guard of the events never
// sends them back to it.
func (x *Extensions) answer(r *commandRun, i int, a answered) {
	rep := a.rep
	if i == len(r.batches)-1 {
		r.last = rep
	}
	refs := conv.Set(conv.Map(a.given, func(f extensions.GivenFile) c.FileID { return c.FileID(f.Ref) }))
	ctx := base.AsExtension(context.WithoutCancel(r.ctx), r.ext.ID, a.call) // a write is never half made
	if rep.Tags != nil {
		x.writePairs(ctx, r, refs, rep.Tags.Add, permTagsAdd)
		x.writePairs(ctx, r, refs, rep.Tags.Remove, permTagsRemove)
	}
	x.keepClaims(ctx, r, refs, rep.Claims)
}

// writePairs writes the pairs of add (permTagsAdd) or remove.
func (x *Extensions) writePairs(ctx context.Context, r *commandRun, given map[c.FileID]bool, pairs []extensions.TagPairs, perm string) {
	if len(pairs) == 0 {
		return
	}
	if !extensions.Allowed(r.grant, perm) {
		x.denied(r, perm)
		return
	}
	for _, p := range pairs {
		files := r.onlyGiven(given, p.Refs)
		if len(files) == 0 {
			continue
		}
		for _, name := range firstOfEach(p.Names) {
			if tag, ok := x.tagFor(ctx, r, name, perm == permTagsAdd); ok {
				x.put(ctx, r, files, tag, perm == permTagsAdd)
			}
		}
	}
}

// onlyGiven are the refs the call gave; the others are refused.
func (r *commandRun) onlyGiven(given map[c.FileID]bool, refs []int64) []c.FileID {
	var out []c.FileID
	left := 0
	for _, ref := range firstOfEach(refs) {
		if given[c.FileID(ref)] {
			out = append(out, c.FileID(ref))
		} else {
			left++
		}
	}
	if left > 0 {
		r.writeOf().refuseCount(api.RefusedNotGiven, left)
	}
	return out
}

// denied refuses a write whose permission is not granted, and logs it.
func (x *Extensions) denied(r *commandRun, perm string) {
	w := r.writeOf()
	if !slices.ContainsFunc(w.refused, func(f api.ExtensionRefusal) bool { return f.Permission == perm }) {
		w.refused = append(w.refused, api.ExtensionRefusal{Why: api.RefusedDenied, Permission: perm, Names: []string{}})
	}
	logger.Warn("an extension's reply wrote what it was not granted", "extension", r.ext.ID, "permission", perm)
	x.logCall(Call{At: x.now(), Extension: r.ext.ID, Hook: call.HookFilesCommand, ID: r.id, Result: string(extensions.CodeDenied)})
}

// refuseCount counts n refused for why.
func (w *runWrite) refuseCount(why string, n int) {
	for i := range w.refused {
		if w.refused[i].Why == why {
			w.refused[i].Count += n
			return
		}
	}
	w.refused = append(w.refused, api.ExtensionRefusal{Why: why, Count: n, Names: []string{}})
}

// refuseName notes a name refused for why, once.
func (w *runWrite) refuseName(why, name string) {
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
// that the manifest declares is made with its kind. Any other is refused.
func (x *Extensions) tagFor(ctx context.Context, r *commandRun, name string, add bool) (c.TagID, bool) {
	w := r.writeOf()
	if err := x.readNames(ctx, w); err != nil {
		logger.Error("read the tags for an extension's reply", "extension", r.ext.ID, "err", err)
		return 0, false
	}
	key := tagkey.Alias(name)
	switch found := w.names[key]; {
	case len(found) == 1:
		return found[0].ID, true
	case len(found) > 1:
		w.refuseName(api.RefusedAmbiguous, name)
		return 0, false
	}
	declared, ok := declaredTag(r.m, key)
	if !add || !ok {
		w.refuseName(api.RefusedUnknownTag, name)
		return 0, false
	}
	return x.makeTag(ctx, r, declared)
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
func (x *Extensions) makeTag(ctx context.Context, r *commandRun, t extensions.DeclaredTag) (c.TagID, bool) {
	step, ok := x.stepOf(ctx, r)
	if !ok {
		return 0, false
	}
	tag := c.Tag{Type: c.TagType(cmp.Or(t.Kind, string(c.TagGeneral))), Name: t.Name}
	id, err := x.store.PutTag(ctx, step, tag)
	if err != nil {
		logger.Error("make an extension's declared tag", "extension", r.ext.ID, "tag", t.Name, "err", err)
		return 0, false
	}
	w := r.writeOf()
	tag.ID = id
	w.names[tagkey.Alias(t.Name)] = []c.Tag{tag}
	w.made = append(w.made, t.Name)
	return id, true
}

// readNames reads the library's tags by name and other name, once a run.
func (x *Extensions) readNames(ctx context.Context, w *runWrite) error {
	if w.names != nil {
		return nil
	}
	tags, err := x.store.Tags(ctx, "")
	if err != nil {
		return err
	}
	aliases, err := x.store.Aliases(ctx)
	if err != nil {
		return err
	}
	byID := conv.Keyed(tags, func(t c.Tag) c.TagID { return t.ID })
	w.names = map[string][]c.Tag{}
	add := func(key string, t c.Tag) {
		if !slices.ContainsFunc(w.names[key], func(o c.Tag) bool { return o.ID == t.ID }) {
			w.names[key] = append(w.names[key], t)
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
	return nil
}

// stepOf is the run's one step of undo, made at its first write.
func (x *Extensions) stepOf(ctx context.Context, r *commandRun) (c.StepID, bool) {
	w := r.writeOf()
	if w.step != 0 {
		return w.step, true
	}
	info := base.StepOf(stepAction, r.planned(), "extension", r.m.Name.Text["en"], "command", r.cmd.Label.Text["en"], "id", r.ext.ID)
	step, err := x.store.NewStep(ctx, info)
	if err != nil {
		logger.Error("make the step of an extension's command", "extension", r.ext.ID, "err", err)
		return 0, false
	}
	w.step = step
	return step, true
}

// planned is how many files the run gives in all.
func (r *commandRun) planned() int {
	n := 0
	for _, b := range r.batches {
		n += len(b)
	}
	return n
}

// put puts a tag on files, confirmed, or takes it off, in the run's step.
func (x *Extensions) put(ctx context.Context, r *commandRun, files []c.FileID, tag c.TagID, add bool) {
	step, ok := x.stepOf(ctx, r)
	if !ok {
		return
	}
	var err error
	if add {
		err = x.store.SetState(ctx, step, files, tag, c.TagConfirmed)
	} else {
		err = x.store.TakeOff(ctx, step, files, tag)
	}
	if err != nil {
		logger.Error("write an extension's tags", "extension", r.ext.ID, "tag", tag, "err", err)
		return
	}
	w := r.writeOf()
	for _, f := range files {
		w.files[f] = true
	}
	if add {
		w.added += len(files)
	} else {
		w.removed += len(files)
	}
}

// keepClaims keeps a reply's claims as the extension's results, each of
// a file the call gave, with sources.claim.
func (x *Extensions) keepClaims(ctx context.Context, r *commandRun, given map[c.FileID]bool, claims []extensions.RefClaims) {
	if len(claims) == 0 {
		return
	}
	if !extensions.Allowed(r.grant, extensions.PermClaim) {
		x.denied(r, extensions.PermClaim)
		return
	}
	for _, rc := range claims {
		if len(r.onlyGiven(given, []int64{rc.Ref})) == 0 {
			continue
		}
		payload, err := json.Marshal(rc.Claims)
		if err == nil {
			err = x.store.PutExtensionResult(ctx, c.ExtensionResult{
				File: c.FileID(rc.Ref), Extension: r.ext.ID, Hook: call.HookFilesCommand, Version: r.ext.Version, Payload: payload, At: x.now(),
			})
		}
		if err != nil {
			logger.Error("keep an extension's claims", "extension", r.ext.ID, "file", rc.Ref, "err", err)
			continue
		}
		r.writeOf().claims++
	}
}

// recordSent notes in Sent, per file, what a call gave and by which
// permissions; a file held back was given only its ref.
func (x *Extensions) recordSent(r *commandRun, files []extensions.GivenFile) {
	what := strings.Join(sendingParts(r.grant), ",")
	rows := make([]c.SentRecord, 0, len(files))
	for _, f := range files {
		if !f.Held {
			rows = append(rows, c.SentRecord{File: c.FileID(f.Ref), Producer: ProducerExtension, Host: r.ext.ID, What: what, At: x.now()})
		}
	}
	if len(rows) == 0 {
		return
	}
	if err := x.store.RecordSents(context.WithoutCancel(r.ctx), rows); err != nil {
		logger.Error("record what an extension was given", "extension", r.ext.ID, "err", err)
	}
}

// sendingParts are the permissions of grant that send a part of a file,
// in the profile's order; preview is never given to a command.
func sendingParts(g extensions.Grant) []string {
	var out []string
	for _, p := range extensions.Permissions() {
		if len(p.Sends) > 0 && p.Name != extensions.PermPreview && extensions.Allowed(g, p.Name) {
			out = append(out, p.Name)
		}
	}
	return out
}

// closeWrite ends the run's writes: the UI told of the tags changed and
// of the new step.
func (x *Extensions) closeWrite(r *commandRun) {
	w := r.write
	if w == nil || w.step == 0 {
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

// written puts into out what the run wrote and what it refused.
func (x *Extensions) written(r *commandRun, out *api.ExtensionRan) {
	out.Written = api.ExtensionWritten{Made: []string{}}
	w := r.write
	if w == nil {
		return
	}
	out.Written = api.ExtensionWritten{
		Added: w.added, Removed: w.removed, Files: len(w.files), Made: strs(w.made), Claims: w.claims, Step: int64(w.step),
	}
	out.Refused = append(out.Refused, w.refused...)
}

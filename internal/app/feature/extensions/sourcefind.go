package extensions

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// Find source online (step 2.3; smidja-extensions, profiles/explorer.md
// §5.1; docs/design/extensions/hooks.md §5): a command whose hook is
// source.find, run as a command's run is (commandrun.go) on its line of
// the Queue with Cancel, but one file a call. Each file is given as the
// grant lets the app send it, preview included; a file the never-send
// rules hold back is not sent; what was given goes into Sent; the claims
// are checked, kept in extension_results, written as the extension's
// evidence, and the files' sources are read again.

// reasonAsked is source.find's reason when the owner asked.
const reasonAsked = "asked"

// finding is what a run of source.find did.
type finding struct {
	asked []c.FileID // the files whose results were kept
	found int        // of them, those with a claim
	held  int        // the files the never-send rules held back
}

// bySourceFind says whether a command of m runs source.find on its files.
func bySourceFind(m extensions.Manifest, cmd extensions.Command) bool {
	return cmd.Hook == extensions.HookSourceFind && slices.Contains(m.Hooks, extensions.HookSourceFind)
}

// listed says whether a command of m is one the owner runs: through
// files.command, or Find source online.
func listed(m extensions.Manifest, cmd extensions.Command) bool {
	return byFilesCommand(m, cmd) || bySourceFind(m, cmd)
}

// hookOf is the hook a listed command names: source.find, or "" for
// files.command.
func hookOf(cmd extensions.Command) string {
	if cmd.Hook == extensions.HookSourceFind {
		return cmd.Hook
	}
	return ""
}

// prepare fits a run to its hook point: source.find needs sources.claim
// and takes one file a call; files.command is given no preview (a tool
// that needs one asks rl).
func prepare(r *commandRun) error {
	if r.cmd.Hook != extensions.HookSourceFind {
		r.grant = slices.DeleteFunc(slices.Clone(r.grant), func(p string) bool { return p == extensions.PermPreview })
		return nil
	}
	if !extensions.Allowed(r.grant, extensions.PermClaim) {
		return errDenied(r.ext.ID, extensions.PermClaim)
	}
	var one [][]c.FileID
	for _, batch := range r.batches {
		for _, id := range batch {
			one = append(one, []c.FileID{id})
		}
	}
	r.batches, r.find = one, &finding{}
	return nil
}

// runCalls makes a run's calls by its hook point.
func (x *Extensions) runCalls(r *commandRun) error {
	if r.find == nil {
		return x.callAll(r)
	}
	defer x.readAgain(r)
	for i, ids := range r.batches {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		if err := x.findOne(r, ids); err != nil {
			return err
		}
		r.done = i + 1
		r.line.Progress(r.done, len(r.batches))
	}
	return nil
}

// findOne asks the tool where one file came from and keeps its answer. A
// file outside the scope is passed over; one held back is not sent.
func (x *Extensions) findOne(r *commandRun, ids []c.FileID) error {
	given, err := x.given(r, ids)
	if err != nil || len(given) == 0 {
		return err
	}
	file := given[0]
	if file.Held {
		r.find.held++
		return nil
	}
	in := call.Call[extensions.SourceFindRequest]{
		Hook: extensions.HookSourceFind, Data: extensions.SourceFindRequest{File: file, Reason: reasonAsked},
	}
	rep, err := Do[extensions.SourceFindRequest, extensions.SourceFindReply](r.ctx, x, r.ext.ID, in, 1)
	r.files++
	if f := call.AsFailure(err); err == nil || (f != nil && f.Kind == call.KindError) {
		x.recordGiven(r.ctx, r.ext.ID, given)
	}
	if f := call.AsFailure(err); f != nil && f.Kind == call.KindError && f.Code == extensions.CodeNotFound {
		rep, err = extensions.SourceFindReply{Claims: []extensions.Claim{}}, nil // nothing found is an answer
	}
	if err != nil {
		return err
	}
	return x.keepFound(r, c.FileID(file.Ref), rep)
}

// keepFound keeps an answer: its claims checked, the result stored, the
// extension's evidence of the file written.
func (x *Extensions) keepFound(r *commandRun, file c.FileID, rep extensions.SourceFindReply) error {
	rep.Claims = checkClaims(rep.Claims)
	payload, err := json.Marshal(rep)
	if err != nil {
		return err
	}
	res := c.ExtensionResult{
		File: file, Extension: r.ext.ID, Hook: extensions.HookSourceFind, Version: r.m.Version, Payload: payload, At: x.now(),
	}
	if err := x.store.PutExtensionResult(r.ctx, res); err != nil {
		return storeError(err)
	}
	if err := x.writeEvidence(r.ctx, r.ext.ID, file, extraOf(res)); err != nil {
		return storeError(err)
	}
	r.find.asked = append(r.find.asked, file)
	if len(rep.Claims) > 0 {
		r.find.found++
	}
	return nil
}

// readAgain has the sources of the files answered read again, the run
// cancelled or not.
func (x *Extensions) readAgain(r *commandRun) {
	if len(r.find.asked) > 0 && x.Reread != nil {
		x.Reread(context.WithoutCancel(r.ctx), r.find.asked)
	}
}

// foundInto puts into out what a run of source.find kept: the files with
// claims.
func foundInto(r *commandRun, out *api.ExtensionRan) {
	if r.find != nil {
		out.Written.Claims += r.find.found
	}
}

// recordGiven notes in Sent what a call gave of each file: "given to"
// the extension, with the parts given. It is the one way an extension's
// Sent rows are written, for source.find and for a command's calls.
func (x *Extensions) recordGiven(ctx context.Context, id string, given []extensions.GivenFile) {
	if len(given) == 0 {
		return
	}
	at := x.now()
	rows := make([]c.SentRecord, 0, len(given))
	for _, f := range given {
		rows = append(rows, c.SentRecord{
			File: c.FileID(f.Ref), Producer: c.ProducerExtension, Host: id, What: strings.Join(partsGiven(f), ","), At: at,
		})
	}
	if err := x.store.RecordSents(context.WithoutCancel(ctx), rows); err != nil {
		logger.Error("record what an extension was given", "extension", id, "err", err)
	}
}

// partsGiven are the parts of a given file that were sent, by the names
// Sent shows: "refs" alone for a file held back.
func partsGiven(f extensions.GivenFile) []string {
	if f.Held {
		return []string{"refs"}
	}
	out := []string{"facts"}
	add := func(has bool, name string) {
		if has {
			out = append(out, name)
		}
	}
	add(f.MD5 != "", "md5")
	add(f.Origin != nil || len(f.Sources) > 0 || len(f.Sidecars) > 0, "sources")
	add(len(f.Metadata) > 0, "metadata")
	add(f.Location != nil, "location")
	add(f.Description != nil, "description")
	add(f.Note != "", "note")
	add(f.Thumbnail != nil, "thumbnail")
	add(f.Preview != nil, "preview")
	add(f.FullPath != "", "fullPath")
	return out
}

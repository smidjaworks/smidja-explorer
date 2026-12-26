package extensions

import (
	"context"
	"errors"
	"slices"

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
// evidence, and the files' sources are read again. A failure of one file
// passes over it, counted; one of the tool ends the run.

// reasonAsked is source.find's reason when the owner asked.
const reasonAsked = "asked"

// finding is what a run of source.find did.
type finding struct {
	found int // the files answered with a claim
	held  int // the files the never-send rules held back
	// failed are the files passed over, the call about them failed.
	failed int
	// reason is the request's reason (asked, background); background has
	// the client retry a failed call (the background line, step 3.4).
	reason     string
	background bool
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
// and takes one file a call.
func prepare(r *commandRun) error {
	if r.cmd.Hook != extensions.HookSourceFind {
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
	r.batches, r.find, r.needs = one, &finding{reason: reasonAsked}, append(r.needs, extensions.PermClaim)
	return nil
}

// runCalls makes a run's calls by its hook point.
func (x *Extensions) runCalls(r *commandRun) error {
	if r.find == nil {
		return x.callAll(r)
	}
	var last error
	for i, ids := range r.batches {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		if err := x.findOne(r, ids); err != nil {
			if r.ctx.Err() != nil || !ofTheFile(err) {
				return err
			}
			last = err
			r.find.failed++
			r.line.Failed(1)
		}
		r.done = i + 1
		r.line.Progress(r.done, len(r.batches))
	}
	if r.find.failed == len(r.batches) {
		return last // it answered about none
	}
	return nil
}

// ofTheFile says whether err, of findOne, is of the one file it asked
// about, so the next may still be answered: not a refusal, nor a tool that
// is not reachable, asks to wait or was given up.
func ofTheFile(err error) bool {
	if _, ok := errors.AsType[*fileError](err); ok {
		return true
	}
	f := call.AsFailure(err)
	switch {
	case f == nil, f.Kind == call.KindRefused, f.Kind == call.KindCancelled:
		return false
	case f.Kind == call.KindError:
		return f.Code != extensions.CodeUnavailable && f.Code != extensions.CodeRateLimited
	}
	return true
}

// fileError is an error of the app's own about one file, made or kept: not
// the tool's, and no reason to ask about the file again at once.
type fileError struct{ err error }

func (e *fileError) Error() string { return e.err.Error() }
func (e *fileError) Unwrap() error { return e.err }

// findOne asks the tool where one file came from and keeps its answer. A
// file outside the scope is passed over; one held back is not sent, nor
// sent again once it may no longer be given.
func (x *Extensions) findOne(r *commandRun, ids []c.FileID) error {
	if err := x.allowed(r); err != nil {
		return err
	}
	given, err := x.given(r, ids)
	if err != nil {
		return &fileError{err}
	}
	if len(given) == 0 {
		return nil
	}
	file := given[0]
	if file.Held {
		r.find.held++
		return nil
	}
	in := call.Call[extensions.SourceFindRequest]{
		Hook: extensions.HookSourceFind, Data: extensions.SourceFindRequest{File: file, Reason: r.find.reason}, Background: r.find.background,
	}
	takenBack := false
	in.Still = func(ctx context.Context) bool {
		takenBack = !x.stillSendable(ctx, r.ext.ID, r.grant, c.FileID(file.Ref))
		return !takenBack
	}
	rep, err := Do[extensions.SourceFindRequest, extensions.SourceFindReply](r.ctx, x, r.ext.ID, in, 1)
	if sent(err) {
		x.recordGiven(r.ctx, r.ext.ID, given)
	}
	if takenBack {
		r.find.held++
		return nil
	}
	r.sent++
	if f := call.AsFailure(err); f != nil && f.Kind == call.KindError && f.Code == extensions.CodeNotFound {
		rep, err = extensions.SourceFindReply{Claims: []extensions.Claim{}}, nil // nothing found is an answer
	}
	if err != nil {
		return err
	}
	return x.keepFound(r, c.FileID(file.Ref), rep)
}

// keepFound keeps an answer (keepResult), whole even when the run is
// cancelled meanwhile; one that came after the extension was switched off,
// or after sources.claim or the file's folder was taken back, is dropped.
func (x *Extensions) keepFound(r *commandRun, file c.FileID, rep extensions.SourceFindReply) error {
	ctx := context.WithoutCancel(r.ctx)
	x.writing.RLock()
	defer x.writing.RUnlock()
	if !x.mayWrite(ctx, r.replyWriter, []c.FileID{file})[file] || !extensions.Allowed(r.grant, extensions.PermClaim) {
		logger.Info("what an extension found is not kept: no longer allowed", "extension", r.ext.ID, "file", file)
		return nil
	}
	n, err := x.keepResult(ctx, r.replyWriter, file, rep)
	if err != nil {
		return &fileError{storeError(err)}
	}
	if n > 0 {
		r.find.found++
	}
	return nil
}

// foundInto puts into out what a run of source.find kept, the files with
// claims, and the files it passed over.
func foundInto(r *commandRun, out *api.ExtensionRan) {
	if r.find != nil {
		out.Written.Claims += r.find.found
		out.Failed = r.find.failed
	}
}

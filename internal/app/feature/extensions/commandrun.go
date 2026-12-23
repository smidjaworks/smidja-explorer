package extensions

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// A command's run (step 3.1; profiles/explorer.md §5.2): its files built
// from the grant (Give), sent with Do, a folder's in batches of the
// command's max one after another; one line of the Queue, the batches
// done of their count with the tool's streamed progress inside; Cancel
// ends the call under way and sends no further batch. The run ends with
// extensions.ran.

// Give builds the given files of an extension: those of files in its
// scope (its library folders, none for all) as grant lets the app send
// them, a file the never-send rules hold back as its ref and kind with
// held, a file outside the scope left out. Set by the assembly.
type Give func(ctx context.Context, scope []c.DirID, grant extensions.Grant, files []c.FileID) ([]extensions.GivenFile, error)

// FolderFiles is a folder as a folder command gives it, and the files
// under it within the scope, in path order. Set by the assembly.
type FolderFiles func(ctx context.Context, scope []c.DirID, dir c.DirID) (extensions.Folder, []c.FileID, error)

// commandRun is one run of a command: its calls, and the writer of their
// replies, which holds the extension as the run goes by it.
type commandRun struct {
	*replyWriter
	id      string // the run's UUID: batch.run
	key     string // runKey
	cmd     extensions.Command
	needs   []string // the permissions without which no call is made
	folder  *extensions.Folder
	search  string
	batches [][]c.FileID
	ctx     context.Context
	cancel  context.CancelFunc
	line    *job.JobLine
	done    int // the calls answered
	sent    int // the files given
	last    extensions.FilesCommandReply
	find    *finding // a run of source.find (sourcefind.go); nil for files.command
	// named is every file the calls gave, those given as held back too;
	// gave those given whole, which a dialog's reply may write to
	// (dialogs.go).
	named, gave []c.FileID
}

// findRun is a run of source.find for reason (sourcefind.go): asked from
// a place, or the background line's.
func findRun(ctx context.Context, e c.Extension, m extensions.Manifest, reason string) *commandRun {
	return &commandRun{
		replyWriter: writerFor(e, m, extensions.HookSourceFind), ctx: ctx,
		find: &finding{reason: reason, background: reason == reasonBackground}, needs: []string{extensions.PermClaim},
	}
}

// commandRuns are the runs under way, by runKey.
type commandRuns struct {
	mu   sync.Mutex
	runs map[string]*commandRun
	wg   sync.WaitGroup
}

// add holds r as running; false when its command runs already.
func (rs *commandRuns) add(r *commandRun) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.runs == nil {
		rs.runs = map[string]*commandRun{}
	}
	if _, busy := rs.runs[r.key]; busy {
		return false
	}
	rs.runs[r.key] = r
	rs.wg.Add(1)
	return true
}

// leave takes r off the runs under way, so its command may run again.
func (rs *commandRuns) leave(r *commandRun) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.runs[r.key] == r {
		delete(rs.runs, r.key)
	}
}

// done lets r go: stopAll waits for it no longer.
func (rs *commandRuns) done(r *commandRun) {
	rs.leave(r)
	r.cancel()
	rs.wg.Done()
}

// running says whether the command of key runs.
func (rs *commandRuns) running(key string) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	_, ok := rs.runs[key]
	return ok
}

// cancel stops the run of key; false when none runs.
func (rs *commandRuns) cancel(key string) bool {
	rs.mu.Lock()
	r, ok := rs.runs[key]
	rs.mu.Unlock()
	if ok {
		r.cancel()
	}
	return ok
}

// cancelOf stops the runs of the extension id, "" for every one, without
// waiting.
func (rs *commandRuns) cancelOf(id string) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for key, r := range rs.runs {
		if id == "" || strings.HasPrefix(key, runKey(id, "")) {
			r.cancel()
		}
	}
}

// stopAll cancels every run and waits for them to end: the app quits.
func (rs *commandRuns) stopAll() {
	rs.mu.Lock()
	for _, r := range rs.runs {
		r.cancel()
	}
	rs.mu.Unlock()
	rs.wg.Wait()
}

// RunCommand starts a run of the command asked for and gives its ID; it
// goes on in the background, past ctx's end, and ends with extensions.ran.
func (x *Extensions) RunCommand(ctx context.Context, req api.ExtensionCommandRun) (string, error) {
	e, m, cmd, err := x.commandOf(ctx, req.Extension, req.Command)
	if err != nil {
		return "", err
	}
	r := &commandRun{
		replyWriter: writerFor(e, m, cmp.Or(hookOf(cmd), extensions.HookFilesCommand)),
		id:          call.NewID(), key: runKey(e.ID, cmd.ID), cmd: cmd,
		needs: []string{extensions.PermCommand}, search: req.Search,
	}
	r.label = english(cmd.Label)
	if err := x.plan(ctx, r, req); err != nil {
		return "", err
	}
	if err := prepare(r); err != nil {
		return "", err
	}
	r.planned = len(slices.Concat(r.batches...))
	r.ctx, r.cancel = context.WithCancel(context.WithoutCancel(ctx)) // the run outlives the call that started it
	if !x.runs.add(r) {
		r.cancel()
		return "", errRunning(e.ID, cmd.ID)
	}
	go x.runCommand(r)
	return r.id, nil
}

// CancelCommand stops the run of an extension's command.
func (x *Extensions) CancelCommand(id, command string) error {
	if !x.runs.cancel(runKey(id, command)) {
		return errCommandUnknown(id, command)
	}
	return nil
}

// plan splits what the run is given into its calls: a selection in one, a
// folder's files in batches of the command's max (one empty batch for a
// folder of none), the app's one call of no files.
func (x *Extensions) plan(ctx context.Context, r *commandRun, req api.ExtensionCommandRun) error {
	switch r.cmd.Scope {
	case extensions.ScopeFiles:
		files := conv.Distinct(conv.Typed[c.FileID](req.Files))
		if len(files) == 0 {
			return errNoFiles(r.ext.ID, r.cmd.ID)
		}
		if most := extensions.MaxOf(r.cmd); len(files) > most {
			return errTooMany(r.ext.ID, r.cmd.ID, most)
		}
		r.batches = [][]c.FileID{files}
	case extensions.ScopeFolder:
		return x.planFolder(ctx, r, c.DirID(req.Folder))
	default:
		r.batches = [][]c.FileID{nil}
	}
	return nil
}

// planFolder reads the folder and its files within the scope, in batches.
func (x *Extensions) planFolder(ctx context.Context, r *commandRun, dir c.DirID) error {
	if x.FolderFiles == nil {
		return errNoFiles(r.ext.ID, r.cmd.ID)
	}
	folder, files, err := x.FolderFiles(ctx, r.scope, dir)
	if err != nil {
		return err
	}
	r.folder = &folder
	r.batches = slices.Collect(slices.Chunk(files, extensions.MaxOf(r.cmd)))
	if len(r.batches) == 0 {
		r.batches = [][]c.FileID{{}}
	}
	return nil
}

// runCommand makes the run's calls on its line of the Queue and tells
// the UI how it ended, the run no longer under way then: a command may be
// run again once its end is told.
func (x *Extensions) runCommand(r *commandRun) {
	defer x.runs.done(r)
	r.line = x.b.Jobs.Line(api.JobExtension, r.key)
	r.line.Start(len(r.batches))
	r.line.Progress(0, len(r.batches))
	err := x.runCalls(r)
	x.readAgain(r.ctx, r.replyWriter)
	x.closeWrite(r.replyWriter)
	r.line.Doing("", "", 0)
	r.line.End(err)
	out := x.ran(r, err)
	x.runs.leave(r)
	if x.b.Emit != nil {
		x.b.Emit(api.EvExtensionRan, out)
	}
}

// callAll makes the calls one after another; an error or Cancel stops
// the run, what earlier calls wrote staying.
func (x *Extensions) callAll(r *commandRun) error {
	for r.done < len(r.batches) {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		i := r.done
		a, err := x.callBatch(r, i, r.batches[i])
		if f := call.AsFailure(err); f != nil && f.Kind == call.KindRequestTooLarge && r.smaller(i) {
			r.line.Progress(r.done, len(r.batches))
			continue
		}
		if err != nil {
			return err
		}
		r.done++
		r.line.Progress(r.done, len(r.batches))
		x.answer(r, i, a)
	}
	return nil
}

// smaller splits what a folder's run has left from batch i on into batches
// of half batch i's files: its request was too large to send. The count
// the later calls say grows with it. False when there is nothing to split:
// a selection is one call by its nature, and so is one file.
func (r *commandRun) smaller(i int) bool {
	n := len(r.batches[i])
	if r.folder == nil || n < 2 {
		return false
	}
	rest := slices.Concat(r.batches[i:]...)
	r.batches = slices.AppendSeq(r.batches[:i:i], slices.Chunk(rest, (n+1)/2))
	return true
}

// answered is one call of a run answered: its ID, the files it gave and
// the reply.
type answered struct {
	call  string
	given []extensions.GivenFile
	rep   extensions.FilesCommandReply
}

// callBatch builds and makes one call, by what the extension is allowed
// then.
func (x *Extensions) callBatch(r *commandRun, i int, ids []c.FileID) (answered, error) {
	if err := x.allowed(r); err != nil {
		return answered{}, err
	}
	req, err := x.request(r, i, ids)
	if err != nil {
		return answered{}, err
	}
	in := call.Call[extensions.FilesCommandRequest]{ID: call.NewID(), Hook: extensions.HookFilesCommand, Data: req, Progress: r.progress}
	rep, err := Do[extensions.FilesCommandRequest, extensions.FilesCommandReply](r.ctx, x, r.ext.ID, in, len(req.Files))
	if sent(err) {
		r.sent += len(req.Files)
		x.recordGiven(r.ctx, r.ext.ID, req.Files)
	}
	return answered{call: in.ID, given: req.Files, rep: rep}, err
}

// request is call i's data: the command, its files as given, and for a
// folder the folder and the batch.
func (x *Extensions) request(r *commandRun, i int, ids []c.FileID) (extensions.FilesCommandRequest, error) {
	req := extensions.FilesCommandRequest{Command: r.cmd.ID, Scope: r.cmd.Scope, Search: r.search}
	if r.cmd.Scope == extensions.ScopeApp {
		return req, nil
	}
	files, err := x.given(r, ids)
	if err != nil {
		return req, err
	}
	if r.cmd.Scope == extensions.ScopeFiles && len(files) == 0 {
		return req, errNoFiles(r.ext.ID, r.cmd.ID)
	}
	req.Files = files
	if r.folder != nil {
		req.Folder = r.folder
		req.Batch = &extensions.Batch{Run: r.id, Index: i + 1, Count: len(r.batches)}
	}
	return req, nil
}

// given are the files of ids as the extension may be given them; never
// nil.
func (x *Extensions) given(r *commandRun, ids []c.FileID) ([]extensions.GivenFile, error) {
	if len(ids) == 0 || x.Give == nil {
		return []extensions.GivenFile{}, nil
	}
	files, err := x.Give(r.ctx, r.scope, r.grant, ids)
	if files == nil {
		files = []extensions.GivenFile{}
	}
	return files, err
}

// progress puts the tool's streamed progress on the run's line.
func (r *commandRun) progress(p extensions.ProgressState) {
	r.line.Set(func(st *api.JobStatus) {
		st.Now = api.JobNow{Code: api.NowExtension, Path: p.Text, Count: p.Total, Done: p.Done}
	})
}

// ran is how the run ended, with what its last call said.
func (x *Extensions) ran(r *commandRun, err error) api.ExtensionRan {
	out := api.ExtensionRan{
		Run: r.id, Extension: r.ext.ID, Command: r.cmd.ID, State: api.ExtensionRunDone,
		Done: r.done, Calls: len(r.batches), Files: r.sent, Written: r.written(), Refused: r.refused,
	}
	if err != nil {
		failed(&out, err)
	} else {
		x.lastSaid(r, &out)
	}
	foundInto(r, &out)
	return out
}

// lastSaid puts into out what the last call said: its toast, what to
// open, and its view, kept for its dialog (dialogs.go).
func (x *Extensions) lastSaid(r *commandRun, out *api.ExtensionRan) {
	if t := r.last.Toast; t != nil {
		out.Toast = t.Text
	}
	if o := r.last.Open; o != nil {
		out.OpenSearch, out.OpenFile = o.Search, o.File
	}
	out.HasView = len(r.last.View) > 0
	if out.HasView {
		out.Dialog = x.keepView(r)
	}
}

// failed puts into out how the run failed, or that it was cancelled.
func failed(out *api.ExtensionRan, err error) {
	out.State = api.ExtensionRunFailed
	var refusal *api.APIError
	f := call.AsFailure(err)
	switch {
	case errors.Is(err, context.Canceled) || (f != nil && f.Kind == call.KindCancelled):
		out.State = api.ExtensionRunCancelled
	case f != nil:
		out.Failure, out.Code, out.Message = string(f.Kind), string(f.Code), f.Message
	case errors.As(err, &refusal):
		out.Failure, out.Message = refusal.Reason, refusal.Message
	default:
		out.Message = err.Error()
	}
}

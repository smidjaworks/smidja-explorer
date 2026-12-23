package extensions

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/previews"

	c "reflib/internal/contracts"
)

// One extension's line of file.preview (docs/design/extensions/
// file-preview.md): while the extension is on, it is asked for the picture
// of each file of its formats in its scope that has none made of the
// file's state now by the version of its previews, newest first, one file
// a call, as many calls at once as its manifest's concurrency. What it
// answers is kept (internal/previews) and the file's thumbnail queued;
// nothing else ever waits for the tool. Failures wait or pass the file
// over as a line of source.find does (findTimes.waitAfter).

// maxPreviewCalls is the most calls at once, whatever the manifest says.
const maxPreviewCalls = 4

// defaultPreviewTimes are the waits of source.find's lines; nothing paces
// the calls but the tool.
var defaultPreviewTimes = defaultFindTimes

// wantedPreviewers are the extensions whose line should run now, by ID,
// once their formats are looked at.
func (x *Extensions) wantedPreviewers(ctx context.Context) (map[string]linePlan, error) {
	if err := x.LookAtFormats(ctx); err != nil {
		return nil, err
	}
	all, err := x.AllOn(ctx)
	if err != nil || !all {
		return nil, err
	}
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]linePlan{}
	for _, e := range rows {
		exts, _ := x.PreviewFormats(e.ID)
		if !e.On || len(exts) == 0 {
			continue
		}
		m, err := agreedManifest(e)
		if err != nil || m.Previews == nil {
			continue
		}
		key := strings.Join(exts, ",") + "|" + strconv.Itoa(m.Previews.Version) + "|" + strconv.Itoa(callsAtOnce(m)) + "|" + string(e.Scope)
		out[e.ID] = linePlan{e: e, m: m, key: key}
	}
	return out, nil
}

// callsAtOnce is how many files m's tool is asked about at once.
func callsAtOnce(m extensions.Manifest) int { return min(max(m.Concurrency, 1), maxPreviewCalls) }

// previewState is one line's run.
type previewState struct {
	plan  linePlan
	exts  []string // the formats it was given
	scope []c.DirID
	line  *job.JobLine

	mu          sync.Mutex
	skip        map[c.FileID]bool // passed over in this run
	unreachable int
}

// runPreviewer is the line of p until ctx ends; wake has it look for files
// at once.
func (x *Extensions) runPreviewer(ctx context.Context, p linePlan, wake <-chan struct{}) {
	exts, _ := x.PreviewFormats(p.e.ID)
	s := &previewState{
		plan: p, exts: exts, scope: ScopeOf(p.e.Scope).Folders,
		line: x.b.Jobs.Line(api.JobExtensionPreview, p.e.ID), skip: map[c.FileID]bool{},
	}
	defer s.line.End(context.Canceled)
	for job.Turn(ctx, x.previews.isHeld) {
		todo, err := x.previewTodo(ctx, s)
		if err == nil && len(todo) == 0 {
			err = x.caughtUp(ctx, s)
		}
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			logger.Error("the pictures of an extension", "extension", p.e.ID, "err", err)
			s.line.End(err)
			job.Sleep(ctx, x.previews.times.retry)
		case len(todo) == 0:
			s.line.End(nil)
			idleFor(ctx, x.previews.times.poll, wake)
		default:
			x.previewPass(ctx, s, todo)
		}
	}
}

// previewTodo are the files due.
func (x *Extensions) previewTodo(ctx context.Context, s *previewState) ([]c.File, error) {
	if x.Previews.Files == nil || x.Previews.Kept == nil {
		return nil, nil
	}
	files, err := x.Previews.Files(ctx, s.scope, s.exts)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.DeleteFunc(files, func(f c.File) bool {
		p, ok := x.Previews.Kept.Of(s.plan.e.ID, f.ID)
		return s.skip[f.ID] || ok && p.For(f) && p.Version == s.plan.m.Previews.Version
	}), nil
}

// caughtUp forgets the pictures of the files that left the library, and
// says that the extension made what it can.
func (x *Extensions) caughtUp(ctx context.Context, s *previewState) error {
	id := s.plan.e.ID
	if asked := x.Previews.Kept.Files(id); len(asked) > 0 {
		there, err := x.store.ExistingFiles(ctx, asked)
		if err != nil {
			return err
		}
		x.Previews.Kept.Forget(id, slices.DeleteFunc(asked, func(f c.FileID) bool {
			_, ok := slices.BinarySearch(there, f)
			return ok
		}))
	}
	if x.Previews.CaughtUp == nil {
		return nil
	}
	return x.Previews.CaughtUp(ctx, id, s.exts, s.plan.m.Previews.Version)
}

// previewPass asks for the pictures of todo, a few at a time, until they
// are done, the line is held or ctx ends.
func (x *Extensions) previewPass(ctx context.Context, s *previewState, todo []c.File) {
	s.line.Start(len(todo))
	done := 0
	for len(todo) > 0 {
		s.line.Progress(done, done+len(todo))
		if !job.Turn(ctx, x.previews.isHeld) {
			return
		}
		n := min(callsAtOnce(s.plan.m), len(todo))
		again, wait := x.askPreviews(ctx, s, todo[:n])
		if ctx.Err() != nil {
			return
		}
		todo = append(again, todo[n:]...)
		done += n - len(again)
		if len(again) > 0 && !waitLine(ctx, s.line, wait) {
			return
		}
	}
	s.line.Progress(done, done)
	x.tell(nil) // a short pass can end before its line was ever sent: the counts are read again
}

// askPreviews asks about files at once: again are those to ask about again
// after wait.
func (x *Extensions) askPreviews(ctx context.Context, s *previewState, files []c.File) (again []c.File, wait time.Duration) {
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	for i, f := range files {
		wg.Go(func() { errs[i] = x.askPreview(ctx, s, f) })
	}
	wg.Wait()
	reached := false
	tries := s.unreachable
	for i, err := range errs {
		if err == nil {
			reached = true
			continue
		}
		n := tries // one try of the tool, however many files it was asked about
		w, retry := x.previews.times.waitAfter(&n, err)
		if !retry {
			logger.Debug("a file.preview failed", "extension", s.plan.e.ID, "file", files[i].ID, "err", err)
			x.passOver(s, files[i].ID)
			s.line.Failed(1)
			continue
		}
		again, wait, s.unreachable = append(again, files[i]), max(wait, w), max(s.unreachable, n)
	}
	if reached {
		s.unreachable = 0
	}
	return again, wait
}

// passOver has the line leave the file out until it starts again.
func (x *Extensions) passOver(s *previewState, file c.FileID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.skip[file] = true
}

// previewGrant is all file.preview gives of a file, whatever else the
// extension is granted: the facts and the path.
var previewGrant = extensions.Grant{extensions.PermFacts, extensions.PermPath}

// mayPreview is the writer of an answer of s's extension, by its row as it
// is now: refused when it is off or file.path was taken back.
func (x *Extensions) mayPreview(ctx context.Context, s *previewState) (*replyWriter, error) {
	e, err := x.callable(ctx, s.plan.e.ID)
	if err != nil {
		return nil, err
	}
	w := &replyWriter{hook: extensions.HookFilePreview}
	w.goBy(e)
	if !extensions.Allowed(w.grant, extensions.PermPath) {
		return nil, errDenied(e.ID, extensions.PermPath)
	}
	return w, nil
}

// askPreview asks for one file's picture and keeps the answer. A file
// outside the scope now, held back or gone is passed over, also between
// two tries of a call.
func (x *Extensions) askPreview(ctx context.Context, s *previewState, f c.File) error {
	if x.Give == nil {
		x.passOver(s, f.ID)
		return nil
	}
	w, err := x.mayPreview(ctx, s)
	if err != nil {
		return err
	}
	given, err := x.Give(ctx, w.scope, previewGrant, []c.FileID{f.ID})
	if err != nil {
		return &fileError{err}
	}
	if len(given) == 0 || given[0].Held {
		x.passOver(s, f.ID)
		return nil
	}
	in := call.Call[extensions.FilePreviewRequest]{
		Hook: extensions.HookFilePreview, Background: true,
		Data: extensions.FilePreviewRequest{File: given[0], MaxSide: extensions.PreviewSide},
	}
	takenBack := false
	in.Still = func(ctx context.Context) bool {
		takenBack = !x.stillSendable(ctx, s.plan.e.ID, previewGrant, f.ID)
		return !takenBack
	}
	rep, err := Do[extensions.FilePreviewRequest, extensions.FilePreviewReply](ctx, x, s.plan.e.ID, in, 1)
	if sent(err) {
		x.recordGiven(ctx, s.plan.e.ID, given)
	}
	if e := call.AsFailure(err); takenBack || e != nil && e.Kind == call.KindError && e.Code == extensions.CodeNotFound {
		x.passOver(s, f.ID) // no longer given, or gone meanwhile: the next scan says so
		return nil
	}
	if err != nil {
		return err
	}
	return x.keepPreview(context.WithoutCancel(ctx), s, w, f, rep)
}

// keepPreview keeps an answer about f and tells the app; one that came
// after the extension was switched off or removed, or after file.path or
// the file's folder was taken back, is dropped.
func (x *Extensions) keepPreview(ctx context.Context, s *previewState, w *replyWriter, f c.File, rep extensions.FilePreviewReply) error {
	x.writing.RLock()
	defer x.writing.RUnlock()
	if !x.mayWrite(ctx, w, []c.FileID{f.ID})[f.ID] || !extensions.Allowed(w.grant, extensions.PermPath) {
		logger.Info("a picture an extension made is not kept: no longer allowed", "extension", s.plan.e.ID, "file", f.ID)
		x.passOver(s, f.ID)
		return nil
	}
	p := previews.Picture{Size: f.Size, ModTime: f.ModifiedAt.UnixNano(), Version: s.plan.m.Previews.Version}
	var data []byte
	switch {
	case rep.Picture != nil:
		data = rep.Picture.Data
	case rep.None == extensions.Unreadable:
		p.None = previews.Unreadable
	default:
		p.None = previews.NoPreview
	}
	if rep.Size != nil {
		p.Width, p.Height = rep.Size.Width, rep.Size.Height
	}
	if err := x.Previews.Kept.Put(s.plan.e.ID, f.ID, p, data); err != nil {
		return &fileError{err}
	}
	if x.Previews.Made != nil {
		x.Previews.Made(ctx, f.ID)
	}
	return nil
}

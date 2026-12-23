package extensions

import (
	"context"
	"slices"

	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// What an extension may be given and may write, asked each time it
// matters (ADR 0072: a permission or a folder taken back takes effect at
// once). A run reads its grant and its folders from the row again before
// each call (allowed) and before each reply's writes (mayWrite), which go
// only to files that may be given then; a press asks whether its file may
// still be given (MayGive), and so does each retry of a background call
// (stillSendable); an event leaves out what the never-send rules hold back
// (HeldBack), asked again when its batch is sent (stillTold). Which files those are
// the assembly says, by the one scope every way out of the library uses.

// MayGive answers which of files an extension of scope may be given now:
// in its library folders, and held back by no never-send rule nor hidden
// in the window as NSFW. Set by the assembly; nil gives none.
type MayGive func(ctx context.Context, scope []c.DirID, files []c.FileID) (map[c.FileID]bool, error)

// HeldBack answers which of files are held back from every extension,
// whatever its folders, and the tags that are never named. A file missing
// on disk is judged as it was. Set by the assembly; nil holds every file.
type HeldBack func(ctx context.Context, files []c.FileID) (held map[c.FileID]bool, tags map[c.TagID]bool, err error)

// caller is an extension as a run or a reply's writes go by it: its row
// as last read, with the grant and the folders it says.
type caller struct {
	ext   c.Extension
	m     extensions.Manifest
	grant extensions.Grant
	scope []c.DirID
	// preview says the extension may be given the preview, as source.find
	// is; a tool that needs one for files.command asks smidja.
	preview bool
}

// goBy has w go by e.
func (w *caller) goBy(e c.Extension) {
	w.ext, w.grant, w.scope = e, grantOf(e.Granted), ScopeOf(e.Scope).Folders
	if !w.preview {
		w.grant = withoutPreview(w.grant)
	}
}

// withoutPreview is g without the preview's permission.
func withoutPreview(g extensions.Grant) extensions.Grant {
	return slices.DeleteFunc(slices.Clone(g), func(p string) bool { return p == extensions.PermPreview })
}

// allowed has r go by its extension's row as it is now, before a call:
// refused when the extension is off or what the run needs was taken back.
func (x *Extensions) allowed(r *commandRun) error {
	e, err := x.callable(r.ctx, r.ext.ID)
	if err != nil {
		return err
	}
	r.goBy(e)
	for _, p := range r.needs {
		if !extensions.Allowed(r.grant, p) {
			return errDenied(e.ID, p)
		}
	}
	return nil
}

// mayWrite has w go by its extension's row as it is after a call, and
// gives those of files a reply may write to: those the extension may be
// given now, inside its folders and held back by nothing. None when the
// extension is gone or off, or the files cannot be read.
func (x *Extensions) mayWrite(ctx context.Context, w *replyWriter, files []c.FileID) map[c.FileID]bool {
	none := map[c.FileID]bool{}
	if len(files) == 0 || x.MayGive == nil {
		return none
	}
	e, err := x.store.Extension(ctx, w.ext.ID)
	if err != nil || !e.On {
		logger.Info("a reply's writes are not made: the extension is gone or off", "extension", w.ext.ID, "err", err)
		return none
	}
	w.goBy(e)
	w.never = nil // the never-send tags too are read again
	may, err := x.MayGive(ctx, w.scope, files)
	if err != nil {
		logger.Error("read the files of a reply's writes", "extension", e.ID, "err", err)
		return none
	}
	out := make(map[c.FileID]bool, len(files))
	for _, f := range files { // only those asked about, whatever else is answered
		if may[f] {
			out[f] = true
		}
	}
	return out
}

// stillSendable says whether a retry may send file to the extension id
// again: every permission of used granted still, and the file one it may
// be given now. True when the extension may not be called: the retry then
// refuses itself (ready).
func (x *Extensions) stillSendable(ctx context.Context, id string, used extensions.Grant, file c.FileID) bool {
	e, err := x.callable(ctx, id)
	if err != nil {
		return true
	}
	now := grantOf(e.Granted)
	for _, p := range used {
		if !extensions.Allowed(now, p) {
			return false
		}
	}
	ok, err := x.mayBeGiven(ctx, e, file)
	if err != nil {
		logger.Error("read whether a file may still be given", "extension", id, "err", err)
	}
	return err == nil && ok
}

// mayBeGiven says whether e may be given file now.
func (x *Extensions) mayBeGiven(ctx context.Context, e c.Extension, file c.FileID) (bool, error) {
	if x.MayGive == nil || file == 0 {
		return false, nil
	}
	ok, err := x.MayGive(ctx, ScopeOf(e.Scope).Folders, []c.FileID{file})
	return ok[file], err
}

// grantedEvent says whether the extension id is granted event now: a batch
// may wait while its permission is taken back. True when the row cannot be
// read, as the call then refuses itself (callable).
func (x *Extensions) grantedEvent(ctx context.Context, id, event string) bool {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return true
	}
	p, ok := extensions.EventPermission(event)
	return ok && extensions.Allowed(grantOf(e.Granted), p)
}

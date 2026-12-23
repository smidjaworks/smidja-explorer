package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// A command's dialog (step 4.6; core views §2, board 198): the view of a
// run's last reply, checked (internal/extensions/blocks) and kept for the
// dialog the UI opens with it, until the dialog closes, a reply closes it,
// a later run of the same command answers with a view of its own, more
// than maxDialogs are open, or its extension is removed, switched off or
// given other folders. Its presses (act.go) go to the tool one at a time,
// with the files picked and the view's state; a reply may write to any
// file its run gave whole, not to one given as held back. A place shown (places.go: a part of the viewer, a tool
// tab, the settings) keeps its view the same way, one a place (and a
// tab's aim). Once the app quits, none is kept.

const (
	// maxDialogs are the dialogs and places shown kept at once; past them
	// the oldest goes.
	maxDialogs = 16
	// maxDialogView is the most a dialog's checked view may be, as JSON
	// (its images included): the most any view the protocol allows may be.
	maxDialogView = blocks.MaxWireBytes
)

// RefsIn answers which of refs the library shows the owner (shown) and
// which of those lie in the extension's scope (inScope). Set by the
// assembly; nil shows none.
type RefsIn func(ctx context.Context, scope []c.DirID, refs []c.FileID) (shown, inScope map[c.FileID]bool, err error)

// FolderIn says whether a folder, as a form's folder field names it (the
// path from its library folder's name down), is a folder of the library
// the extension may see: inside its scope, not hidden, not under a
// never-send folder. Set by the assembly; nil says no.
type FolderIn func(ctx context.Context, scope []c.DirID, path string) (bool, error)

// dialog is a view kept for its dialog, or for a place shown.
type dialog struct {
	id  string // the run's ID; a place's view call's
	key string // runKey: one dialog a command; placeKey: one view a place
	ext string
	cmd extensions.Command // a dialog's command
	// in is the place's kind (extensions.PlaceDialog for a dialog); place
	// a place's manifest entry, aim a tab's, file the viewer's file, and
	// width and theme what the view was asked for (places.go).
	in    string
	place extensions.Place
	aim   string
	file  c.FileID
	width int
	theme string
	// ctx ends when the dialog is no longer kept: an action waiting is
	// dropped.
	ctx    context.Context
	cancel context.CancelFunc
	// press is a slot of one, held through a press, so presses go one at
	// a time and each patches the view the one before left; a press waiting
	// for it gives up when its caller does or the dialog closes.
	press chan struct{}

	mu    sync.Mutex
	view  blocks.View
	refs  []int64    // the files picked (scope files), sent as an action's refs
	files []c.FileID // every file the run gave whole, sorted: a reply may write to them
	// inline are the view's inline canvas documents by their tokens, gone
	// with the view; flying the bridge's calls under way (canvas.go); grew
	// that a component of the view asked past the place's limit, logged.
	inline map[string]string
	flying int
	grew   bool
}

// current is the dialog's view now.
func (d *dialog) current() blocks.View {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.view
}

// takePress waits for the dialog's press slot: an error when ctx, the
// caller's, ends first, or the dialog is no longer kept.
func (d *dialog) takePress(ctx context.Context) error {
	select {
	case d.press <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Canceled // the caller gave up, whatever ended it: cancelled
	case <-d.ctx.Done():
		return errDialogGone(d.id)
	}
}

// givePress lets the next press go.
func (d *dialog) givePress() { <-d.press }

// closed says whether the dialog is no longer kept.
func (d *dialog) closed() bool { return d.ctx.Err() != nil }

// setFiles makes files the dialog's: those a reply may write to, sorted,
// and refs those sent as an action's.
func (d *dialog) setFiles(refs []int64, files []c.FileID) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.refs, d.files = refs, files
}

// picked are the files sent as an action's refs.
func (d *dialog) picked() []int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.refs
}

// gave says whether the run gave the file, more than as held back.
func (d *dialog) gave(f c.FileID) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, ok := slices.BinarySearch(d.files, f)
	return ok
}

// dialogs are the dialogs and places kept, oldest first, and the views
// being asked for by place (places.go); stopped, once the app quits, none
// is kept or asked for.
type dialogs struct {
	mu      sync.Mutex
	open    []*dialog
	asked   map[string]*asking
	stopped bool
}

// keep holds d, in place of a dialog of the same command, the oldest
// going past maxDialogs; false, d's context ended, once the app quits.
func (ds *dialogs) keep(d *dialog) bool {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.keepLocked(d)
}

// keepLocked is keep under mu.
func (ds *dialogs) keepLocked(d *dialog) bool {
	if ds.stopped {
		d.cancel()
		return false
	}
	ds.open = slices.DeleteFunc(ds.open, func(o *dialog) bool { return o.key == d.key && closeDialog(o) })
	for len(ds.open) >= maxDialogs {
		closeDialog(ds.open[0])
		ds.open = ds.open[1:]
	}
	ds.open = append(ds.open, d)
	return true
}

// closeDialog ends what waits on d; true, for DeleteFunc.
func closeDialog(d *dialog) bool {
	d.cancel()
	return true
}

// get is the dialog of id.
func (ds *dialogs) get(id string) (*dialog, bool) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	i := slices.IndexFunc(ds.open, func(d *dialog) bool { return d.id == id })
	if i < 0 {
		return nil, false
	}
	return ds.open[i], true
}

// drop forgets the dialog of id.
func (ds *dialogs) drop(id string) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.open = slices.DeleteFunc(ds.open, func(d *dialog) bool { return d.id == id && closeDialog(d) })
}

// dropAll forgets every dialog and keeps none from now on: the app quits.
func (ds *dialogs) dropAll() {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.stopped = true
	for _, d := range ds.open {
		closeDialog(d)
	}
	ds.open = nil
	for _, a := range ds.asked {
		a.cancel()
	}
}

// dropOf forgets the dialogs and places of the extension id, "" for every
// one, and ends its asks under way: it was removed, switched off, swapped
// for another version or given other folders.
func (ds *dialogs) dropOf(id string) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.open = slices.DeleteFunc(ds.open, func(d *dialog) bool { return (id == "" || d.ext == id) && closeDialog(d) })
	for key, a := range ds.asked {
		if id == "" || a.ext == id {
			a.cancel()
			delete(ds.asked, key)
		}
	}
}

// keepView keeps the view of a run's last reply for its dialog and gives
// the dialog's ID; "" when the view is not drawn (refused by its check, or
// too big), which is logged, or the app quits.
func (x *Extensions) keepView(r *commandRun) string {
	d := &dialog{id: r.id, key: r.key, ext: r.ext.ID, cmd: r.cmd, in: extensions.PlaceDialog, press: make(chan struct{}, 1)}
	once := func(files []c.FileID) []c.FileID { return slices.Compact(slices.Sorted(slices.Values(files))) }
	var refs []int64
	if r.cmd.Scope == extensions.ScopeFiles {
		refs = conv.Map(once(r.named), func(f c.FileID) int64 { return int64(f) })
	}
	d.setFiles(refs, once(r.gave))
	ctx := context.WithoutCancel(r.ctx)
	e, err := x.store.Extension(ctx, r.ext.ID) // its folders now: they may have changed during the run
	if err != nil || !e.On {
		logger.Info("an extension's view is not kept: it is gone or off", "extension", r.ext.ID, "err", err)
		return ""
	}
	if _, err := x.checkedView(ctx, d, ScopeOf(e.Scope).Folders, r.last.View); err != nil {
		logger.Warn("an extension's view is not drawn", "extension", r.ext.ID, "command", r.cmd.ID, "err", err)
		return ""
	}
	d.ctx, d.cancel = context.WithCancel(context.Background())
	if !x.dialogs.keep(d) {
		return ""
	}
	return d.id
}

// fitting is a checked view as JSON, or why it is too big to keep.
func fitting(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err == nil && len(b) > maxDialogView {
		err = errors.New("the view is past " + itoa(maxDialogView) + " bytes")
	}
	return b, err
}

// logProblems logs what a view's check left out or mended, for the
// extension's author.
func logProblems(id string, problems []extensions.Problem) {
	if len(problems) == 0 {
		return
	}
	first := problems[:min(len(problems), 5)]
	logger.Info("an extension's view was mended", "extension", id, "problems", len(problems), "first", conv.Map(first, extensions.Problem.String))
}

// viewEnv is what a view in a place of the kind in is checked against:
// the refs the library shows, those in the extension's scope, the names of
// its tags. A patch asks once a block, so the answers are kept by ref and
// only refs not asked before are read; the tags are read once.
func (x *Extensions) viewEnv(ctx context.Context, in string, scope []c.DirID) blocks.Env {
	k := &refsKnown{x: x, ctx: ctx, scope: scope, shown: map[c.FileID]bool{}, inScope: map[c.FileID]bool{}, asked: map[c.FileID]bool{}}
	return blocks.Env{Place: in, Library: k.answer(k.shown), Scope: k.answer(k.inScope), Tags: x.tagsKnown(ctx)}
}

// refsKnown are the library's answers about refs, kept by ref for one
// view's check.
type refsKnown struct {
	x              *Extensions
	ctx            context.Context
	scope          []c.DirID
	mu             sync.Mutex
	shown, inScope map[c.FileID]bool
	asked          map[c.FileID]bool
}

// look reads the refs not asked before.
func (k *refsKnown) look(refs []int64) {
	var unseen []c.FileID
	for _, r := range conv.Typed[c.FileID](refs) {
		if !k.asked[r] {
			k.asked[r] = true
			unseen = append(unseen, r)
		}
	}
	if len(unseen) == 0 || k.x.RefsIn == nil {
		return
	}
	shown, inScope, err := k.x.RefsIn(k.ctx, k.scope, unseen)
	if err != nil {
		logger.Error("read the files of an extension's view", "err", err)
	}
	for _, r := range unseen {
		k.shown[r], k.inScope[r] = shown[r], inScope[r]
	}
}

// answer answers refs from of, reading those not asked before.
func (k *refsKnown) answer(of map[c.FileID]bool) func([]int64) map[int64]bool {
	return func(refs []int64) map[int64]bool {
		k.mu.Lock()
		defer k.mu.Unlock()
		k.look(refs)
		out := map[int64]bool{}
		for _, r := range refs {
			out[r] = of[c.FileID(r)]
		}
		return out
	}
}

// tagsKnown answers which names the library's tags have, by name or other
// name, as a reply's tags are matched. The tags are read once, at the
// first ask, for all the asks of the func given.
func (x *Extensions) tagsKnown(ctx context.Context) func(names []string) map[string]bool {
	var once sync.Once
	var known map[string][]c.Tag
	var err error
	return func(names []string) map[string]bool {
		once.Do(func() {
			if known, err = x.tagNames(ctx); err != nil {
				logger.Error("read the tags for an extension's view", "err", err)
			}
		})
		out := map[string]bool{}
		if err != nil {
			return out
		}
		for _, n := range names {
			out[n] = len(known[tagkey.Alias(n)]) > 0
		}
		return out
	}
}

// Dialog is the dialog of id as the UI opens it.
func (x *Extensions) Dialog(id string) (api.ExtensionDialog, error) {
	d, ok := x.dialogs.get(id)
	if !ok {
		return api.ExtensionDialog{}, errDialogGone(id)
	}
	v := d.current()
	view, err := json.Marshal(v)
	if err == nil {
		view, err = served(d, v, view)
	}
	if err != nil {
		return api.ExtensionDialog{}, err
	}
	return api.ExtensionDialog{Dialog: d.id, Extension: d.ext, Command: d.cmd.ID, View: view}, nil
}

// CloseDialog forgets the dialog of id; an action waiting is dropped. A
// dialog no longer kept is no error: it is closed.
func (x *Extensions) CloseDialog(id string) {
	x.dialogs.drop(id)
}

func errDialogGone(id string) error {
	return apierr.New(api.APINotFound, api.ReasonExtensionDialogGone, "The dialog "+id+" is not open", map[string]string{"dialog": id})
}

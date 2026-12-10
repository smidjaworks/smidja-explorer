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
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// A command's dialog (step 4.6; core views §2, board 198): the view of a
// run's last reply, checked (internal/extensions/blocks) and kept for the
// dialog the UI opens with it, until the dialog closes, a reply closes it,
// a later run of the same command answers with a view of its own, or more
// than maxDialogs are open. Its presses (act.go) go to the tool with the
// files picked and the view's state; a reply may write to any file of its
// run. A place shown (places.go: a part of the viewer, a tool tab, the
// settings) keeps its view the same way, one a place (and a tab's aim).

const (
	// maxDialogs are the dialogs and places shown kept at once; past them
	// the oldest goes.
	maxDialogs = 16
	// maxDialogView is the most a dialog's checked view may be, as JSON
	// (its images included); a bigger one is not kept.
	maxDialogView = 2 << 20
)

// RefsIn answers which of refs the library shows the owner (shown) and
// which of those lie in the extension's scope (inScope). Set by the
// assembly; nil shows none.
type RefsIn func(ctx context.Context, scope []c.DirID, refs []c.FileID) (shown, inScope map[c.FileID]bool, err error)

// FolderIn says whether a folder, as a form's folder field names it (the
// path from its library folder's name down), is a folder of the library
// inside the extension's scope. Set by the assembly; nil says no.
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
	scope []c.DirID
	refs  []int64    // the files picked (scope files), sent as an action's refs
	files []c.FileID // every file the run gave, sorted: a reply may write to them
	// ctx ends when the dialog is no longer kept: an action waiting is
	// dropped.
	ctx    context.Context
	cancel context.CancelFunc

	mu   sync.Mutex
	view blocks.View
}

// current is the dialog's view now.
func (d *dialog) current() blocks.View {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.view
}

// show makes v the dialog's view.
func (d *dialog) show(v blocks.View) {
	d.mu.Lock()
	d.view = v
	d.mu.Unlock()
}

// closed says whether the dialog is no longer kept.
func (d *dialog) closed() bool { return d.ctx.Err() != nil }

// gave says whether the run gave the file.
func (d *dialog) gave(f c.FileID) bool {
	_, ok := slices.BinarySearch(d.files, f)
	return ok
}

// dialogs are the dialogs and places kept, oldest first, and the views
// being asked for by place (places.go).
type dialogs struct {
	mu    sync.Mutex
	open  []*dialog
	asked map[string]*asking
}

// keep holds d, in place of a dialog of the same command, the oldest
// going past maxDialogs.
func (ds *dialogs) keep(d *dialog) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.open = slices.DeleteFunc(ds.open, func(o *dialog) bool { return o.key == d.key && closeDialog(o) })
	for len(ds.open) >= maxDialogs {
		closeDialog(ds.open[0])
		ds.open = ds.open[1:]
	}
	ds.open = append(ds.open, d)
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

// dropAll forgets every dialog: the app quits.
func (ds *dialogs) dropAll() {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	for _, d := range ds.open {
		closeDialog(d)
	}
	ds.open = nil
}

// keepView keeps the view of a run's last reply for its dialog and gives
// the dialog's ID; "" when the view is not drawn (refused by its check, or
// too big), which is logged.
func (x *Extensions) keepView(r *commandRun) string {
	ctx := context.WithoutCancel(r.ctx)
	v, problems, err := blocks.Check(r.last.View, x.viewEnv(ctx, blocks.PlaceDialog, r.scope))
	logProblems(r.ext.ID, problems)
	if err == nil && !fits(v) {
		err = errors.New("the view is past " + itoa(maxDialogView) + " bytes")
	}
	if err != nil {
		logger.Warn("an extension's view is not drawn", "extension", r.ext.ID, "command", r.cmd.ID, "err", err)
		return ""
	}
	d := &dialog{
		id: r.id, key: r.key, ext: r.ext.ID, cmd: r.cmd, in: extensions.PlaceDialog, scope: r.scope, view: v,
		files: slices.Sorted(slices.Values(r.gave)),
	}
	d.files = slices.Compact(d.files)
	if r.cmd.Scope == extensions.ScopeFiles {
		d.refs = conv.Map(d.files, func(f c.FileID) int64 { return int64(f) })
	}
	d.ctx, d.cancel = context.WithCancel(context.Background())
	x.dialogs.keep(d)
	return d.id
}

// fits says whether a view is small enough to keep.
func fits(v blocks.View) bool {
	b, err := json.Marshal(v)
	return err == nil && len(b) <= maxDialogView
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
// its tags.
func (x *Extensions) viewEnv(ctx context.Context, in string, scope []c.DirID) blocks.Env {
	var shown, inScope map[c.FileID]bool
	var once sync.Once
	look := func(refs []int64) {
		once.Do(func() {
			if x.RefsIn == nil {
				return
			}
			var err error
			if shown, inScope, err = x.RefsIn(ctx, scope, conv.Typed[c.FileID](refs)); err != nil {
				logger.Error("read the files of an extension's view", "err", err)
			}
		})
	}
	answer := func(of *map[c.FileID]bool) func([]int64) map[int64]bool {
		return func(refs []int64) map[int64]bool {
			look(refs)
			out := map[int64]bool{}
			for _, r := range refs {
				out[r] = (*of)[c.FileID(r)]
			}
			return out
		}
	}
	return blocks.Env{Place: in, Library: answer(&shown), Scope: answer(&inScope), Tags: x.tagsKnown(ctx)}
}

// tagsKnown answers which names the library's tags have, by name or other
// name, as a reply's tags are matched.
func (x *Extensions) tagsKnown(ctx context.Context) func(names []string) map[string]bool {
	return func(names []string) map[string]bool {
		w := &runWrite{}
		out := map[string]bool{}
		if err := x.readNames(ctx, w); err != nil {
			logger.Error("read the tags for an extension's view", "err", err)
			return out
		}
		for _, n := range names {
			out[n] = len(w.names[tagkey.Alias(n)]) > 0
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
	view, err := json.Marshal(d.current())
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

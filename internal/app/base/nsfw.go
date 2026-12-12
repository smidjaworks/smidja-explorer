package base

import (
	"context"
	"maps"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Files and folders marked NSFW, and the switch that hides them (ADR
// 0079). The window asks in one place: a query takes its files by Nsfw, a
// list of files read another way goes through ShownFiles or ShownOf, and
// Rows, File and Dir, which the window reads a file and a folder by, leave
// out or refuse what is hidden. Background work asks the store itself and
// sees every file.

// ShowNsfw sets whether the window shows files marked NSFW, as the settings have it.
func (k *Base) ShowNsfw(on bool) { k.hideNsfw.Store(!on) }

// HidesNsfw reports whether files marked NSFW are hidden in the window.
func (k *Base) HidesNsfw() bool { return k.hideNsfw.Load() }

// Nsfw is the choice every read for the window is made with.
func (k *Base) Nsfw() c.NsfwChoice {
	if k.HidesNsfw() {
		return c.NsfwHide
	}
	return c.NsfwAll
}

// HiddenFiles says which of the files are hidden now; none while they are shown.
func (k *Base) HiddenFiles(ctx context.Context, ids []c.FileID) (map[c.FileID]bool, error) {
	if !k.HidesNsfw() || len(ids) == 0 {
		return nil, nil
	}
	marks, err := k.Lib.NsfwOf(ctx, ids)
	out := make(map[c.FileID]bool, len(marks))
	for id := range marks {
		out[id] = true
	}
	return out, err
}

// ShownFiles are the files that are not hidden, in their order.
func (k *Base) ShownFiles(ctx context.Context, ids []c.FileID) ([]c.FileID, error) {
	return ShownOf(ctx, k, ids, func(id c.FileID) c.FileID { return id })
}

// ShownOf are the items whose file is not hidden, in their order; an item
// of no file (0) is kept.
func ShownOf[T any](ctx context.Context, k *Base, items []T, file func(T) c.FileID) ([]T, error) {
	if !k.HidesNsfw() || len(items) == 0 {
		return items, nil
	}
	ids := make([]c.FileID, 0, len(items))
	for _, it := range items {
		if id := file(it); id != 0 {
			ids = append(ids, id)
		}
	}
	hidden, err := k.HiddenFiles(ctx, ids)
	if err != nil || len(hidden) == 0 {
		return items, err
	}
	out := make([]T, 0, len(items))
	for _, it := range items {
		if !hidden[file(it)] {
			out = append(out, it)
		}
	}
	return out, nil
}

// WithHidden adds every file hidden now to the files a ranking of the
// whole library leaves out, so none takes a place among its best.
func (k *Base) WithHidden(ctx context.Context, out map[c.FileID]bool) (map[c.FileID]bool, error) {
	if !k.HidesNsfw() {
		return out, nil
	}
	hidden, err := k.Lib.QueryIDs(ctx, c.Query{Nsfw: c.NsfwOnly, ShowHidden: true, AppFiles: true})
	if out == nil {
		out = make(map[c.FileID]bool, len(hidden))
	}
	for _, f := range hidden {
		out[f] = true
	}
	return out, err
}

// HidesFile says whether one file is hidden now. A read that fails hides it.
func (k *Base) HidesFile(ctx context.Context, id c.FileID) bool {
	hidden, err := k.HiddenFiles(ctx, []c.FileID{id})
	return err != nil || hidden[id]
}

// HidesDir says whether a folder is hidden now: it is marked, or in a marked one.
func (k *Base) HidesDir(d c.Dir) bool { return d.NsfwBy != 0 && k.HidesNsfw() }

// HiddenPaths says which of the paths are of something hidden now: what
// shows a path kept outside the library's rows (the file log, a transfer,
// the history) names none of them. A read that fails hides them all.
func (k *Base) HiddenPaths(ctx context.Context, paths ...string) map[string]bool {
	if !k.HidesNsfw() || len(paths) == 0 {
		return nil
	}
	at, err := k.Lib.NsfwAt(ctx, paths)
	if err != nil {
		logger.Error("paths marked NSFW", "err", err)
		return conv.Set(paths)
	}
	return at
}

// HidesPath is HiddenPaths of one path.
func (k *Base) HidesPath(ctx context.Context, path string) bool {
	return path != "" && k.HiddenPaths(ctx, path)[path]
}

// NsfwFolder is the marked folder a file or folder is NSFW by, as the UI
// names it; nil for none.
func (k *Base) NsfwFolder(ctx context.Context, by c.DirID) *api.NsfwFolder {
	if by == 0 {
		return nil
	}
	d, err := k.Lib.Dir(ctx, by)
	if err != nil {
		return nil
	}
	return &api.NsfwFolder{ID: int64(d.ID), Name: d.Name, Path: d.Path}
}

// hiddenDir is the refusal of a hidden folder: it names the marked one the
// folder is or is in.
func (k *Base) hiddenDir(ctx context.Context, d c.Dir) error {
	by := k.NsfwFolder(ctx, d.NsfwBy)
	if by == nil {
		return apierr.NsfwHidden(d.Path)
	}
	return apierr.NsfwHidden(by.Path)
}

// hiddenFile is the refusal of a hidden file: it names the marked folder it
// lies in, or the file when only its own mark hides it.
func (k *Base) hiddenFile(ctx context.Context, f c.File) error {
	if d, err := k.Lib.Dir(ctx, f.Dir); err == nil && d.NsfwBy != 0 {
		return k.hiddenDir(ctx, d)
	}
	path, _ := k.Lib.Path(ctx, f.ID)
	return apierr.NsfwHidden(path)
}

// ShownDir refuses a folder that is hidden now, else it is nil.
func (k *Base) ShownDir(ctx context.Context, d c.Dir) error {
	if !k.HidesDir(d) {
		return nil
	}
	return k.hiddenDir(ctx, d)
}

// withNsfw leaves the hidden files out of the rows, and says of the others
// why each is NSFW. One read answers both.
func (k *Base) withNsfw(ctx context.Context, rows []api.FileRow) ([]api.FileRow, error) {
	marks, err := k.Lib.NsfwOf(ctx, RowFiles(rows))
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	if len(marks) == 0 {
		return rows, nil
	}
	hide, out := k.HidesNsfw(), rows[:0]
	for _, r := range rows {
		mark := marks[c.FileID(r.ID)]
		if mark.Counts() && hide {
			continue
		}
		r.Nsfw = NsfwOut(mark)
		out = append(out, r)
	}
	return out, nil
}

// NsfwOut is why a file is NSFW as the UI gets it: its own mark before its folder's.
func NsfwOut(mark c.FileNsfw) string {
	switch {
	case mark.Own:
		return api.NsfwOwn
	case mark.By != 0:
		return api.NsfwByFolder
	}
	return ""
}

// ShownPlace is the position among all items of a position among those
// shown: the place of the item that has it, the end past the last.
func ShownPlace[T any](items []T, hidden func(T) bool, to int) int {
	for i, it := range items {
		if hidden(it) {
			continue
		}
		if to <= 0 {
			return i
		}
		to--
	}
	return len(items)
}

// ShownLibraryDirs are the library folders the window names.
func (k *Base) ShownLibraryDirs(ctx context.Context) ([]c.Dir, error) {
	marked, err := k.Lib.LibraryDirs(ctx)
	return slices.DeleteFunc(marked, k.HidesDir), err
}

// ShownSequences are the sequences without their steps hidden now; one with
// fewer than two steps left is left out.
func (k *Base) ShownSequences(ctx context.Context, seqs []c.Sequence) ([]c.Sequence, error) {
	if !k.HidesNsfw() {
		return seqs, nil
	}
	var files []c.FileID
	for _, s := range seqs {
		for _, st := range s.Steps {
			files = append(files, st.File)
		}
	}
	hidden, err := k.HiddenFiles(ctx, files)
	if err != nil || len(hidden) == 0 {
		return seqs, err
	}
	out := make([]c.Sequence, 0, len(seqs))
	for _, s := range seqs {
		s.Steps = slices.DeleteFunc(slices.Clone(s.Steps), func(st c.SequenceStep) bool { return hidden[st.File] })
		if len(s.Steps) > 1 {
			out = append(out, s)
		}
	}
	return out, nil
}

// shownMarks are the rows' steps of sequences counted among the steps
// shown: a step keeps its place without the hidden ones before it, and a
// sequence with no other step shown is none.
func (k *Base) shownMarks(ctx context.Context, marks map[c.FileID]c.SequenceMark) (map[c.FileID]c.SequenceMark, error) {
	if !k.HidesNsfw() || len(marks) == 0 {
		return marks, nil
	}
	var seqs []c.Sequence
	for _, id := range conv.Distinct(conv.Map(slices.Collect(maps.Values(marks)), func(m c.SequenceMark) c.SequenceID { return m.Sequence })) {
		seq, err := k.Lib.Sequence(ctx, id)
		if err != nil {
			return nil, err
		}
		seqs = append(seqs, seq)
	}
	shown, err := k.ShownSequences(ctx, seqs)
	if err != nil {
		return nil, err
	}
	out := make(map[c.FileID]c.SequenceMark, len(marks))
	for _, seq := range shown {
		for i, st := range seq.Steps {
			if m, ok := marks[st.File]; ok {
				m.Step, m.Steps = i+1, len(seq.Steps)
				out[st.File] = m
			}
		}
	}
	return out, nil
}

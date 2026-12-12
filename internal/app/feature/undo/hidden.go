package undo

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/audit"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The history and the file log while files marked NSFW are hidden (ADR
// 0079): a step and a line stay, so what happened is told, without the
// names of what is hidden. An empty name is a hidden file's or folder's.

// nameArgs are the args of a step that may hold the name or the path of
// what it changed; dest is its folder, told apart.
var nameArgs = []string{"name", "newName", "from", "path", "folder"}

// namesFile are the steps of library rows whose label names a file, or a
// sequence called after its files: one made before its files were kept
// with it is told without the name while files are hidden.
func namesFile(action string) bool {
	for _, kind := range []string{"file.note", "duplicates.", "sequence."} {
		if strings.HasPrefix(action, kind) {
			return true
		}
	}
	return false
}

// StepOut is a step as the history lists it, without the names of what is
// hidden now.
func (k *Undoing) StepOut(ctx context.Context, st c.Step) api.Step {
	out := stepOut(st)
	if !k.HidesNsfw() {
		return out
	}
	what, dest := k.hidesStep(ctx, st)
	if !what && !dest {
		return out
	}
	args := map[string]string{}
	for name, v := range out.Args {
		if dest && name == "dest" || what && slices.Contains(nameArgs, name) {
			v = ""
		}
		args[name] = v
	}
	out.Args = args
	return out
}

// hidesStep says whether what a step changed is hidden now, and whether the
// folder it went to is. What cannot be read is hidden.
func (k *Undoing) hidesStep(ctx context.Context, st c.Step) (what, dest bool) {
	if files := st.Args[base.ArgFiles]; files != "" {
		hidden, err := k.HiddenFiles(ctx, idsOf(files))
		what = err != nil || len(hidden) > 0
	} else if namesFile(st.Action) && !st.Paths {
		what = true
	}
	for _, name := range []string{"path", "folder"} {
		what = what || k.HidesPath(ctx, st.Args[name])
	}
	if dirs := st.Args["dirs"]; dirs != "" {
		what = what || k.hidesDirs(ctx, idsOf(dirs))
	}
	if !st.Paths {
		return what, false
	}
	paths, err := k.Lib.StepPaths(ctx, st.ID)
	if err != nil {
		return true, true
	}
	return what || k.hidesChanges(ctx, paths), k.hidesDest(ctx, paths)
}

// idsOf reads the IDs of an arg, parted by commas.
func idsOf(arg string) []c.FileID {
	var out []c.FileID
	for part := range strings.SplitSeq(arg, ",") {
		if id, err := strconv.ParseInt(part, 10, 64); err == nil {
			out = append(out, c.FileID(id))
		}
	}
	return out
}

// hidesDirs says whether one of the folders is hidden.
func (k *Undoing) hidesDirs(ctx context.Context, ids []c.FileID) bool {
	return slices.ContainsFunc(ids, func(id c.FileID) bool {
		d, err := k.Lib.Dir(ctx, c.DirID(id))
		return err == nil && k.HidesDir(d)
	})
}

// hidesChanges says whether a file or a folder of a step is hidden: by its
// row, wherever it is now, or at a path the step knows.
func (k *Undoing) hidesChanges(ctx context.Context, paths []c.PathChange) bool {
	var files []c.FileID
	var at []string
	for _, p := range paths {
		if p.Kind == c.PathFile && p.ID != 0 {
			files = append(files, c.FileID(p.ID))
		}
		at = append(at, atPaths(p.Before, p.After)...)
	}
	hidden, err := k.HiddenFiles(ctx, files)
	return err != nil || len(hidden) > 0 || len(k.HiddenPaths(ctx, at...)) > 0
}

// hidesDest says whether the folder the first thing went to is hidden.
func (k *Undoing) hidesDest(ctx context.Context, paths []c.PathChange) bool {
	for _, p := range paths {
		if p.After != "" {
			return k.HidesPath(ctx, filepath.Dir(p.After))
		}
	}
	return false
}

// atPaths are the paths given that are not empty.
func atPaths(paths ...string) []string {
	return slices.DeleteFunc(paths, func(p string) bool { return p == "" })
}

// leftOut are the files a step left, never nil, without the path of one
// hidden now.
func (k *Undoing) leftOut(ctx context.Context, left []api.UndoLeft) []api.UndoLeft {
	hidden := k.HiddenPaths(ctx, conv.Map(left, func(l api.UndoLeft) string { return l.Path })...)
	out := make([]api.UndoLeft, len(left))
	for i, l := range left {
		if hidden[l.Path] {
			l.Path = ""
		}
		out[i] = l
	}
	return out
}

// shownEntries are the entries of a page, newest first, with the paths of
// what is hidden now left out of each. A file renamed or moved to where it
// is hidden now is hidden in its older lines of the page too, under the
// names it had. A search by path finds no hidden line: that it was found
// would tell the name.
func (k *Undoing) shownEntries(ctx context.Context, entries []audit.Entry, searched bool) []audit.Entry {
	if !k.HidesNsfw() || len(entries) == 0 {
		return entries
	}
	var all []string
	for _, e := range entries {
		all = append(all, entryPaths(e)...)
	}
	hidden := map[string]bool{}
	for p := range k.HiddenPaths(ctx, all...) {
		hidden[c.PathKey(p)] = true
	}
	out := make([]audit.Entry, 0, len(entries))
	for _, e := range entries {
		paths := entryPaths(e)
		if !slices.ContainsFunc(paths, func(p string) bool { return hidden[c.PathKey(p)] }) && !k.hidesEntryStep(ctx, e) {
			out = append(out, e)
			continue
		}
		for _, p := range paths {
			hidden[c.PathKey(p)] = true
		}
		if !searched {
			out = append(out, unnamed(e))
		}
	}
	return out
}

// entryPaths are the paths an entry names.
func entryPaths(e audit.Entry) []string {
	return append(atPaths(e.Path, e.From, e.To), e.Paths...)
}

// hidesEntryStep says whether the files of an entry's undo step are hidden:
// the step knows their rows, whatever they are called now.
func (k *Undoing) hidesEntryStep(ctx context.Context, e audit.Entry) bool {
	if e.Step == 0 {
		return false
	}
	paths, err := k.Lib.StepPaths(ctx, c.StepID(e.Step))
	if err != nil {
		return false // the step is gone: its paths were asked about already
	}
	named := conv.Set(conv.Map(entryPaths(e), c.PathKey))
	return k.hidesChanges(ctx, slices.DeleteFunc(paths, func(p c.PathChange) bool {
		return !named[c.PathKey(p.Before)] && !named[c.PathKey(p.After)]
	}))
}

// unnamed is an entry without its paths, and without an error that may
// hold one.
func unnamed(e audit.Entry) audit.Entry {
	e.Path, e.Paths, e.From, e.To, e.Root = "", nil, "", "", 0
	if strings.ContainsAny(e.Err, `\/`) {
		e.Err = ""
	}
	return e
}

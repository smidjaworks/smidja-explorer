package app

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Marking files and folders NSFW (ADR 0079, board 232). A file keeps the
// tag NSFW, which comes with the app; a folder a mark of its own, and what
// is in it counts by where it is. What the window then leaves out is the
// base's (base/nsfw.go).

// The actions of the steps of undo. Their args: on ("true" or "false"), for
// folders the first one's name and how many.
const (
	stepNsfwFiles = "nsfw.files"
	stepNsfwDirs  = "nsfw.dirs"
)

// NsfwService is api.NsfwAPI.
type NsfwService struct{ core *Core }

var _ api.NsfwAPI = (*NsfwService)(nil)

func NewNsfwService(core *Core) *NsfwService { return &NsfwService{core: core} }

// ToggleFiles marks the files, or takes their marks off when every one
// counts already.
func (s *NsfwService) ToggleFiles(ids []int64) (api.NsfwMarked, error) {
	ctx := context.Background()
	k := s.core
	files, err := k.ShownFiles(ctx, conv.Typed[c.FileID](conv.Distinct(ids)))
	if err != nil || len(files) == 0 {
		return api.NsfwMarked{}, storeError(err, errFileUnknown())
	}
	marks, err := k.Lib.NsfwOf(ctx, files)
	if err != nil {
		return api.NsfwMarked{}, storeError(err, errFileUnknown())
	}
	out := api.NsfwMarked{On: len(marks) < len(files)}
	var change []c.FileID
	if out.On {
		change = slices.DeleteFunc(slices.Clone(files), func(f c.FileID) bool { return marks[f].Counts() })
	} else {
		change = slices.DeleteFunc(slices.Clone(files), func(f c.FileID) bool { return !marks[f].Own })
		for _, f := range files {
			if by := marks[f].By; by != 0 {
				out.Stay++
				if out.Folder == nil {
					out.Folder = k.NsfwFolder(ctx, by)
				}
			}
		}
	}
	out.Files = len(change)
	if len(change) == 0 {
		return out, nil
	}
	return out, k.markFiles(ctx, change, out.On)
}

// markFiles puts the tag NSFW on the files, or takes it off, as one step.
func (k *Core) markFiles(ctx context.Context, files []c.FileID, on bool) error {
	tag, err := k.Lib.NsfwTag(ctx)
	if err != nil {
		return tagError(err)
	}
	info := stepOf(stepNsfwFiles, len(files), "on", onOff(on))
	err = k.InStep(ctx, info, func(step c.StepID) error {
		if on {
			return tagError(k.Lib.SetState(ctx, step, files, tag, c.TagConfirmed))
		}
		return tagError(k.Lib.TakeOff(ctx, step, files, tag))
	})
	if err != nil {
		return err
	}
	k.TagsChanged.Add(conv.Plain(files)...)
	k.NsfwChanged.Send()
	return nil
}

// onOff is a switch as a step's arg says it.
func onOff(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// SetDirs marks the folders, or takes their own marks off.
func (s *NsfwService) SetDirs(ids []int64, on bool) (api.NsfwMarked, error) {
	ctx := context.Background()
	k := s.core
	dirs := make([]c.Dir, 0, len(ids))
	for _, id := range conv.Distinct(ids) {
		d, err := k.Dir(ctx, id)
		if err != nil {
			return api.NsfwMarked{}, err
		}
		if d.Parent == 0 {
			return api.NsfwMarked{}, errNsfwDrive(d.Path)
		}
		if d.Nsfw != on {
			dirs = append(dirs, d)
		}
	}
	out := api.NsfwMarked{On: on}
	if len(dirs) == 0 {
		return out, nil
	}
	in, err := k.Lib.QueryIDs(ctx, c.Query{
		Dirs: conv.Map(dirs, func(d c.Dir) c.DirID { return d.ID }), Recursive: true, ShowHidden: k.ShowsHidden(),
	})
	if err != nil {
		return out, storeError(err, errFolderUnknown())
	}
	out.Files = len(in)
	return out, k.markDirs(ctx, dirs, on, len(in))
}

// ShownAbove climbs from each folder to one not hidden. A drive takes no
// mark, so the way up ends there.
func (s *NsfwService) ShownAbove(paths []string) ([]string, error) {
	var all []string
	for _, p := range paths {
		for at := p; ; at = filepath.Dir(at) {
			all = append(all, at)
			if filepath.Dir(at) == at {
				break
			}
		}
	}
	hidden := s.core.HiddenPaths(context.Background(), all...)
	return conv.Map(paths, func(p string) string {
		for hidden[p] && filepath.Dir(p) != p {
			p = filepath.Dir(p)
		}
		return p
	}), nil
}

// markDirs writes the folders' marks as one step.
func (k *Core) markDirs(ctx context.Context, dirs []c.Dir, on bool, files int) error {
	info := stepOf(stepNsfwDirs, files, "on", onOff(on), "name", dirs[0].Name, "folder", dirs[0].Path, "count", strconv.Itoa(len(dirs)))
	err := k.InStep(ctx, info, func(step c.StepID) error {
		ids := conv.Map(dirs, func(d c.Dir) c.DirID { return d.ID })
		return storeError(k.Lib.SetDirsNsfw(ctx, step, ids, on), errFolderUnknown())
	})
	if err == nil {
		k.NsfwChanged.Send()
	}
	return err
}

// nsfwTagged says the marks changed when the tag NSFW is among tags put on
// files or taken off another way: typed, answered in Review, by an
// assistant, by a rule.
func (k *Core) nsfwTagged(ctx context.Context, tags ...c.TagID) {
	if tag, err := k.Lib.NsfwTag(ctx); err == nil && slices.Contains(tags, tag) {
		k.NsfwChanged.Send()
	}
}

// nsfwTurned says the marks changed after an undo or a redo of one.
func (k *Core) nsfwTurned(context.Context, c.UndoResult, map[string]bool) { k.NsfwChanged.Send() }

func errNsfwDrive(path string) error {
	return fail(api.APIInvalid, api.ReasonNsfwDrive, "A drive cannot be marked NSFW: "+path, map[string]string{api.ValuePath: path})
}

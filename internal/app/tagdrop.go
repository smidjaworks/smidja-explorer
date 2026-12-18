package app

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Files dropped onto a tag or a medium (board 104): the app's own files
// are tagged through TagService.Add and SetMedium; files from Explorer only
// where the library has them, found by their paths. No file on disk
// changes.

// ErrNoneInLibrary is a drop on a tag of files the library does not have:
// nothing is tagged. The page said so by the pointer before the drop.
var ErrNoneInLibrary = errors.New("none of the files dropped on the tag is in the library")

// SetMedium makes a medium the files' medium by hand, in place of what it
// was: the tag confirmed on them and every other medium rejected, as a
// pick in review does, one step of undo. Videos among them are left as
// they are: a video is its own medium (ADR 0082 §4).
func (s *TagService) SetMedium(files []int64, tag int64) error {
	ctx := context.Background()
	vocab, err := s.core.Vocabulary(ctx)
	if err != nil {
		return tagError(err)
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return errTagUnknown()
	}
	if t.Type != c.TagMedium {
		return errTagNotMedium(t.Name)
	}
	files, err = s.core.withoutOwnMedium(ctx, files)
	if err != nil {
		return err
	}
	info := s.core.tagStep(ctx, "tags.medium", len(files), tagArg{api.ValueTag, t.ID})
	err = s.core.InStep(ctx, info, func(step c.StepID) error {
		return tagError(s.core.Lib.SettleTags(ctx, step, conv.Typed[c.FileID](files), mediumDecisions(vocab, t.ID)))
	})
	if err != nil {
		return err
	}
	s.core.TagsChanged.Add(files...)
	s.core.MergeDue()
	return nil
}

// withoutOwnMedium are the files that take a medium by tag, those whose kind
// is their medium left out; refused when that is all of them.
func (k *Core) withoutOwnMedium(ctx context.Context, ids []int64) ([]int64, error) {
	files, err := k.Lib.Files(ctx, conv.Typed[c.FileID](ids))
	if err != nil {
		return nil, tagError(err)
	}
	own := map[int64]bool{}
	for _, f := range files {
		if f.Kind.OwnMedium() {
			own[int64(f.ID)] = true
		}
	}
	left := slices.DeleteFunc(slices.Clone(ids), func(id int64) bool { return own[id] })
	if len(left) == 0 && len(ids) > 0 {
		return nil, fail(api.APIInvalid, api.ReasonMediumVideo, "a video is its own medium", nil)
	}
	return left, nil
}

// mediumDecisions confirm one medium and reject every other, in order of ID.
func mediumDecisions(vocab map[c.TagID]c.Tag, chosen c.TagID) []c.TagDecision {
	var out []c.TagDecision
	for id, t := range vocab {
		switch {
		case id == chosen:
			out = append(out, c.TagDecision{Tag: id, State: c.TagConfirmed})
		case t.Type == c.TagMedium:
			out = append(out, c.TagDecision{Tag: id, State: c.TagRejected})
		}
	}
	slices.SortFunc(out, func(a, b c.TagDecision) int { return cmp.Compare(a.Tag, b.Tag) })
	return out
}

// LibraryFiles are the files among the paths that the library has, by ID,
// in the order of the paths: a file on disk with a row in a library
// folder. A folder, a file outside the library or one it has not listed
// is left out; so are the files of a folder that cannot be read.
func (k *Core) LibraryFiles(ctx context.Context, paths []string) []int64 {
	out := []int64{}
	listed := map[string]map[string]c.FileID{}
	for _, p := range paths {
		if id, ok := k.libraryFile(ctx, listed, p); ok {
			out = append(out, int64(id))
		}
	}
	return out
}

// libraryFile is the library's file at a full path, not hidden; each folder
// is listed once into listed.
func (k *Core) libraryFile(ctx context.Context, listed map[string]map[string]c.FileID, p string) (c.FileID, bool) {
	if !filepath.IsAbs(p) {
		return 0, false
	}
	p = filepath.Clean(p)
	dir := filepath.Dir(p)
	names, ok := listed[dir]
	if !ok {
		names = k.libraryNames(ctx, dir)
		listed[dir] = names
	}
	id, ok := names[c.NameKey(filepath.Base(p))]
	return id, ok
}

// libraryNames are the files of a library folder by their name in lower
// case; none for a folder outside the library or one the library lacks.
func (k *Core) libraryNames(ctx context.Context, dir string) map[string]c.FileID {
	d, err := k.Lib.DirByPath(ctx, dir)
	if err != nil || !d.Library || k.HidesDir(d) {
		return nil
	}
	files, err := k.Lib.FileNames(ctx, d.ID)
	if err != nil {
		logger.Error("drop on a tag: the files", "path", d.Path, "err", err)
		return nil
	}
	hidden, err := k.HiddenFiles(ctx, conv.Map(files, func(f c.FileName) c.FileID { return f.ID }))
	if err != nil {
		logger.Error("drop on a tag: the files marked NSFW", "path", d.Path, "err", err)
		return nil
	}
	names := make(map[string]c.FileID, len(files))
	for _, f := range files {
		if hidden[f.ID] {
			continue
		}
		names[c.NameKey(f.Name)] = f.ID
	}
	return names
}

// DroppedOnTag tags the files dragged in from Explorer that the library
// has, or makes the tag their medium; the others are left as they are.
// None in the library is ErrNoneInLibrary.
func (k *Core) DroppedOnTag(ctx context.Context, paths []string, tag int64, medium bool) error {
	files := k.LibraryFiles(ctx, paths)
	if len(files) == 0 {
		return ErrNoneInLibrary
	}
	s := NewTagService(k)
	if medium {
		return s.SetMedium(files, tag)
	}
	return s.Add(files, tag)
}

func errTagNotMedium(name string) error {
	return fail(api.APIInvalid, api.ReasonTagNotMedium, name+" is not a medium", map[string]string{api.ValueName: name})
}

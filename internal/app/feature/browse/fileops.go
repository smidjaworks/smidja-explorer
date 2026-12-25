package browse

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/formats"
	"reflib/internal/transfer"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// FileOpsService is api.FileOpsAPI: renaming and new folders (board 15).
// The disk changes first; the library follows at once, so the listing the
// watch makes afterwards finds nothing to do and the row keeps its tags.
// Nothing here replaces a file (ADR 0033): a taken name is refused.
type FileOpsService struct {
	core *Browser
}

var _ api.FileOpsAPI = (*FileOpsService)(nil)

func NewFileOpsService(core *Browser) *FileOpsService { return &FileOpsService{core: core} }

// maxFreeName is how far NewFolder and a save count looking for a free name.
const maxFreeName = transfer.MaxFreeName

func (s *FileOpsService) CheckName(dir int64, name, current string) (api.NameCheck, error) {
	ctx := s.core.Browse()
	d, err := s.core.Dir(ctx, dir)
	if err != nil {
		return api.NameCheck{}, err
	}
	if check := s.core.Plat.CheckName(name); check.Problem != "" {
		return api.NameCheck{Problem: nameReason(check.Problem), Chars: check.Chars}, nil
	}
	if !c.SameName(name, current) && s.core.Exists(ctx, filepath.Join(d.Path, name)) {
		if s.core.HidesPath(ctx, filepath.Join(d.Path, name)) {
			return api.NameCheck{Problem: api.ReasonNameHidden}, nil
		}
		return api.NameCheck{Problem: api.ReasonNameTaken}, nil
	}
	return api.NameCheck{}, nil
}

// takenError is renameError, which names the thing in the way as hidden
// when it is marked NSFW and not shown.
func (k *Browser) takenError(ctx context.Context, err error, name, to string) error {
	if (errors.Is(err, c.ErrNameTaken) || errors.Is(err, fs.ErrExist)) && k.HidesPath(ctx, to) {
		return apierr.New(api.APIInvalid, api.ReasonNameHidden, "Something hidden here has this name", nil)
	}
	return renameError(err, name)
}

func (s *FileOpsService) NewFolder(parent int64, name string) (api.DirNode, error) {
	ctx := s.core.Owner(c.ByNewFolder)
	d, err := s.core.Dir(ctx, parent)
	if err != nil {
		return api.DirNode{}, err
	}
	if err := s.core.NameError(name); err != nil {
		return api.DirNode{}, err
	}
	path, err := makeFreeDir(ctx, s.core.Files, d.Path, name)
	if err != nil {
		return api.DirNode{}, renameError(err, name)
	}
	made, err := s.core.Lib.EnsureDir(ctx, path)
	if err != nil {
		return api.DirNode{}, apierr.Store(err, apierr.FolderUnknown())
	}
	logger.Info("new folder", "path", path)
	s.core.FileStep(ctx, base.StepOf("file.newFolder", 0, "name", filepath.Base(path)),
		[]c.PathChange{{Kind: c.PathDir, ID: int64(made.ID), After: path, At: time.Now()}})
	return s.core.dirNode(ctx, made)
}

// makeFreeDir makes the folder name in parent, or the first free
// "name (n)" when that is taken, and returns its path.
func makeFreeDir(ctx context.Context, files c.Files, parent, name string) (string, error) {
	for n := 1; n <= maxFreeName; n++ {
		try := name
		if n > 1 {
			try = fmt.Sprintf("%s (%d)", name, n)
		}
		path := filepath.Join(parent, try)
		err := files.MakeDir(ctx, path)
		if !errors.Is(err, c.ErrNameTaken) {
			return path, err
		}
	}
	return "", c.ErrNameTaken
}

func (s *FileOpsService) Rename(file int64, name string) (api.RenamedFile, error) {
	ctx := s.core.Owner(c.ByRename)
	f, path, err := s.core.fileAndPath(ctx, c.FileID(file))
	if err != nil || name == f.Name {
		return api.RenamedFile{Row: s.core.FileRow(f)}, err
	}
	if err := s.core.NameError(name); err != nil {
		return api.RenamedFile{}, err
	}
	at := time.Now()
	parts := s.core.PartPaths(ctx, []string{path})[c.PathKey(path)] // before a listing sees the new name and ends the group
	turned, kept, err := s.core.renameFile(ctx, f, path, name, parts)
	if err != nil {
		return api.RenamedFile{}, err
	}
	to := filepath.Join(filepath.Dir(path), name)
	size, modified := s.core.statOf(ctx, to)
	s.core.FileStep(ctx, base.StepOf("file.rename", 1, "name", f.Name, "newName", name), append([]c.PathChange{
		{Kind: c.PathFile, ID: int64(f.ID), Before: path, After: to, Size: size, Modified: modified, At: at},
	}, turned...))
	f, _, err = s.core.fileAndPath(ctx, f.ID)
	return api.RenamedFile{Row: s.core.FileRow(f), Kept: s.core.listedNames(ctx, kept)}, err
}

// listedNames are the names of the files at paths that the window lists.
func (k *Browser) listedNames(ctx context.Context, paths []string) []string {
	out := []string{}
	for _, p := range paths {
		if name := filepath.Base(p); k.ListsName(name) && !k.HidesPath(ctx, p) {
			out = append(out, name)
		}
	}
	return out
}

// renameFile gives the file at path another name, on disk and in its row,
// and the files that go with it: the parts of the group it leads that are
// given, and the travellers of them all, companions and source files
// (c.Travellers; ADR 0061 §5.4, ADR 0083). It says which parts were
// renamed, for the step of undo, where a traveller needs no mention as it
// always goes with its file; and which kept their names,
// as theirs was taken.
func (k *Browser) renameFile(ctx context.Context, f c.File, path, name string, parts []string) (turned []c.PathChange, kept []string, err error) {
	to := filepath.Join(filepath.Dir(path), name)
	followers := conv.Distinct(append(slices.Clone(parts), k.TravellersOf(ctx, append([]string{path}, parts...))...))
	if err := k.Files.Rename(ctx, path, to); err != nil {
		return nil, nil, k.takenError(ctx, err, f.Name, to)
	}
	logger.Info("renamed", "path", path, "name", name)
	err = k.fileFollows(ctx, path, to, func() error {
		return k.Lib.MoveFile(ctx, f.ID, f.Dir, name, formats.App().KindOf(name))
	})
	if err != nil {
		return nil, nil, k.notRecorded(ctx, filepath.Dir(path), f.Name, err)
	}
	turned, kept = k.renameFollowers(ctx, f.Dir, path, to, followers)
	return turned, kept, nil
}

// renameFollowers gives the files that go with a renamed one the name that
// follows from its new one (c.PartName): each on disk and in its row and
// record. One named otherwise keeps its name, and one whose new name is
// taken stays as it is, in kept.
func (k *Browser) renameFollowers(ctx context.Context, dir c.DirID, from, to string, followers []string) (turned []c.PathChange, kept []string) {
	for _, f := range followers {
		dest := filepath.Join(filepath.Dir(to), c.PartName(filepath.Base(from), filepath.Base(to), filepath.Base(f)))
		if dest == f {
			continue
		}
		at := time.Now()
		if err := k.Files.Rename(ctx, f, dest); err != nil {
			logger.Warn("not renamed with its file", "path", f, "to", filepath.Base(to), "err", err)
			kept = append(kept, f)
			continue
		}
		id := k.companionRow(ctx, dir, f, dest)
		k.writtenFollow(ctx, f, dest)
		if id != 0 && !travelsWith(f, from, followers) {
			size, modified := k.statOf(ctx, dest)
			turned = append(turned, c.PathChange{Kind: c.PathFile, ID: int64(id), Before: f, After: dest, Size: size, Modified: modified, At: at})
		}
	}
	return turned, kept
}

// travelsWith says whether the file at path always goes with the renamed
// file at from or one of the others renamed with it (c.TravellerOf): it
// needs no change of its own in the step, as it goes with its file there
// and back.
func travelsWith(path, from string, followers []string) bool {
	lead, _, ok := c.TravellerOf(path, formats.App().KindOf)
	if !ok {
		return false
	}
	key := c.PathKey(lead)
	return key == c.PathKey(from) || slices.ContainsFunc(followers, func(f string) bool { return c.PathKey(f) == key })
}

// companionRow moves the row of a file renamed with another in its folder, and
// says which it is; 0 when it has none.
func (k *Browser) companionRow(ctx context.Context, dir c.DirID, from, to string) c.FileID {
	rows, err := k.Lib.FilesAt(ctx, []string{from})
	if err != nil || len(rows) == 0 {
		return 0
	}
	name := filepath.Base(to)
	if err := k.Lib.MoveFile(ctx, rows[0].ID, dir, name, formats.App().KindOf(name)); err != nil {
		logger.Error("rename the library row", "path", from, "err", err)
	}
	return rows[0].ID
}

// statOf is the size and the changed time of the file at path; zero when
// it cannot be read.
func (k *Browser) statOf(ctx context.Context, path string) (int64, time.Time) {
	e, err := k.Files.Stat(ctx, path)
	if err != nil {
		return 0, time.Time{}
	}
	return e.Size, e.Changed
}

func (s *FileOpsService) RenameDir(dir int64, name string) (api.DirNode, error) {
	ctx := s.core.Owner(c.ByRename)
	d, err := s.core.Dir(ctx, dir)
	switch {
	case err != nil:
		return api.DirNode{}, err
	case d.Parent == 0:
		return api.DirNode{}, apierr.New(api.APIInvalid, api.ReasonDriveName, "A drive is not renamed here", nil)
	case name == d.Name:
		return s.core.dirNode(ctx, d)
	}
	if err := s.core.NameError(name); err != nil {
		return api.DirNode{}, err
	}
	at := time.Now()
	if err := s.core.renameDir(ctx, d, name); err != nil {
		return api.DirNode{}, err
	}
	s.core.FileStep(ctx, base.StepOf("file.rename", 0, "name", d.Name, "newName", name), []c.PathChange{
		{Kind: c.PathDir, ID: int64(d.ID), Before: d.Path, After: filepath.Join(filepath.Dir(d.Path), name), At: at},
	})
	if d, err = s.core.Dir(ctx, int64(d.ID)); err != nil {
		return api.DirNode{}, err
	}
	return s.core.dirNode(ctx, d)
}

// renameDir gives a folder another name, on disk and in its row, with the
// watches below it stopped while it is renamed.
func (k *Browser) renameDir(ctx context.Context, d c.Dir, name string) error {
	to := filepath.Join(filepath.Dir(d.Path), name)
	resume := k.releaseWatches(ctx, d.Path)
	if err := k.Files.Rename(ctx, d.Path, to); err != nil {
		resume(d.Path)
		return k.takenError(ctx, err, d.Name, to)
	}
	logger.Info("renamed", "path", d.Path, "name", name)
	err := k.dirFollows(ctx, d.Path, to, func() error { return k.Lib.MoveDir(ctx, d.ID, d.Parent, name) })
	resume(to)
	if err != nil {
		return k.notRecorded(ctx, filepath.Dir(d.Path), d.Name, err)
	}
	return nil
}

// RenameRowAt renames the file or folder of a path's row, which must be at
// from. It is for an undo, so a row hidden now is turned as any other.
func (k *Browser) RenameRowAt(ctx context.Context, p c.PathChange, from, name string) error {
	if p.Kind == c.PathDir {
		d, err := k.Lib.Dir(ctx, c.DirID(p.ID))
		if err != nil || c.PathKey(d.Path) != c.PathKey(from) {
			return errors.Join(err, errors.New("the folder's row is elsewhere"))
		}
		return k.renameDir(ctx, d, name)
	}
	files, err := k.Lib.Files(ctx, []c.FileID{c.FileID(p.ID)})
	path, at := k.Lib.Path(ctx, c.FileID(p.ID))
	if err = errors.Join(err, at); err != nil || len(files) == 0 || c.PathKey(path) != c.PathKey(from) {
		return errors.Join(err, errors.New("the file's row is elsewhere"))
	}
	_, _, err = k.renameFile(ctx, files[0], path, name, nil) // the parts renamed with it are changes of their own
	return err
}

// fileAndPath is a file's row and where it is.
func (k *Browser) fileAndPath(ctx context.Context, id c.FileID) (c.File, string, error) {
	f, err := k.File(ctx, id)
	if err != nil {
		return c.File{}, "", err
	}
	path, err := k.FilePath(ctx, int64(id))
	if err != nil {
		return c.File{}, "", err
	}
	return f, path, nil
}

// releaseWatches stops the watches of the library folders at path or below
// it, which could keep the system from renaming it. The function it returns
// starts them again where path now is.
func (k *Browser) releaseWatches(ctx context.Context, path string) func(now string) {
	k.Open.Release(path)
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		logger.Error("read the library folders for a rename", "path", path, "err", err)
	}
	var held []string
	for _, r := range roots {
		if c.Within(r.Path, path) {
			held = append(held, r.Path)
			k.Scans.Drop(r.Path)
		}
	}
	return func(now string) {
		for _, r := range held {
			k.Scans.Queue(now + r[len(path):])
		}
	}
}

// notRecorded is a rename the disk made and the library did not: the folder
// is listed again, which brings the library in step, though the row may
// lose its tags.
func (k *Browser) notRecorded(ctx context.Context, dir, name string, err error) error {
	logger.Warn("library did not follow a rename", "name", name, "folder", dir, "err", err)
	if _, scanErr := k.Scan.ScanDir(ctx, dir); scanErr != nil {
		logger.Error("list the folder again after a rename", "folder", dir, "err", scanErr)
	}
	return apierr.New(api.APIFileSystem, api.ReasonRenameUnrecorded, "Renamed, but the library did not follow",
		map[string]string{api.ValueName: name, api.ValueDetail: err.Error()})
}

// NameError is the error for a name the system does not allow.
func (k *Browser) NameError(name string) error {
	check := k.Plat.CheckName(name)
	if check.Problem == "" {
		return nil
	}
	return apierr.New(api.APIInvalid, nameReason(check.Problem), "This name is not allowed",
		map[string]string{api.ValueName: name, "chars": check.Chars})
}

// nameReason is the API's reason for a problem the platform found.
func nameReason(problem string) string {
	switch problem {
	case c.NameEmpty:
		return api.ReasonNameEmpty
	case c.NameChars:
		return api.ReasonNameChars
	case c.NameEnd:
		return api.ReasonNameEnd
	case c.NameReserved:
		return api.ReasonNameReserved
	case c.NameLong:
		return api.ReasonNameLong
	}
	return api.ReasonRenameFailed
}

// renameError names why the disk refused.
func renameError(err error, name string) error {
	values := map[string]string{api.ValueName: name}
	switch {
	case errors.Is(err, c.ErrAuditUnwritten):
		return apierr.AuditUnwritten()
	case errors.Is(err, c.ErrNameTaken), errors.Is(err, fs.ErrExist):
		return apierr.NameTaken(name)
	case errors.Is(err, c.ErrInUse):
		return apierr.New(api.APIFileSystem, api.ReasonInUse, "Another program has it open", values)
	case errors.Is(err, c.ErrDenied), errors.Is(err, fs.ErrPermission):
		return apierr.New(api.APIFileSystem, api.ReasonRenameDenied, "The system does not allow this change", values)
	}
	values["detail"] = err.Error()
	return apierr.New(api.APIFileSystem, api.ReasonRenameFailed, "The rename failed", values)
}

// CopyUpPlan looks through a folder's subfolders (board 55, panel 2). The
// look ends when the call is cancelled or StopCopyUpPlan is called.
func (s *FileOpsService) CopyUpPlan(ctx context.Context, folder int64) (api.CopyUpPlan, error) {
	return s.core.LookCopyUp(ctx, folder)
}

// StopCopyUpPlan stops the look that runs.
func (s *FileOpsService) StopCopyUpPlan() error {
	s.core.StopLookCopyUp()
	return nil
}

// CopyUp starts the copy of a plan (board 55, panel 3).
func (s *FileOpsService) CopyUp(plan int64, taken string) (int64, error) {
	return s.core.CopyUp(plan, taken)
}

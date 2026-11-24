package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// FileOpsService is api.FileOpsAPI: renaming and new folders (board 15).
// The disk changes first; the library follows at once, so the listing the
// watch makes afterwards finds nothing to do and the row keeps its tags.
// Nothing here replaces a file (ADR 0033): a taken name is refused.
type FileOpsService struct {
	core *Core
}

var _ api.FileOpsAPI = (*FileOpsService)(nil)

func NewFileOpsService(core *Core) *FileOpsService { return &FileOpsService{core: core} }

// maxFreeName is how far NewFolder counts looking for a free name.
const maxFreeName = 999

func (s *FileOpsService) CheckName(dir int64, name, current string) (api.NameCheck, error) {
	ctx := context.Background()
	d, err := s.core.Lib.Dir(ctx, c.DirID(dir))
	if err != nil {
		return api.NameCheck{}, storeError(err, errFolderUnknown())
	}
	if check := s.core.Plat.CheckName(name); check.Problem != "" {
		return api.NameCheck{Problem: nameReason(check.Problem), Chars: check.Chars}, nil
	}
	if !strings.EqualFold(name, current) && exists(filepath.Join(d.Path, name)) {
		return api.NameCheck{Problem: api.ReasonNameTaken}, nil
	}
	return api.NameCheck{}, nil
}

func (s *FileOpsService) NewFolder(parent int64, name string) (api.DirNode, error) {
	ctx := context.Background()
	d, err := s.core.Lib.Dir(ctx, c.DirID(parent))
	if err != nil {
		return api.DirNode{}, storeError(err, errFolderUnknown())
	}
	if err := s.core.nameError(name); err != nil {
		return api.DirNode{}, err
	}
	path, err := makeFreeDir(d.Path, name)
	if err != nil {
		return api.DirNode{}, renameError(err, name)
	}
	made, err := s.core.Lib.EnsureDir(ctx, path)
	if err != nil {
		return api.DirNode{}, err
	}
	log.Printf("new folder: %s", path)
	return s.core.dirNode(ctx, made), nil
}

// makeFreeDir makes the folder name in parent, or the first free
// "name (n)" when that is taken, and returns its path.
func makeFreeDir(parent, name string) (string, error) {
	for n := 1; n <= maxFreeName; n++ {
		try := name
		if n > 1 {
			try = fmt.Sprintf("%s (%d)", name, n)
		}
		path := filepath.Join(parent, try)
		err := os.Mkdir(path, 0o755)
		if !errors.Is(err, fs.ErrExist) {
			return path, err
		}
	}
	return "", c.ErrNameTaken
}

func (s *FileOpsService) Rename(file int64, name string) (api.FileRow, error) {
	ctx := context.Background()
	f, path, err := s.core.fileAndPath(ctx, c.FileID(file))
	if err != nil || name == f.Name {
		return s.core.fileRow(f), err
	}
	if err := s.core.nameError(name); err != nil {
		return api.FileRow{}, err
	}
	to := filepath.Join(filepath.Dir(path), name)
	if err := s.core.Plat.Rename(path, to); err != nil {
		return api.FileRow{}, renameError(err, f.Name)
	}
	log.Printf("rename: %s to %s", path, name)
	if err := s.core.Lib.RenameFile(ctx, f.ID, name, index.KindOf(name)); err != nil {
		return api.FileRow{}, s.core.notRecorded(ctx, filepath.Dir(path), f.Name, err)
	}
	f, _, err = s.core.fileAndPath(ctx, f.ID)
	return s.core.fileRow(f), err
}

func (s *FileOpsService) RenameDir(dir int64, name string) (api.DirNode, error) {
	ctx := context.Background()
	d, err := s.core.Lib.Dir(ctx, c.DirID(dir))
	switch {
	case err != nil:
		return api.DirNode{}, storeError(err, errFolderUnknown())
	case d.Parent == 0:
		return api.DirNode{}, fail(api.APIInvalid, api.ReasonDriveName, "A drive is not renamed here", nil)
	case name == d.Name:
		return s.core.dirNode(ctx, d), nil
	}
	if err := s.core.nameError(name); err != nil {
		return api.DirNode{}, err
	}
	to := filepath.Join(filepath.Dir(d.Path), name)
	resume := s.core.releaseWatches(ctx, d.Path)
	if err := s.core.Plat.Rename(d.Path, to); err != nil {
		resume(d.Path)
		return api.DirNode{}, renameError(err, d.Name)
	}
	log.Printf("rename: %s to %s", d.Path, name)
	err = s.core.Lib.RenameDir(ctx, d.ID, name)
	resume(to)
	if err != nil {
		return api.DirNode{}, s.core.notRecorded(ctx, filepath.Dir(d.Path), d.Name, err)
	}
	d, err = s.core.Lib.Dir(ctx, d.ID)
	return s.core.dirNode(ctx, d), err
}

func (s *FileOpsService) Move(_, _ []int64, _ int64) error { return errNotBuilt() }

func (s *FileOpsService) Copy(_, _ []int64, _ int64) error { return errNotBuilt() }

func (s *FileOpsService) Import(_ []string, _ int64) error { return errNotBuilt() }

// fileAndPath is a file's row and where it is.
func (k *Core) fileAndPath(ctx context.Context, id c.FileID) (c.File, string, error) {
	files, err := k.Lib.Files(ctx, []c.FileID{id})
	if err != nil || len(files) == 0 {
		return c.File{}, "", storeError(err, errFileUnknown())
	}
	path, err := k.Lib.Path(ctx, id)
	if err != nil {
		return c.File{}, "", storeError(err, errFileUnknown())
	}
	return files[0], path, nil
}

// releaseWatches stops the watches of the library folders at path or below
// it, which could keep the system from renaming it. The function it returns
// starts them again where path now is.
func (k *Core) releaseWatches(ctx context.Context, path string) func(now string) {
	k.Open.Release(path)
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		log.Printf("rename %s: library folders: %v", path, err)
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
func (k *Core) notRecorded(ctx context.Context, dir, name string, err error) error {
	log.Printf("rename %s in %s: the library did not follow: %v", name, dir, err)
	if _, scanErr := k.Scan.ScanDir(ctx, dir); scanErr != nil {
		log.Printf("rename: listing %s again: %v", dir, scanErr)
	}
	return fail(api.APIFileSystem, api.ReasonRenameFailed, "Renamed, but the library did not follow",
		map[string]string{"name": name, "detail": err.Error()})
}

// nameError is the error for a name the system does not allow.
func (k *Core) nameError(name string) error {
	check := k.Plat.CheckName(name)
	if check.Problem == "" {
		return nil
	}
	return fail(api.APIInvalid, nameReason(check.Problem), "This name is not allowed",
		map[string]string{"name": name, "chars": check.Chars})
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
	values := map[string]string{"name": name}
	switch {
	case errors.Is(err, c.ErrNameTaken), errors.Is(err, fs.ErrExist):
		return fail(api.APIInvalid, api.ReasonNameTaken, "This name is taken", values)
	case errors.Is(err, c.ErrInUse):
		return fail(api.APIFileSystem, api.ReasonInUse, "Another program has it open", values)
	case errors.Is(err, c.ErrDenied), errors.Is(err, fs.ErrPermission):
		return fail(api.APIFileSystem, api.ReasonRenameDenied, "The system does not allow this change", values)
	}
	values["detail"] = err.Error()
	return fail(api.APIFileSystem, api.ReasonRenameFailed, "The rename failed", values)
}

// exists reports whether there is anything at path.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

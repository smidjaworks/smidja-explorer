//go:build windows

package windows

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"unsafe"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"

	"golang.org/x/sys/windows"
)

// CreateNew makes the part with CREATE_NEW under a name new for this call,
// so a file already there is never opened, let alone emptied. The part is
// held open without sharing until Commit renames it by its handle, without
// replacing, or Abandon marks it deleted by its handle: neither ever acts on
// a name another file could have taken meanwhile (ADR 0050 §1).
func (disk) CreateNew(_ context.Context, path string) (contracts.NewFile, error) {
	if _, err := os.Lstat(path); err == nil {
		return nil, fmt.Errorf("create %s: %w", path, contracts.ErrNameTaken)
	}
	part, err := anyos.PartName(path)
	if err != nil {
		return nil, err
	}
	name, err := winPath(part)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE|windows.DELETE, 0, nil,
		windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", part, renameError(err))
	}
	return &newFile{f: os.NewFile(uintptr(h), part), h: h, path: path}, nil
}

// newFile is a part being written, held by its handle.
type newFile struct {
	mu   sync.Mutex
	f    *os.File
	h    windows.Handle
	path string
	done bool
}

// Write writes to the part; a full drive is ErrDiskFull.
func (n *newFile) Write(p []byte) (int, error) {
	k, err := n.f.Write(p)
	if err != nil {
		err = renameError(err)
	}
	return k, err
}

// Commit flushes the part, then gives it path by its handle; a name taken
// is ErrNameTaken and the part is dropped.
func (n *newFile) Commit() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.done {
		return errors.New("create: the file was committed or abandoned")
	}
	n.done = true
	err := n.f.Sync()
	if err == nil {
		err = renameByHandle(n.h, n.path)
	}
	if err != nil {
		_ = deleteByHandle(n.h)
		_ = n.f.Close()
		return fmt.Errorf("create %s: %w", n.path, err)
	}
	return n.f.Close()
}

// Abandon marks the part deleted by its handle, then closes it.
func (n *newFile) Abandon() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.done {
		return
	}
	n.done = true
	_ = deleteByHandle(n.h)
	_ = n.f.Close()
}

// fileRenameInfo is FILE_RENAME_INFO, its name running on past the struct.
type fileRenameInfo struct {
	replace uint32 // ReplaceIfExists, in a union with Flags
	root    windows.Handle
	length  uint32 // of the name, in bytes
	name    [1]uint16
}

// renameByHandle gives the open file h the name to, never replacing a file
// there: ErrNameTaken.
func renameByHandle(h windows.Handle, to string) error {
	name, err := windows.UTF16FromString(longPath(to))
	if err != nil {
		return err
	}
	chars := len(name) - 1 // without the closing zero
	size := unsafe.Offsetof(fileRenameInfo{}.name) + uintptr(len(name))*2
	buf := make([]uint64, (size+7)/8) // eight-byte aligned
	info := (*fileRenameInfo)(unsafe.Pointer(&buf[0]))
	info.length = uint32(chars * 2)
	copy(unsafe.Slice(&info.name[0], len(name)), name)
	err = windows.SetFileInformationByHandle(h, windows.FileRenameInfo, (*byte)(unsafe.Pointer(info)), uint32(size))
	if err != nil {
		return renameError(err)
	}
	return nil
}

// deleteByHandle marks the open file h to be deleted when it is closed.
func deleteByHandle(h windows.Handle) error {
	del := byte(1) // FILE_DISPOSITION_INFO.DeleteFile
	return windows.SetFileInformationByHandle(h, windows.FileDispositionInfo, &del, 1)
}

// ReplaceOwn writes the part as CreateNew does. Its Commit opens the file
// at path without sharing, so nothing changes it meanwhile, checks its MD5,
// gives it a part name of its own by its handle, gives the new part path,
// and only then marks the old one deleted by its handle; when the new part
// cannot take path, the old file takes it back (ADR 0061 §5.4).
func (disk) ReplaceOwn(_ context.Context, path, md5 string) (contracts.NewFile, error) {
	part, err := anyos.PartName(path)
	if err != nil {
		return nil, err
	}
	name, err := winPath(part)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE|windows.DELETE, 0, nil,
		windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("replace %s: %w", part, renameError(err))
	}
	return &ownFile{newFile: newFile{f: os.NewFile(uintptr(h), part), h: h, path: path}, md5: md5}, nil
}

// ownFile is a part that replaces a file of the app's own on Commit.
type ownFile struct {
	newFile
	md5 string
}

// Commit puts the part in the place of the file at path, while that is
// the file the app wrote.
func (n *ownFile) Commit() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.done {
		return errors.New("replace: the file was committed or abandoned")
	}
	n.done = true
	err := n.f.Sync()
	if err == nil {
		err = swapOwn(n.h, n.path, n.md5)
	}
	if err != nil {
		_ = deleteByHandle(n.h)
		_ = n.f.Close()
		return fmt.Errorf("replace %s: %w", n.path, err)
	}
	return n.f.Close()
}

// swapOwn gives the open part h the name path in place of the file there,
// which must have the MD5 want.
func swapOwn(h windows.Handle, path, want string) error {
	name, err := winPath(path)
	if err != nil {
		return err
	}
	old, err := windows.CreateFile(name, windows.GENERIC_READ|windows.DELETE, 0, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return fs.ErrNotExist
		}
		return renameError(err)
	}
	f := os.NewFile(uintptr(old), path)
	defer func() { _ = f.Close() }()
	if err := plainFile(old); err != nil {
		return err
	}
	if sum, err := anyos.MD5Of(f); err != nil || sum != want {
		return errors.Join(contracts.ErrChangedSince, err)
	}
	aside, err := anyos.PartName(path)
	if err != nil {
		return err
	}
	if err := renameByHandle(old, aside); err != nil {
		return err
	}
	if err := renameByHandle(h, path); err != nil {
		return errors.Join(err, renameByHandle(old, path))
	}
	// The new file has its name now; the old one under its part name
	// goes when its handle closes. Should the system refuse, a part of the
	// app's own is left, never a file of anyone else's.
	_ = deleteByHandle(old)
	return nil
}

// plainFile refuses a file the system marks read-only, a folder or a
// link: the app writes over none of them.
func plainFile(h windows.Handle) error {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return err
	}
	const not = windows.FILE_ATTRIBUTE_READONLY | windows.FILE_ATTRIBUTE_DIRECTORY | windows.FILE_ATTRIBUTE_REPARSE_POINT
	if info.FileAttributes&not != 0 {
		return contracts.ErrDenied
	}
	return nil
}

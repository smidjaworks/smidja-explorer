//go:build windows

package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"unsafe"

	"reflib/internal/contracts"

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
	part, err := partName(path)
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

func (n *newFile) Write(p []byte) (int, error) { return n.f.Write(p) }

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

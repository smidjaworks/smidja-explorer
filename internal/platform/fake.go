// Package platform holds the OS-specific operations, one file per operating
// system. Fake is the stand-in for tests: it answers from fields the test
// sets and records what it was asked to do.
package platform

import (
	"bytes"
	"image"
	"image/png"
	"sync"
	"time"

	"reflib/internal/contracts"
)

// Fake is a contracts.Platform with no operating system behind it. The zero
// value is not usable; call NewFake.
type Fake struct {
	mu sync.Mutex

	// What the fake answers with. Set these before use.
	Now        contracts.Activity          // returned by Activity
	Origins    map[string]contracts.Origin // by path
	Created    map[string]time.Time        // by path; a missing path gives the zero time
	DriveKinds map[string]string           // by path prefix; no match gives "fixed"
	PlaceList  []contracts.Place           // returned by Places
	DataFolder string                      // returned by DataDir
	WatchErr   error                       // returned by Watch when set, as by a system without watching
	RenameErr  error                       // returned by Rename when set, as when a file is in use
	Err        error                       // returned by every method when set

	// What the fake was asked to do.
	Trashed  []string
	Revealed []string
	Opened   []string
	Lowered  []int
	Bound    []int
	Renamed  [][2]string // from, to

	watches map[string]func(contracts.FolderChange) // armed watches, by lower-case root
	trees   map[string]bool                         // whether each watch takes the folders below
}

var _ contracts.Platform = (*Fake)(nil)

func NewFake() *Fake {
	return &Fake{
		Now:        contracts.Activity{GPUUtil: -1, GPUMemFreeMB: -1},
		Origins:    map[string]contracts.Origin{},
		Created:    map[string]time.Time{},
		DriveKinds: map[string]string{},
		watches:    map[string]func(contracts.FolderChange){},
		trees:      map[string]bool{},
	}
}

// Watch arms a watch that reports only what a test plays with Change.
func (f *Fake) Watch(root string, tree bool, changed func(contracts.FolderChange)) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	if f.WatchErr != nil {
		return nil, f.WatchErr
	}
	key := contracts.PathKey(root)
	f.watches[key] = changed
	f.trees[key] = tree
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.watches, key)
		delete(f.trees, key)
	}, nil
}

// Watching reports whether a watch of root is armed, and whether it takes
// the folders below.
func (f *Fake) Watching(root string) (on, tree bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := contracts.PathKey(root)
	_, on = f.watches[key]
	return on, f.trees[key]
}

// Change plays a change to the watch of root, as the system would report
// it. It reports whether such a watch was armed.
func (f *Fake) Change(root string, ch contracts.FolderChange) bool {
	f.mu.Lock()
	changed := f.watches[contracts.PathKey(root)]
	f.mu.Unlock()
	if changed == nil {
		return false
	}
	changed(ch)
	return true
}

func (f *Fake) ReadOrigin(path string) (contracts.Origin, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.Origins[path]
	return o, ok, f.Err
}

func (f *Fake) Places() ([]contracts.Place, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]contracts.Place(nil), f.PlaceList...), f.Err
}

func (f *Fake) Activity([]int) (contracts.Activity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Now, f.Err
}

func (f *Fake) LowerPriority(pid int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Lowered = append(f.Lowered, pid)
	return f.Err
}

// FileIcon returns a fixed one-pixel PNG.
func (f *Fake) FileIcon(string, int) ([]byte, error) {
	return append([]byte(nil), onePixelPNG...), f.Err
}

func (f *Fake) Trash(paths []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Trashed = append(f.Trashed, paths...)
	return nil
}

func (f *Fake) CreatedTime(path string) (time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Created[path], f.Err
}

func (f *Fake) RevealInFileManager(path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Revealed = append(f.Revealed, path)
	return f.Err
}

// Open records the path; it starts nothing.
func (f *Fake) Open(path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Opened = append(f.Opened, path)
	return nil
}

func (f *Fake) DataDir() (string, error) { return f.DataFolder, f.Err }

// DriveKind answers from the longest matching prefix in DriveKinds.
func (f *Fake) DriveKind(path string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	kind, best := "fixed", -1
	for prefix, k := range f.DriveKinds {
		if len(prefix) > best && len(path) >= len(prefix) && path[:len(prefix)] == prefix {
			kind, best = k, len(prefix)
		}
	}
	return kind, f.Err
}

func (f *Fake) BindLifetime(pid int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Bound = append(f.Bound, pid)
	return f.Err
}

var onePixelPNG = func() []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		panic(err)
	}
	return b.Bytes()
}()

// CheckName applies the rules of Windows, so tests see what the owner sees.
func (f *Fake) CheckName(name string) contracts.NameCheck { return windowsName(name) }

// Rename renames on the real disk, refusing a taken name, and records it.
// RenameErr, when set, is returned instead and nothing is renamed.
func (f *Fake) Rename(from, to string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if f.RenameErr != nil {
		return f.RenameErr
	}
	if err := renameChecked(from, to); err != nil {
		return err
	}
	f.Renamed = append(f.Renamed, [2]string{from, to})
	return nil
}

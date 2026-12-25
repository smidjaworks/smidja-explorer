package platformtest

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"
)

// FakeFiles is a contracts.Files that keeps its files in memory and records
// every call with the actor its context carries (ADR 0050 §12). Paths are
// matched without regard to case, as on Windows. The zero value is not
// usable; call NewFakeFiles.
type FakeFiles struct {
	mu      sync.Mutex
	nodes   map[string]*fakeNode // by contracts.PathKey
	bin     []fakeBinItem
	watches map[string]func(contracts.FolderChange)
	parts   int

	// What the fake answers with. Set these before use.
	Origins map[string]contracts.Origin // by path
	Err     error                       // returned by every method that returns one, when set

	calls []FakeCall
}

// FakeCall is one call FakeFiles took: the op as the file log names it
// (ADR 0050 §3), its paths, and who asked.
type FakeCall struct {
	Op    string
	Path  string
	To    string // for a rename, copy or move
	Actor contracts.Actor
	Named bool // whether the context named the actor
}

type fakeNode struct {
	path      string
	dir, link bool
	target    string
	data      []byte
	changed   time.Time
	created   time.Time
	readOnly  bool
}

type fakeBinItem struct {
	node *fakeNode
	at   time.Time
}

var _ contracts.Files = (*FakeFiles)(nil)

// NewFakeFiles is an empty FakeFiles.
func NewFakeFiles() *FakeFiles {
	return &FakeFiles{
		nodes:   map[string]*fakeNode{},
		watches: map[string]func(contracts.FolderChange){},
		Origins: map[string]contracts.Origin{},
	}
}

// Calls is every call taken so far, oldest first.
func (f *FakeFiles) Calls() []FakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// AddRoot makes a folder from nothing, with every folder above it: where a
// test's files go.
func (f *FakeFiles) AddRoot(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		if f.nodes[contracts.PathKey(p)] == nil {
			f.nodes[contracts.PathKey(p)] = &fakeNode{path: p, dir: true, changed: time.Now(), created: time.Now()}
		}
		if filepath.Dir(p) == p {
			return
		}
	}
}

// AddLink makes a link at path to target, which is not followed.
func (f *FakeFiles) AddLink(path, target string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nodes[contracts.PathKey(path)] = &fakeNode{path: filepath.Clean(path), link: true, dir: true, target: target, changed: time.Now()}
}

// SetReadOnly gives the file or folder at path the read-only mark, or
// takes it off; it does nothing when nothing is there.
func (f *FakeFiles) SetReadOnly(path string, on bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if n := f.node(path); n != nil {
		n.readOnly = on
	}
}

// record notes a call; the lock is held.
func (f *FakeFiles) record(ctx context.Context, op, path, to string) {
	a, named := contracts.ActorOf(ctx)
	f.calls = append(f.calls, FakeCall{Op: op, Path: path, To: to, Actor: a, Named: named})
}

// begin takes the lock and records the call; it returns ErrNoActor for a
// context that names no actor, else the error set for every method.
func (f *FakeFiles) begin(ctx context.Context, op, path, to string) error {
	f.mu.Lock()
	f.record(ctx, op, path, to)
	if err := named(ctx, op, path); err != nil {
		return err
	}
	return f.Err
}

func (f *FakeFiles) node(path string) *fakeNode { return f.nodes[contracts.PathKey(path)] }

// lookup is the node at path, or fs.ErrNotExist.
func (f *FakeFiles) lookup(op, path string) (*fakeNode, error) {
	if n := f.node(path); n != nil {
		return n, nil
	}
	return nil, &fs.PathError{Op: op, Path: path, Err: fs.ErrNotExist}
}

// parentIsDir says whether path's folder is there, for a new entry.
func (f *FakeFiles) parentIsDir(op, path string) error {
	if p := f.node(filepath.Dir(path)); p == nil || !p.dir || p.link {
		return &fs.PathError{Op: op, Path: path, Err: fs.ErrNotExist}
	}
	return nil
}

// free is nil when nothing has path's name, ErrNameTaken otherwise.
func (f *FakeFiles) free(op, path string) error {
	if f.node(path) != nil {
		return fmt.Errorf("%s %s: %w", op, path, contracts.ErrNameTaken)
	}
	return f.parentIsDir(op, path)
}

// children are the nodes right below dir.
func (f *FakeFiles) children(dir string) []*fakeNode {
	key := contracts.PathKey(dir)
	var out []*fakeNode
	for _, n := range f.nodes {
		if contracts.PathKey(filepath.Dir(n.path)) == key && contracts.PathKey(n.path) != key {
			out = append(out, n)
		}
	}
	return out
}

func (n *fakeNode) entry() contracts.Entry {
	return contracts.Entry{
		Name: filepath.Base(n.path), Path: n.path, Size: int64(len(n.data)),
		Changed: n.changed, Created: n.created, Dir: n.dir && !n.link, Link: n.link, Target: n.target,
		ReadOnly: n.readOnly,
	}
}

// List reads a folder's entries, or ctx's error once ctx has ended.
func (f *FakeFiles) List(ctx context.Context, dir string) ([]contracts.Entry, error) {
	err := f.begin(ctx, "list", dir, "")
	defer f.mu.Unlock()
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	return f.list(dir)
}

// list reads a folder; the lock is held.
func (f *FakeFiles) list(dir string) ([]contracts.Entry, error) {
	d, err := f.lookup("list", dir)
	if err != nil {
		return nil, err
	}
	if !d.dir || d.link {
		return nil, &fs.PathError{Op: "list", Path: dir, Err: fs.ErrInvalid}
	}
	var out []contracts.Entry
	for _, n := range f.children(dir) {
		out = append(out, n.entry())
	}
	return out, nil
}

func (f *FakeFiles) Stat(ctx context.Context, path string) (contracts.Entry, error) {
	err := f.begin(ctx, "stat", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return contracts.Entry{}, err
	}
	n, err := f.lookup("stat", path)
	if err != nil {
		return contracts.Entry{}, err
	}
	return n.entry(), nil
}

func (f *FakeFiles) Walk(ctx context.Context, root string, visit func(contracts.Entry) error) error {
	if err := f.begin(ctx, "walk", root, ""); err != nil {
		f.mu.Unlock()
		return err
	}
	f.mu.Unlock()
	return anyos.WalkWith(ctx, root, func(_ context.Context, dir string) ([]contracts.Entry, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.list(dir)
	}, visit)
}

func (f *FakeFiles) Open(ctx context.Context, path string) (contracts.ReadFile, error) {
	err := f.begin(ctx, "open", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	n, err := f.lookup("open", path)
	if err != nil {
		return nil, err
	}
	if n.dir {
		return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrInvalid}
	}
	return &fakeReadFile{Reader: bytes.NewReader(slices.Clone(n.data)), e: n.entry()}, nil
}

func (f *FakeFiles) ReadOrigin(ctx context.Context, path string) (contracts.Origin, bool, error) {
	err := f.begin(ctx, "origin", path, "")
	defer f.mu.Unlock()
	o, ok := f.Origins[path]
	return o, ok, err
}

// Watch arms a watch that reports only what a test plays with Change.
func (f *FakeFiles) Watch(ctx context.Context, root string, _ bool, changed func(contracts.FolderChange)) (func(), error) {
	err := f.begin(ctx, "watch", root, "")
	defer f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	key := contracts.PathKey(root)
	f.watches[key] = changed
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.watches, key)
	}, nil
}

// Change plays a change to the watch of root, and reports whether one was
// armed.
func (f *FakeFiles) Change(root string, ch contracts.FolderChange) bool {
	f.mu.Lock()
	changed := f.watches[contracts.PathKey(root)]
	f.mu.Unlock()
	if changed == nil {
		return false
	}
	changed(ch)
	return true
}

func (f *FakeFiles) HandOver(ctx context.Context, path string) {
	err := f.begin(ctx, "hand-over", path, "")
	f.mu.Unlock()
	mustName(err)
}

func (f *FakeFiles) MakeDir(ctx context.Context, path string) error {
	err := f.begin(ctx, "mkdir", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	if err := f.free("mkdir", path); err != nil {
		return err
	}
	now := time.Now()
	f.nodes[contracts.PathKey(path)] = &fakeNode{path: filepath.Clean(path), dir: true, changed: now, created: now}
	return nil
}

func (f *FakeFiles) Rename(ctx context.Context, from, to string) error {
	err := f.begin(ctx, "rename", from, to)
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	n, err := f.lookup("rename", from)
	if err != nil {
		return err
	}
	if there := f.node(to); there != nil && there != n {
		return fmt.Errorf("rename %s to %s: %w", from, to, contracts.ErrNameTaken)
	}
	if err := f.parentIsDir("rename", to); err != nil {
		return err
	}
	f.moveTree(n, filepath.Clean(to))
	return nil
}

// moveTree gives n the path to, and everything below it the same change.
func (f *FakeFiles) moveTree(n *fakeNode, to string) {
	from := n.path
	var moving []*fakeNode
	for _, m := range f.nodes {
		if m == n || (n.dir && !n.link && contracts.Within(m.path, from) && m.path != from) {
			moving = append(moving, m)
		}
	}
	for _, m := range moving {
		delete(f.nodes, contracts.PathKey(m.path))
	}
	for _, m := range moving {
		m.path = to + m.path[len(from):]
		f.nodes[contracts.PathKey(m.path)] = m
	}
}

func (f *FakeFiles) CopyFile(ctx context.Context, from, to string, progress func(done int64) bool) error {
	err := f.begin(ctx, "copy", from, to)
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	n, err := f.fileToMove("copy", from, to, progress)
	if err != nil {
		return err
	}
	f.nodes[contracts.PathKey(to)] = &fakeNode{
		path: filepath.Clean(to), data: slices.Clone(n.data), changed: n.changed, created: time.Now(),
	}
	return nil
}

func (f *FakeFiles) MoveFile(ctx context.Context, from, to string, progress func(done int64) bool) error {
	err := f.begin(ctx, "move", from, to)
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	n, err := f.fileToMove("move", from, to, progress)
	if err != nil {
		return err
	}
	f.moveTree(n, filepath.Clean(to))
	return nil
}

// fileToMove checks a copy or move: a file at from, to free, and progress
// letting it go on.
func (f *FakeFiles) fileToMove(op, from, to string, progress func(done int64) bool) (*fakeNode, error) {
	n, err := f.lookup(op, from)
	if err != nil {
		return nil, err
	}
	if n.dir {
		return nil, &fs.PathError{Op: op, Path: from, Err: fs.ErrInvalid}
	}
	if err := f.free(op, to); err != nil {
		return nil, err
	}
	if progress != nil && !progress(int64(len(n.data))) {
		return nil, fmt.Errorf("%s %s to %s: %w", op, from, to, contracts.ErrCancelled)
	}
	return n, nil
}

func (f *FakeFiles) RemoveEmptyDir(ctx context.Context, path string) error {
	err := f.begin(ctx, "rmdir", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	n, err := f.lookup("rmdir", path)
	if err != nil {
		return err
	}
	if !n.dir || n.link {
		return &fs.PathError{Op: "rmdir", Path: path, Err: fs.ErrInvalid}
	}
	if len(f.children(path)) > 0 {
		return fmt.Errorf("remove %s: %w", path, contracts.ErrNotEmpty)
	}
	delete(f.nodes, contracts.PathKey(path))
	return nil
}

// Trash checks every path first, then moves them all to the bin it keeps.
func (f *FakeFiles) Trash(ctx context.Context, paths []string) error {
	err := f.begin(ctx, "trash", strings.Join(paths, "|"), "")
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	for _, p := range paths {
		n, err := f.lookup("trash", p)
		if err != nil {
			return err
		}
		if n.dir {
			return fmt.Errorf("trash %s: %w", p, contracts.ErrNotAFile)
		}
	}
	for _, p := range paths {
		n := f.node(p)
		delete(f.nodes, contracts.PathKey(p))
		f.bin = append(f.bin, fakeBinItem{node: n, at: time.Now()})
	}
	return nil
}

// Restore puts back the newest file Trash took from path at after or later.
func (f *FakeFiles) Restore(ctx context.Context, path string, after time.Time) error {
	err := f.begin(ctx, "restore", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	at := -1
	for i, item := range f.bin {
		if contracts.PathKey(item.node.path) == contracts.PathKey(path) && !item.at.Before(after) {
			at = i
		}
	}
	if at < 0 {
		return fmt.Errorf("restore %s: %w", path, contracts.ErrNotInBin)
	}
	if err := f.free("restore", path); err != nil {
		return err
	}
	n := f.bin[at].node
	f.nodes[contracts.PathKey(n.path)] = n
	f.bin = slices.Delete(f.bin, at, at+1)
	return nil
}

// RestoreAll is Restore of each item.
func (f *FakeFiles) RestoreAll(ctx context.Context, items []contracts.Binned) []error {
	return anyos.RestoreEach(ctx, f, items)
}

func (f *FakeFiles) CreateNew(ctx context.Context, path string) (contracts.NewFile, error) {
	err := f.begin(ctx, "create", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := f.free("create", path); err != nil {
		return nil, err
	}
	f.parts++
	part := &fakeNode{path: fmt.Sprintf("%s.%d.part", filepath.Clean(path), f.parts), changed: time.Now(), created: time.Now()}
	f.nodes[contracts.PathKey(part.path)] = part
	return &fakeNewFile{f: f, ctx: ctx, part: part, path: filepath.Clean(path)}, nil
}

// ReplaceOwn makes a part as CreateNew does; its Commit puts it in the
// place of the file at path while that has the MD5 given.
func (f *FakeFiles) ReplaceOwn(ctx context.Context, path, md5 string) (contracts.NewFile, error) {
	err := f.begin(ctx, "replace", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	f.parts++
	part := &fakeNode{path: fmt.Sprintf("%s.%d.part", filepath.Clean(path), f.parts), changed: time.Now(), created: time.Now()}
	f.nodes[contracts.PathKey(part.path)] = part
	return &fakeNewFile{f: f, ctx: ctx, part: part, path: filepath.Clean(path), own: md5, replace: true}, nil
}

func (f *FakeFiles) OpenWithSystem(ctx context.Context, path string) error {
	err := f.begin(ctx, "open-with", path, "")
	defer f.mu.Unlock()
	if err != nil {
		return err
	}
	_, err = f.lookup("open-with", path)
	return err
}

func (f *FakeFiles) Reveal(ctx context.Context, path string) error {
	err := f.begin(ctx, "reveal", path, "")
	f.mu.Unlock()
	return err
}

// Icon is a fixed one-pixel PNG.
func (f *FakeFiles) Icon(ctx context.Context, name string, _ int) ([]byte, error) {
	err := f.begin(ctx, "icon", name, "")
	f.mu.Unlock()
	return slices.Clone(onePixelPNG), err
}

// fakeNewFile is a part FakeFiles.CreateNew made.
type fakeNewFile struct {
	f    *FakeFiles
	ctx  context.Context
	part *fakeNode
	path string
	done bool
	// replace says the part goes over the file at path, which must have
	// the MD5 own (ReplaceOwn).
	replace bool
	own     string
}

func (n *fakeNewFile) Write(p []byte) (int, error) {
	n.f.mu.Lock()
	defer n.f.mu.Unlock()
	n.part.data = append(n.part.data, p...)
	n.part.changed = time.Now()
	return len(p), nil
}

func (n *fakeNewFile) Commit() error {
	n.f.mu.Lock()
	defer n.f.mu.Unlock()
	n.f.record(n.ctx, "commit", n.path, "")
	if n.done {
		return fmt.Errorf("create %s: committed or abandoned", n.path)
	}
	n.done = true
	if err := n.place(); err != nil {
		delete(n.f.nodes, contracts.PathKey(n.part.path))
		return err
	}
	if n.replace {
		delete(n.f.nodes, contracts.PathKey(n.path))
	}
	n.f.moveTree(n.part, n.path)
	return nil
}

// place says why the part may not take its path: a name taken for a new
// file; nothing there, or a file of other content, for one replacing.
func (n *fakeNewFile) place() error {
	old := n.f.node(n.path)
	switch {
	case !n.replace && old != nil:
		return fmt.Errorf("create %s: %w", n.path, contracts.ErrNameTaken)
	case !n.replace:
		return nil
	case old == nil:
		return fmt.Errorf("replace %s: %w", n.path, fs.ErrNotExist)
	case old.dir || old.link || old.readOnly:
		return fmt.Errorf("replace %s: %w", n.path, contracts.ErrDenied)
	}
	sum := md5.Sum(old.data)
	if hex.EncodeToString(sum[:]) != n.own {
		return fmt.Errorf("replace %s: %w", n.path, contracts.ErrChangedSince)
	}
	return nil
}

func (n *fakeNewFile) Abandon() {
	n.f.mu.Lock()
	defer n.f.mu.Unlock()
	n.f.record(n.ctx, "abandon", n.path, "")
	if n.done {
		return
	}
	n.done = true
	if n.f.node(n.part.path) == n.part {
		delete(n.f.nodes, contracts.PathKey(n.part.path))
	}
}

// fakeReadFile is a file FakeFiles.Open opened.
type fakeReadFile struct {
	*bytes.Reader
	e contracts.Entry
}

func (r *fakeReadFile) Close() error               { return nil }
func (r *fakeReadFile) Stat() (fs.FileInfo, error) { return fakeInfo{r.e}, nil }

// fakeInfo is an Entry as an fs.FileInfo.
type fakeInfo struct{ e contracts.Entry }

func (i fakeInfo) Name() string       { return i.e.Name }
func (i fakeInfo) Size() int64        { return i.e.Size }
func (i fakeInfo) ModTime() time.Time { return i.e.Changed }
func (i fakeInfo) IsDir() bool        { return i.e.Dir }
func (i fakeInfo) Sys() any           { return nil }

func (i fakeInfo) Mode() fs.FileMode {
	if i.e.Dir {
		return fs.ModeDir | 0o755
	}
	return 0o644
}

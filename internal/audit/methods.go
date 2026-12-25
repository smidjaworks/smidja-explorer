package audit

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The methods of contracts.Files, each recorded under the op the log names
// it by (ADR 0050 §3). A test walks the interface to see none is missed.

func (w *audited) List(ctx context.Context, dir string) (out []c.Entry, err error) {
	err = w.read(ctx, "list", at{path: dir}, func() (int64, error) {
		out, err = w.inner.List(ctx, dir)
		return int64(len(out)), err
	})
	return out, err
}

func (w *audited) Stat(ctx context.Context, path string) (out c.Entry, err error) {
	err = w.read(ctx, "stat", at{path: path}, func() (int64, error) {
		out, err = w.inner.Stat(ctx, path)
		return 0, err
	})
	return out, err
}

func (w *audited) Walk(ctx context.Context, root string, visit func(c.Entry) error) error {
	return w.read(ctx, "walk", at{path: root}, func() (int64, error) {
		var n int64
		err := w.inner.Walk(ctx, root, func(e c.Entry) error { n++; return visit(e) })
		return n, err
	})
}

func (w *audited) Open(ctx context.Context, path string) (out c.ReadFile, err error) {
	err = w.read(ctx, "open", at{path: path}, func() (int64, error) {
		out, err = w.inner.Open(ctx, path)
		if err != nil {
			return 0, err
		}
		if w.level() == ReadsOff {
			return 0, nil
		}
		if st, serr := out.Stat(); serr == nil {
			return st.Size(), nil // the bytes opened, for the counted reads
		}
		return 0, nil
	})
	return out, err
}

func (w *audited) ReadOrigin(ctx context.Context, path string) (o c.Origin, ok bool, err error) {
	err = w.read(ctx, "origin", at{path: path}, func() (int64, error) {
		o, ok, err = w.inner.ReadOrigin(ctx, path)
		return 0, err
	})
	return o, ok, err
}

func (w *audited) Watch(ctx context.Context, root string, tree bool, changed func(c.FolderChange)) (stop func(), err error) {
	err = w.read(ctx, "watch", at{path: root}, func() (int64, error) {
		stop, err = w.inner.Watch(ctx, root, tree, changed)
		return 0, err
	})
	return stop, err
}

func (w *audited) HandOver(ctx context.Context, path string) {
	_ = w.read(ctx, "hand-over", at{path: path}, func() (int64, error) {
		w.inner.HandOver(ctx, path)
		return 0, nil
	})
}

func (w *audited) Icon(ctx context.Context, name string, size int) (out []byte, err error) {
	err = w.read(ctx, "icon", at{path: name}, func() (int64, error) {
		out, err = w.inner.Icon(ctx, name, size)
		return 0, err
	})
	return out, err
}

func (w *audited) MakeDir(ctx context.Context, path string) error {
	return w.change(ctx, "mkdir", at{path: path}, false, func() (int64, error) {
		return 0, w.inner.MakeDir(ctx, path)
	})
}

// Rename is written as a rename when the name changes in its folder, and as
// a move when the file goes to another folder: a move on one drive is one
// rename, and the log says what the owner sees happen (ADR 0050's line of a
// transfer's move).
func (w *audited) Rename(ctx context.Context, from, to string) error {
	return w.change(ctx, renameOp(from, to), at{from: from, to: to}, false, func() (int64, error) {
		return 0, w.inner.Rename(ctx, from, to)
	})
}

// renameOp is "rename" within a folder, "move" into another.
func renameOp(from, to string) string {
	if filepath.Dir(filepath.Clean(from)) == filepath.Dir(filepath.Clean(to)) {
		return "rename"
	}
	return "move"
}

func (w *audited) CopyFile(ctx context.Context, from, to string, progress func(done int64) bool) error {
	return w.change(ctx, "copy", at{from: from, to: to}, false, func() (int64, error) {
		return moved(ctx, w.inner.CopyFile, from, to, progress)
	})
}

func (w *audited) MoveFile(ctx context.Context, from, to string, progress func(done int64) bool) error {
	return w.change(ctx, "move", at{from: from, to: to}, false, func() (int64, error) {
		return moved(ctx, w.inner.MoveFile, from, to, progress)
	})
}

// moved runs a copy or move, keeping the bytes its progress last heard of.
func moved(ctx context.Context, op func(context.Context, string, string, func(int64) bool) error,
	from, to string, progress func(done int64) bool,
) (int64, error) {
	var size int64
	err := op(ctx, from, to, func(done int64) bool {
		size = done
		return progress == nil || progress(done)
	})
	return size, err
}

func (w *audited) RemoveEmptyDir(ctx context.Context, path string) error {
	return w.change(ctx, "rmdir", at{path: path}, false, func() (int64, error) {
		return 0, w.inner.RemoveEmptyDir(ctx, path)
	})
}

func (w *audited) Trash(ctx context.Context, paths []string) error {
	return w.change(ctx, "trash", at{paths: paths}, true, func() (int64, error) {
		return 0, w.inner.Trash(ctx, paths)
	})
}

func (w *audited) Restore(ctx context.Context, path string, after time.Time) error {
	return w.change(ctx, "restore", at{path: path}, true, func() (int64, error) {
		return 0, w.inner.Restore(ctx, path, after)
	})
}

// RestoreAll is one change with every path, as Trash is. A change that may
// not be recorded puts nothing back: each item has its error.
func (w *audited) RestoreAll(ctx context.Context, items []c.Binned) (errs []error) {
	paths := conv.Map(items, func(it c.Binned) string { return it.Path })
	err := w.change(ctx, "restore", at{paths: paths}, true, func() (int64, error) {
		errs = w.inner.RestoreAll(ctx, items)
		return 0, errors.Join(errs...)
	})
	if errs == nil {
		errs = conv.Map(items, func(c.Binned) error { return err })
	}
	return errs
}

func (w *audited) OpenWithSystem(ctx context.Context, path string) error {
	return w.change(ctx, "open-with", at{path: path, handedOff: true}, false, func() (int64, error) {
		return 0, w.inner.OpenWithSystem(ctx, path)
	})
}

func (w *audited) Reveal(ctx context.Context, path string) error {
	return w.change(ctx, "reveal", at{path: path, handedOff: true}, false, func() (int64, error) {
		return 0, w.inner.Reveal(ctx, path)
	})
}

func (w *audited) CreateNew(ctx context.Context, path string) (out c.NewFile, err error) {
	err = w.change(ctx, "create", at{path: path}, false, func() (int64, error) {
		out, err = w.inner.CreateNew(ctx, path)
		return 0, err
	})
	if err != nil {
		return nil, err
	}
	return &newFile{w: w, ctx: ctx, inner: out, path: path}, nil
}

// ReplaceOwn is recorded as a create is, under its own op: its commit is
// the line before and after the app's own file is written over (ADR 0061
// §5.4).
func (w *audited) ReplaceOwn(ctx context.Context, path, md5 string) (out c.NewFile, err error) {
	err = w.change(ctx, "replace", at{path: path}, false, func() (int64, error) {
		out, err = w.inner.ReplaceOwn(ctx, path, md5)
		return 0, err
	})
	if err != nil {
		return nil, err
	}
	return &newFile{w: w, ctx: ctx, inner: out, path: path}, nil
}

// newFile records the commit or abandon of a file CreateNew or ReplaceOwn
// made.
type newFile struct {
	w     *audited
	ctx   context.Context
	inner c.NewFile
	path  string
	size  int64
}

func (n *newFile) Write(p []byte) (int, error) {
	k, err := n.inner.Write(p)
	n.size += int64(k)
	return k, err
}

// Commit is refused, and the part dropped, when its begin line cannot be
// written: the file never takes its name unrecorded.
func (n *newFile) Commit() error {
	refused := true
	err := n.w.change(n.ctx, "commit", at{path: n.path}, false, func() (int64, error) {
		refused = false
		return n.size, n.inner.Commit()
	})
	if refused && err != nil {
		n.inner.Abandon()
	}
	return err
}

// Abandon drops the part even when its line cannot be written: the part is
// the app's own, made by this call.
func (n *newFile) Abandon() {
	ran := false
	_ = n.w.change(n.ctx, "abandon", at{path: n.path}, false, func() (int64, error) {
		ran = true
		n.inner.Abandon()
		return 0, nil
	})
	if !ran {
		n.inner.Abandon()
	}
}

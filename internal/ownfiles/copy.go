// Package ownfiles copies the app's own files: the databases of the data
// folder, and in the tools the build's and the scratch folders' files. It
// is never used for a file of the owner's, which goes through
// contracts.Files and the file log (ADR 0050). It imports nothing from this
// module.
package ownfiles

import (
	"io"
	"os"
	"path/filepath"
)

// CopyOptions say how Copy writes.
type CopyOptions struct {
	// Exclusive refuses a file already at the target; without it the file
	// there is replaced.
	Exclusive bool
	// MakeDirs makes the target's folder first.
	MakeDirs bool
	// Progress, when set, is told the bytes of each piece copied.
	Progress func(n int64)
}

// Copy copies the file at from to to, written through to the disk before
// it returns.
func Copy(from, to string, o CopyOptions) (err error) {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }() // read only
	if o.MakeDirs {
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if o.Exclusive {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	out, err := os.OpenFile(to, flags, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	var src io.Reader = in
	if o.Progress != nil {
		src = &counting{r: in, step: o.Progress}
	}
	if _, err = io.Copy(out, src); err != nil {
		return err
	}
	return out.Sync()
}

// counting is a reader that says how many bytes went through it.
type counting struct {
	r    io.Reader
	step func(n int64)
}

func (r *counting) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if n > 0 {
		r.step(int64(n))
	}
	return n, err
}

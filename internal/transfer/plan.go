package transfer

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	c "reflib/internal/contracts"
)

type stepKind int

const (
	stepFile  stepKind = iota // copy or move one file
	stepMkdir                 // make a folder the files below it go into
	stepWhole                 // move a whole folder by one rename
	stepTidy                  // remove the folders a walked move emptied
)

type step struct {
	kind    stepKind
	from    string
	to      string
	size    int64 // a file's bytes; a whole folder's bytes
	files   int   // a whole folder's files
	mod     time.Time
	asked   bool     // the name was taken when planned: counted as a clash
	auto    bool     // a copy into its own folder: a free name without asking
	emptied []string // stepTidy: the folders, deepest first
}

// plan is the work of a request, with what is known before it starts.
type plan struct {
	steps   []step
	files   int
	bytes   int64
	clashes int
	failed  []Failure
}

func makePlan(r Request) plan {
	var p plan
	for _, src := range r.Sources {
		p.add(r, filepath.Clean(src))
	}
	return p
}

// add plans one source.
func (p *plan) add(r Request, src string) {
	info, err := os.Lstat(src)
	if err != nil {
		p.failed = append(p.failed, Failure{Path: src, Code: CodeGone})
		return
	}
	to := filepath.Join(r.Dest, filepath.Base(src))
	home := c.PathKey(filepath.Dir(src)) == c.PathKey(r.Dest)
	if home && r.Op == Move {
		return // it is already there
	}
	switch {
	case info.IsDir() && c.Within(r.Dest, src):
		p.failed = append(p.failed, Failure{Path: src, Code: CodeIntoItself})
	case info.IsDir():
		p.addDir(r.Op, src, to, home)
	case info.Mode().IsRegular():
		p.addFile(step{kind: stepFile, from: src, to: to, size: info.Size(), mod: info.ModTime(), auto: home})
	default:
		p.failed = append(p.failed, Failure{Path: src, Code: CodeFailed})
	}
}

func (p *plan) addFile(s step) {
	if !s.auto {
		if there, err := os.Lstat(s.to); err == nil && there.Mode().IsRegular() {
			s.asked = true
			p.clashes++
		}
	}
	p.steps = append(p.steps, s)
	p.files++
	p.bytes += s.size
}

// addDir plans a folder: one rename for a move to a free name, or else a
// walk that makes each folder and takes each file, merging with a folder
// of the same name that is there.
func (p *plan) addDir(op Op, src, to string, home bool) {
	if home || isFile(to) {
		to = freeName(to)
	}
	if op == Move && !exists(to) {
		files, bytes := count(src)
		p.steps = append(p.steps, step{kind: stepWhole, from: src, to: to, files: files, size: bytes})
		p.files += files
		p.bytes += bytes
		return
	}
	p.walk(op, src, to)
}

// walk plans a folder file by file. A move ends by removing the folders it
// emptied.
func (p *plan) walk(op Op, src, to string) {
	var dirs []string
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			p.failed = append(p.failed, Failure{Path: path, Code: codeOf(err)})
			return nil
		}
		dest := filepath.Join(to, strings.TrimPrefix(path, src))
		switch {
		case d.IsDir():
			p.steps = append(p.steps, step{kind: stepMkdir, from: path, to: dest})
			dirs = append(dirs, path)
		case d.Type().IsRegular():
			info, err := d.Info()
			if err != nil {
				p.failed = append(p.failed, Failure{Path: path, Code: codeOf(err)})
				return nil
			}
			p.addFile(step{kind: stepFile, from: path, to: dest, size: info.Size(), mod: info.ModTime()})
		default:
			p.failed = append(p.failed, Failure{Path: path, Code: CodeFailed})
		}
		return nil
	})
	if err != nil {
		p.failed = append(p.failed, Failure{Path: src, Code: codeOf(err)})
	}
	if op == Move {
		reverse(dirs)
		p.steps = append(p.steps, step{kind: stepTidy, from: src, emptied: dirs})
	}
}

// count is the files below a folder and their bytes.
func count(dir string) (files int, bytes int64) {
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				files++
				bytes += info.Size()
			}
		}
		return nil
	})
	return files, bytes
}

// freeName is the first of "name (2).ext", "name (3).ext" that is free.
func freeName(path string) string {
	dir, base := filepath.Split(path)
	ext := filepath.Ext(base)
	if info, err := os.Lstat(path); err == nil && info.IsDir() {
		ext = ""
	}
	stem := strings.TrimSuffix(base, ext)
	for n := 2; ; n++ {
		p := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, n, ext))
		if !exists(p) {
			return p
		}
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func isFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && !info.IsDir()
}

func reverse(s []string) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

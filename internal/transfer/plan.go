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
	for i, src := range r.Sources {
		p.add(r.Op, filepath.Clean(src), target(r, i))
	}
	return p
}

// target is where the source at index i goes.
func target(r Request, i int) string {
	if i < len(r.To) && r.To[i] != "" {
		return filepath.Clean(r.To[i])
	}
	return filepath.Join(r.Dest, filepath.Base(filepath.Clean(r.Sources[i])))
}

// add plans one source, going to to.
func (p *plan) add(op Op, src, to string) {
	info, err := os.Lstat(src)
	if err != nil {
		p.failed = append(p.failed, Failure{Path: src, To: to, Code: CodeGone})
		return
	}
	home := c.PathKey(filepath.Dir(src)) == c.PathKey(filepath.Dir(to))
	if home && op == Move {
		return // it is already there
	}
	switch {
	case info.IsDir() && intoItself(filepath.Dir(to), src):
		p.failed = append(p.failed, Failure{Path: src, Code: CodeIntoItself})
	case info.IsDir():
		p.addDir(op, src, to, home)
	case info.Mode().IsRegular():
		p.addFile(step{kind: stepFile, from: src, to: to, size: info.Size(), mod: info.ModTime(), auto: home})
	default:
		p.failed = append(p.failed, Failure{Path: src, To: to, Code: CodeFailed})
	}
}

// intoItself says whether the folder dest is the folder src or lies below
// it, by its spelling or through a junction or a symbolic link.
func intoItself(dest, src string) bool {
	return c.Within(dest, src) || c.Within(realPath(dest, maxLinks), realPath(src, maxLinks))
}

// maxLinks is how many links realPath follows before it gives up: a loop.
const maxLinks = 16

// realPath is path with each junction or symbolic link on the way followed
// to the folder it names. What cannot be read is left as it is spelled.
func realPath(path string, left int) string {
	for dir := path; left > 0; {
		if info, err := os.Lstat(dir); err == nil && info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			if named, ok := linkTarget(dir); ok {
				rest, _ := filepath.Rel(dir, path)
				return realPath(filepath.Join(named, rest), left-1)
			}
		}
		up := filepath.Dir(dir)
		if up == dir {
			break
		}
		dir = up
	}
	return path
}

// linkTarget is the absolute path a link at dir names.
func linkTarget(dir string) (string, bool) {
	t, err := os.Readlink(dir)
	if err != nil {
		return "", false
	}
	if !filepath.IsAbs(t) {
		t = filepath.Join(filepath.Dir(dir), t)
	}
	return filepath.Clean(t), true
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
		dest := filepath.Join(to, strings.TrimPrefix(path, src))
		if err != nil {
			p.failed = append(p.failed, Failure{Path: path, To: dest, Code: codeOf(err)})
			return nil
		}
		switch {
		case d.IsDir():
			p.steps = append(p.steps, step{kind: stepMkdir, from: path, to: dest})
			dirs = append(dirs, path)
		case d.Type().IsRegular():
			info, err := d.Info()
			if err != nil {
				p.failed = append(p.failed, Failure{Path: path, To: dest, Code: codeOf(err)})
				return nil
			}
			p.addFile(step{kind: stepFile, from: path, to: dest, size: info.Size(), mod: info.ModTime()})
		default:
			p.failed = append(p.failed, Failure{Path: path, To: dest, Code: CodeFailed})
		}
		return nil
	})
	if err != nil {
		p.failed = append(p.failed, Failure{Path: src, To: to, Code: codeOf(err)})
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

// isDir says whether a folder is at path, through a link too.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

package transfer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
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
	// followers are the files that go where the file goes (companions.go).
	followers []follower
	top       bool // a file the request names itself, not one of a folder walked
	stayed    bool // a move to another drive that left the source: a copy now
}

// plan is the work of a request, with what is known before it starts.
type plan struct {
	look
	steps   []step
	files   int
	bytes   int64
	clashes int
	failed  []Failure
	named   bool            // only the files named go: what was left out was left out on purpose
	planned map[string]bool // the files' targets, by c.PathKey: a second one there is a clash too
}

// look reads the disk for a transfer: through the owner's files, under the
// actor of its run (ADR 0050).
type look struct {
	ctx  context.Context
	disk c.Files
	// stopped says the transfer was cancelled: its plan is made no further.
	// nil for a look that no cancel ends.
	stopped func() bool
}

// over says the transfer was cancelled, or the engine is closing: what is
// planned so far is not all, and none of it is done.
func (lk look) over() bool {
	return lk.ctx.Err() != nil || (lk.stopped != nil && lk.stopped())
}

// makePlan plans a request. partsOf names the parts of the groups some files
// lead (Library.Parts); it is not asked for a transfer that undoes one,
// whose sources are all it moves. A plan cut short by a cancel (over) is not
// to be used.
func makePlan(lk look, r Request, partsOf func(files []string) map[string][]string) plan {
	p := plan{look: lk, named: r.Kind == KindCopyUp || r.Kind == KindImport}
	for _, d := range r.Dirs {
		p.steps = append(p.steps, step{kind: stepMkdir, to: filepath.Clean(d)})
	}
	for i, src := range r.Sources {
		if p.over() {
			return p
		}
		p.add(r.Op, filepath.Clean(src), target(r, i))
	}
	var parts map[string][]string
	if files := p.filesOf(); !r.Undoing && len(files) > 0 {
		parts = partsOf(files)
	}
	if p.over() {
		return p
	}
	p.attachFollowers(parts)
	return p
}

// filesOf are the files planned one by one.
func (p *plan) filesOf() []string {
	var out []string
	for _, st := range p.steps {
		if st.kind == stepFile {
			out = append(out, st.from)
		}
	}
	return out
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
	e, err := p.stat(src)
	if err != nil {
		p.failed = append(p.failed, Failure{Path: src, To: to, Code: CodeGone})
		return
	}
	home := c.PathKey(filepath.Dir(src)) == c.PathKey(filepath.Dir(to))
	if home && op == Move {
		return // it is already there
	}
	switch {
	case e.Dir && p.intoItself(filepath.Dir(to), src):
		p.failed = append(p.failed, Failure{Path: src, Code: CodeIntoItself})
	case e.Dir:
		p.addDir(op, src, to, home)
	case !e.Link:
		p.addFile(step{kind: stepFile, from: src, to: to, size: e.Size, mod: e.Changed, auto: home, top: true})
	default:
		p.failed = append(p.failed, Failure{Path: src, To: to, Code: CodeFailed})
	}
}

// intoItself says whether the folder dest is the folder src or lies below
// it, by its spelling or through a junction or a symbolic link.
func (lk look) intoItself(dest, src string) bool {
	return c.Within(dest, src) || c.Within(lk.realPath(dest, maxLinks), lk.realPath(src, maxLinks))
}

// maxLinks is how many links realPath follows before it gives up: a loop.
const maxLinks = 16

// realPath is path with each junction or symbolic link on the way followed
// to the folder it names. What cannot be read is left as it is spelled.
func (lk look) realPath(path string, left int) string {
	for dir := path; left > 0; {
		if e, err := lk.stat(dir); err == nil && e.Link && e.Target != "" {
			named := e.Target
			if !filepath.IsAbs(named) {
				named = filepath.Join(filepath.Dir(dir), named)
			}
			rest, _ := filepath.Rel(dir, path)
			return lk.realPath(filepath.Join(filepath.Clean(named), rest), left-1)
		}
		up := filepath.Dir(dir)
		if up == dir {
			break
		}
		dir = up
	}
	return path
}

func (p *plan) addFile(s step) {
	if !s.auto {
		key := c.PathKey(s.to)
		if p.planned[key] || p.takenByFile(s.to) {
			s.asked = true
			p.clashes++
		}
		if p.planned == nil {
			p.planned = map[string]bool{}
		}
		p.planned[key] = true
	}
	p.steps = append(p.steps, s)
	p.files++
	p.bytes += s.size
}

// takenByFile says a file is at path.
func (p *plan) takenByFile(path string) bool {
	there, err := p.stat(path)
	return err == nil && !there.Dir && !there.Link
}

// addDir plans a folder: one rename for a move to a free name, or else a
// walk that makes each folder and takes each file, merging with a folder
// of the same name that is there.
func (p *plan) addDir(op Op, src, to string, home bool) {
	if home || p.isFile(to) {
		free, err := p.freeName(to)
		if err != nil {
			p.failed = append(p.failed, Failure{Path: src, To: to, Code: codeOf(err)})
			return
		}
		to = free
	}
	if op == Move && !p.exists(to) {
		files, bytes := p.count(src)
		p.steps = append(p.steps, step{kind: stepWhole, from: src, to: to, files: files, size: bytes})
		p.files += files
		p.bytes += bytes
		return
	}
	p.walk(op, src, to)
}

// walk plans a folder file by file, the folder first. A move ends by
// removing the folders it emptied.
func (p *plan) walk(op Op, src, to string) {
	p.steps = append(p.steps, step{kind: stepMkdir, from: src, to: to})
	dirs := []string{src}
	p.tree(src, func(e c.Entry) {
		dest := filepath.Join(to, strings.TrimPrefix(e.Path, src))
		switch {
		case e.Dir:
			p.steps = append(p.steps, step{kind: stepMkdir, from: e.Path, to: dest})
			dirs = append(dirs, e.Path)
		case !e.Link:
			p.addFile(step{kind: stepFile, from: e.Path, to: dest, size: e.Size, mod: e.Changed})
		default:
			p.failed = append(p.failed, Failure{Path: e.Path, To: dest, Code: CodeFailed})
		}
	}, func(dir string, err error) {
		p.failed = append(p.failed, Failure{Path: dir, To: filepath.Join(to, strings.TrimPrefix(dir, src)), Code: codeOf(err)})
	})
	if op == Move {
		slices.Reverse(dirs)
		p.steps = append(p.steps, step{kind: stepTidy, from: src, emptied: dirs})
	}
}

// tree visits every entry below dir in the order of their names, each
// folder before what it holds, a link not followed. A folder that cannot
// be listed is told to unread, and the walk goes on beside it. It ends at the
// next entry once the transfer is over.
func (lk look) tree(dir string, visit func(c.Entry), unread func(dir string, err error)) {
	entries, err := lk.disk.List(lk.ctx, dir)
	if err != nil {
		unread(dir, err)
		return
	}
	slices.SortFunc(entries, func(a, b c.Entry) int { return strings.Compare(a.Name, b.Name) })
	for _, e := range entries {
		if lk.over() {
			return
		}
		visit(e)
		if e.Dir && !e.Link {
			lk.tree(e.Path, visit, unread)
		}
	}
}

// count is the files below a folder and their bytes.
func (lk look) count(dir string) (files int, bytes int64) {
	lk.tree(dir, func(e c.Entry) {
		if !e.Dir && !e.Link {
			files++
			bytes += e.Size
		}
	}, func(string, error) {})
	return files, bytes
}

// MaxFreeName is how far FreeName counts: "name (999).ext" is the last
// name tried.
const MaxFreeName = 999

// FreeName is path when nothing is there, or else the first of
// "name (2).ext", "name (3).ext", ... up to "name (limit).ext" that is free;
// a folder's name is counted whole, without an extension. An error reading
// a name other than "not there" is returned, and c.ErrNameTaken when every
// name up to limit is taken.
func FreeName(ctx context.Context, files c.Files, path string, limit int) (string, error) {
	there, err := files.Stat(ctx, path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	dir, base := filepath.Split(path)
	ext := filepath.Ext(base)
	if there.Dir {
		ext = ""
	}
	stem := strings.TrimSuffix(base, ext)
	for n := 2; n <= limit; n++ {
		p := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, n, ext))
		_, err := files.Stat(ctx, p)
		if errors.Is(err, fs.ErrNotExist) {
			return p, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", c.ErrNameTaken
}

// freeName is FreeName on the disk the transfer looks at.
func (lk look) freeName(path string) (string, error) {
	return FreeName(lk.ctx, lk.disk, path, MaxFreeName)
}

// stat reads the entry at path, a link as a link.
func (lk look) stat(path string) (c.Entry, error) { return lk.disk.Stat(lk.ctx, path) }

func (lk look) exists(path string) bool {
	_, err := lk.stat(path)
	return err == nil
}

func (lk look) isFile(path string) bool {
	e, err := lk.stat(path)
	return err == nil && !e.Dir
}

// isDir says whether a folder is at path, or a link, which may name one.
func (lk look) isDir(path string) bool {
	e, err := lk.stat(path)
	return err == nil && (e.Dir || e.Link)
}

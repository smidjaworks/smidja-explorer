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
	// Of the folders, by c.PathKey: shared are the targets two or more of
	// the sources have in common, wanted every name a source goes to,
	// folders those planned so far, instead the free name taken where a file
	// has the target, and going what the walked moves take, by its path now.
	shared  map[string]bool
	wanted  map[string]bool
	folders map[string]bool
	instead map[string]string
	going   map[string]bool
}

// newPlan is a plan of nothing yet.
func newPlan(lk look) plan {
	return plan{
		look: lk, planned: map[string]bool{}, shared: map[string]bool{},
		wanted: map[string]bool{}, folders: map[string]bool{}, instead: map[string]string{}, going: map[string]bool{},
	}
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
	p := newPlan(lk)
	p.named = r.Kind == KindCopyUp || r.Kind == KindImport
	p.findShared(r)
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

// findShared finds the targets two or more source folders have in common:
// they become one folder there, and each is taken file by file, so files of
// one name are asked about and an undo knows which came from where.
func (p *plan) findShared(r Request) {
	from := map[string][]string{}
	for i, src := range r.Sources {
		key := c.PathKey(target(r, i))
		p.wanted[key] = true
		if !slices.ContainsFunc(from[key], func(s string) bool { return c.PathKey(s) == c.PathKey(src) }) {
			from[key] = append(from[key], src)
		}
	}
	for key, sources := range from {
		if len(sources) < 2 {
			continue
		}
		dirs := 0
		for _, src := range sources {
			if e, err := p.stat(filepath.Clean(src)); err == nil && e.Dir {
				dirs++
			}
		}
		p.shared[key] = dirs > 1
	}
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
		if !p.folders[key] { // else it takes a free name: the folder is there by then
			p.planned[key] = true
		}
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
// of the same name that is there, or that another source makes there. One
// that lies in a folder walked already goes with it.
func (p *plan) addDir(op Op, src, to string, home bool) {
	if op == Move && p.going[c.PathKey(src)] {
		return
	}
	shared := p.shared[c.PathKey(to)]
	at, err := p.dirAt(to, home)
	if err != nil {
		p.failed = append(p.failed, Failure{Path: src, To: to, Code: codeOf(err)})
		return
	}
	to = at
	if op == Move && !shared && !p.exists(to) {
		files, bytes := p.count(src)
		p.folders[c.PathKey(to)] = true
		p.steps = append(p.steps, step{kind: stepWhole, from: src, to: to, files: files, size: bytes})
		p.files += files
		p.bytes += bytes
		return
	}
	p.walk(op, src, to)
}

// dirAt is where a source folder that is to go to to goes: a free name in its
// own folder (home) or beside a file that has the name, else to itself.
func (p *plan) dirAt(to string, home bool) (string, error) {
	switch {
	case home:
		return p.freeDir(to)
	case p.fileHas(to, p.isFile):
		return p.besideFile(to)
	}
	return to, nil
}

// freeDir is the first free name after to for a folder: free on the disk,
// and not where another source goes. A folder's name is counted whole
// ("v1.2 (2)"): what follows its last dot is no extension.
func (p *plan) freeDir(to string) (string, error) {
	free, err := freeNameBut(p.ctx, p.disk, to, "", MaxFreeName, func(path string) bool {
		key := c.PathKey(path)
		return p.wanted[key] || p.planned[key]
	})
	if err == nil {
		p.wanted[c.PathKey(free)] = true
	}
	return free, err
}

// besideFile is the name of a folder that is to go where a file is, or will
// be by then: a free one, the same for every folder that is to go there.
func (p *plan) besideFile(to string) (string, error) {
	key := c.PathKey(to)
	if at, ok := p.instead[key]; ok {
		return at, nil
	}
	free, err := p.freeDir(to)
	if err == nil {
		p.instead[key] = free
	}
	return free, err
}

// walk plans a folder file by file, the folder first. A move ends by
// removing the folders it emptied.
func (p *plan) walk(op Op, src, to string) {
	p.steps = append(p.steps, step{kind: stepMkdir, from: src, to: to})
	p.folders[c.PathKey(to)] = true
	p.going[c.PathKey(src)] = op == Move
	dirs := []string{src}
	at := map[string]string{c.PathKey(src): to} // where each folder's entries go
	p.tree(src, func(e c.Entry) {
		key := c.PathKey(e.Path)
		up, ok := at[c.PathKey(filepath.Dir(e.Path))]
		if !ok || (op == Move && p.going[key]) {
			return // an earlier walk of the plan takes it, or its folder
		}
		p.going[key] = op == Move
		dest := filepath.Join(up, e.Name)
		if e.Dir {
			dest = p.dirBelow(dest)
			at[key] = dest
			dirs = append(dirs, e.Path)
		}
		p.addEntry(e, dest)
	}, func(dir string, err error) {
		if to, ok := at[c.PathKey(dir)]; ok {
			p.failed = append(p.failed, Failure{Path: dir, To: to, Code: codeOf(err)})
		}
	})
	if op == Move {
		slices.Reverse(dirs)
		p.steps = append(p.steps, step{kind: stepTidy, from: src, emptied: dirs})
	}
}

// fileHas says whether a folder that is to go to to finds a file there: one
// planned before it, or one onDisk sees.
func (p *plan) fileHas(to string, onDisk func(path string) bool) bool {
	key := c.PathKey(to)
	return !p.folders[key] && (p.planned[key] || onDisk(to))
}

// dirBelow is where a folder met in a walk goes: to, or a free name beside
// the file that has it.
func (p *plan) dirBelow(to string) string {
	if !p.fileHas(to, p.takenByFile) {
		return to
	}
	free, err := p.besideFile(to)
	if err != nil {
		return to // it fails as it is made
	}
	return free
}

// addEntry plans an entry met in a walk, going to dest.
func (p *plan) addEntry(e c.Entry, dest string) {
	switch {
	case e.Dir:
		p.folders[c.PathKey(dest)] = true
		p.steps = append(p.steps, step{kind: stepMkdir, from: e.Path, to: dest})
	case !e.Link:
		p.addFile(step{kind: stepFile, from: e.Path, to: dest, size: e.Size, mod: e.Changed})
	default:
		p.failed = append(p.failed, Failure{Path: e.Path, To: dest, Code: CodeFailed})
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

// FreeName is a file's path when nothing is there, or else the first of
// "name (2).ext", "name (3).ext", ... up to "name (limit).ext" that is free,
// whatever has the name: a file or a folder. An error reading a name other
// than "not there" is returned, and c.ErrNameTaken when every name up to
// limit is taken.
func FreeName(ctx context.Context, files c.Files, path string, limit int) (string, error) {
	return freeNameBut(ctx, files, path, filepath.Ext(path), limit, func(string) bool { return false })
}

// freeNameBut is FreeName that counts before the ending ext, and passes over
// the names used says are spoken for, though nothing is there yet.
func freeNameBut(ctx context.Context, files c.Files, path, ext string, limit int, used func(path string) bool) (string, error) {
	stem, at := strings.TrimSuffix(path, ext), path
	for n := 2; ; n++ {
		if !used(at) {
			_, err := files.Stat(ctx, at)
			if errors.Is(err, fs.ErrNotExist) {
				return at, nil
			}
			if err != nil {
				return "", err
			}
		}
		if n > limit {
			return "", c.ErrNameTaken
		}
		at = fmt.Sprintf("%s (%d)%s", stem, n, ext)
	}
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

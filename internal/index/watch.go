package index

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// The part of the watcher that is the same on every system (ADR 0037): the
// platform reports which folders changed, this gathers the reports and
// lists those folders again once they have been quiet for a moment.

// Watcher arms a watch of a folder tree; contracts.Files is one.
type Watcher interface {
	Watch(ctx context.Context, root string, tree bool, changed func(c.FolderChange)) (stop func(), err error)
}

// Refresh is what a watch gathered: the folders to list again.
type Refresh struct {
	Root  string
	All   bool     // changes were lost: walk the whole root again
	Ended bool     // the watch stopped by itself; nothing more comes from it
	Trees []string // folders that appeared: walk each with everything below
	Dirs  []string // folders whose entries changed: list each again
}

// maxWait is how many settle times changes that keep coming may wait
// before they are handed on anyway.
const maxWait = 5

// Watch gathers the changes of one platform watch and hands them on: once
// no change has come for the settle time, and while changes keep coming, at
// least every five settle times. The settle time also keeps a file that is
// still being written from being listed many times over.
type Watch struct {
	stopPlat func()
	quit     chan struct{}
	done     chan struct{}
	poke     chan struct{}
	once     sync.Once

	mu    sync.Mutex
	root  string
	all   bool
	ended bool
	trees map[string]string // by lower-case path
	dirs  map[string]string
}

// StartWatch arms a watch of root: with tree, of everything below it too.
// apply is called with each batch, from one goroutine, one call at a time;
// after a batch that says Ended it is not called again.
func StartWatch(ctx context.Context, plat Watcher, root string, tree bool, settle time.Duration, apply func(Refresh)) (*Watch, error) {
	w := &Watch{
		root: c.CleanDirPath(root), quit: make(chan struct{}), done: make(chan struct{}), poke: make(chan struct{}, 1),
		trees: map[string]string{}, dirs: map[string]string{},
	}
	stop, err := plat.Watch(ctx, w.root, tree, w.add)
	if err != nil {
		return nil, err
	}
	w.stopPlat = stop
	go w.loop(settle, apply)
	return w, nil
}

// Stop ends the watch and returns once apply is not running and will not
// be called again. It may be called more than once, but not from apply.
func (w *Watch) Stop() {
	w.once.Do(func() {
		close(w.quit)
		w.stopPlat()
		<-w.done
	})
}

// add takes one change from the platform.
func (w *Watch) add(ch c.FolderChange) {
	w.mu.Lock()
	key := c.PathKey(ch.Dir)
	keep := func(set map[string]string) { // the first spelling stays
		if _, ok := set[key]; !ok {
			set[key] = ch.Dir
		}
	}
	switch {
	case ch.Lost:
		w.all = true
	case ch.New:
		keep(w.trees)
	default:
		keep(w.dirs)
	}
	w.ended = w.ended || ch.Ended
	w.mu.Unlock()
	select {
	case w.poke <- struct{}{}:
	default:
	}
}

func (w *Watch) loop(settle time.Duration, apply func(Refresh)) {
	defer close(w.done)
	quiet := time.NewTimer(time.Hour)
	quiet.Stop()
	var first time.Time
	for {
		select {
		case <-w.quit:
			return
		case <-w.poke:
			if first.IsZero() {
				first = time.Now()
			}
			quiet.Reset(min(settle, max(time.Until(first.Add(maxWait*settle)), 0)))
		case <-quiet.C:
			first = time.Time{}
			r := w.take()
			apply(r)
			if r.Ended {
				return
			}
		}
	}
}

// take hands on what was gathered and starts afresh. A folder inside one
// that is walked is left out: the walk lists it.
func (w *Watch) take() Refresh {
	w.mu.Lock()
	defer w.mu.Unlock()
	r := Refresh{Root: w.root, All: w.all, Ended: w.ended}
	if !r.All {
		r.Trees = outermost(w.trees)
		for _, d := range sorted(w.dirs) {
			if !inAny(d, r.Trees) {
				r.Dirs = append(r.Dirs, d)
			}
		}
	}
	w.all, w.trees, w.dirs = false, map[string]string{}, map[string]string{}
	return r
}

func sorted(set map[string]string) []string {
	out := make([]string, 0, len(set))
	for _, p := range set {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Compare(c.PathKey(a), c.PathKey(b)) })
	return out
}

// outermost leaves out the folders that lie inside another of the set.
func outermost(set map[string]string) []string {
	var out []string
	for _, p := range sorted(set) {
		if !inAny(p, out) {
			out = append(out, p)
		}
	}
	return out
}

func inAny(path string, roots []string) bool {
	for _, r := range roots {
		if c.Within(path, r) {
			return true
		}
	}
	return false
}

// Refreshed is what a refresh listed: the folders it listed again, those
// of them it found changed in more than the metadata files beside the
// pictures (Due: the work that follows a listing looks at them again),
// and how many files it added to the library, as Progress.Added counts
// them.
type Refreshed struct {
	Dirs  []c.DirID
	Due   []c.DirID
	Added int
}

// Refresh lists again what a watch gathered and says what it listed. A
// folder that is gone by now, cannot be read, lies outside the root or
// below a hidden folder is passed over: the listing of its parent takes
// care of it.
func (s *Scanner) Refresh(ctx context.Context, r Refresh) (Refreshed, error) {
	var out Refreshed
	if r.All {
		p, err := s.ScanTree(ctx, r.Root, nil)
		out.Added = p.Added
		return out, err
	}
	for _, dir := range r.Dirs {
		if err := s.refreshDir(ctx, r.Root, dir, &out); err != nil {
			return out, err
		}
	}
	for _, dir := range r.Trees {
		if err := s.refreshTree(ctx, r.Root, dir, &out); err != nil {
			return out, err
		}
	}
	return out, nil
}

// take reports whether a gathered folder is listed as it is: not passed
// over, and not taken care of by a change of its exclusion.
func (s *Scanner) take(ctx context.Context, root, dir string, out *Refreshed) (bool, error) {
	if s.passOver(ctx, root, dir) {
		return false, nil
	}
	done, err := s.markChanged(ctx, root, dir, out)
	return !done && err == nil, err
}

// refreshDir lists one folder again, unless it is passed over.
func (s *Scanner) refreshDir(ctx context.Context, root, dir string, out *Refreshed) error {
	if ok, err := s.take(ctx, root, dir, out); !ok {
		return err
	}
	l, err := s.scanDir(ctx, dir)
	if err != nil {
		if IsPathError(err) {
			return nil
		}
		return err
	}
	out.Dirs = append(out.Dirs, l.dir)
	if l.due {
		out.Due = append(out.Due, l.dir)
	}
	out.Added += l.added
	return nil
}

// refreshTree walks one folder with everything below it again.
func (s *Scanner) refreshTree(ctx context.Context, root, dir string, out *Refreshed) error {
	if ok, err := s.take(ctx, root, dir, out); !ok {
		return err
	}
	p, err := s.ScanTree(ctx, dir, nil)
	out.Added += p.Added
	if err != nil && !errors.Is(err, ErrRootUnreadable) {
		return err
	}
	return nil
}

// markChanged looks at the folders from below the root down to dir. At
// the first one whose exclusion differs from its mark, because a .ignore
// file came or went, it lists the parent again, which sets the mark, and
// walks the folder when it is back in the library. At an excluded folder
// whose mark is right, it stops: what is below it is not the library's. It
// reports whether it took care of the change, and counts in out the files
// it added.
func (s *Scanner) markChanged(ctx context.Context, root, dir string, out *Refreshed) (bool, error) {
	rules := s.Rules()
	for _, at := range below(root, dir) {
		if !s.exists(ctx, at) {
			return false, nil // gone: the listing of its parent takes care of it
		}
		d, err := s.Store.EnsureDir(ctx, at)
		if err != nil {
			return false, err
		}
		why := rules.Folder(ctx, s.Files, at)
		if why == d.Excluded {
			if why != "" {
				return true, nil
			}
			continue
		}
		return true, s.exclusionChanged(ctx, at, why, out)
	}
	return false, nil
}

// exclusionChanged lists the parent of a folder whose exclusion changed
// to why, and walks the folder when it is back in the library.
func (s *Scanner) exclusionChanged(ctx context.Context, at, why string, out *Refreshed) error {
	l, err := s.scanDir(ctx, filepath.Dir(at))
	if err != nil {
		return err
	}
	out.Added += l.added
	if why != "" {
		return nil
	}
	p, err := s.ScanTree(ctx, at, nil)
	out.Added += p.Added
	if err != nil && !errors.Is(err, ErrRootUnreadable) {
		return err
	}
	return nil
}

// exists reports whether something is at the path.
func (s *Scanner) exists(ctx context.Context, path string) bool {
	_, err := s.Files.Stat(ctx, path)
	return err == nil
}

// below lists the folders from the one under root down to dir, root left out.
func below(root, dir string) []string {
	root = c.CleanDirPath(root)
	var chain []string
	for at := c.CleanDirPath(dir); c.PathKey(at) != c.PathKey(root) && c.Within(at, root); at = filepath.Dir(at) {
		chain = append([]string{at}, chain...)
		if filepath.Dir(at) == at {
			break
		}
	}
	return chain
}

// IsPathError reports whether listing a folder failed on the folder itself:
// it is gone, or cannot be read.
func IsPathError(err error) bool {
	var pe *fs.PathError
	return errors.As(err, &pe)
}

// passOver reports whether a folder is outside the root, or below a hidden
// folder that the scans leave out.
func (s *Scanner) passOver(ctx context.Context, root, dir string) bool {
	if !c.Within(dir, root) {
		return true
	}
	if s.ShowsHidden() {
		return false
	}
	root = c.CleanDirPath(root)
	for at := c.CleanDirPath(dir); !c.Within(root, at); at = filepath.Dir(at) {
		e, err := s.Files.Stat(ctx, at)
		if err == nil && e.Hidden {
			return true
		}
		if filepath.Dir(at) == at {
			break
		}
	}
	return false
}

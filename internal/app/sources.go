package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/sites"
	"reflib/internal/sources"

	c "reflib/internal/contracts"
)

// The reading of sources (ADR 0043): in the background, each library file
// not read with this version of the reading and the site list has its
// recorded origin, name and sidecar files read; then the files read are
// grouped into batches. It is light work: it runs while the backlog may,
// and stops for the same pause and the governor.

// sourcesChunk is how many files are read between two looks at the pause.
const sourcesChunk = 64

// sourcesWholeAbove is how many files read in one pass make the grouping
// take the whole library instead of the time around them.
const sourcesWholeAbove = 2000

// sourceKinds are the files whose sources are read.
var sourceKinds = []c.MediaKind{c.KindImage, c.KindVideo}

// settingGrouped holds the version the whole library was last grouped with.
const settingGrouped = "sources.grouped"

// Sources runs the reading of sources. The zero value is not usable; call
// NewSources.
type Sources struct {
	lib    c.Library
	reader sources.Reader
	// Files lists the library's files to read: those directly in dirs, or
	// every one when dirs is nil. Set it before Start.
	Files func(ctx context.Context, dirs []c.DirID) ([]c.FileID, error)
	// Held says whether background work is held; nil holds never. Set it before Start.
	Held func() bool
	// Fault says whether an error is a failed write; nil says none is.
	Fault func(error) string
	// changed is told after a pass that read files or grouped the whole
	// library: the sites and batches may differ.
	changed hooks[struct{}]
	// Line is the sources' line of the Queue. nil reports to no one.
	Line *JobLine

	wake chan struct{}
	life group

	mu    sync.Mutex
	whole bool              // the whole library is to be looked at
	dirs  map[c.DirID]bool  // folders the scans found files in
	files map[c.FileID]bool // files to read again
	// labels are the labels the batches of these files get once they are
	// grouped (LabelLater).
	labels []laterLabel
}

// laterLabel is a label for the batches files will be in.
type laterLabel struct {
	label string
	files []c.FileID
}

// LabelLater has the batches the files are grouped into labelled, once
// they are, unless the owner labelled one already: an import's batches are
// "Imported from" its folder (board 54, Q9). The label is the owner's
// words, sent by the UI. It is kept in memory only.
func (s *Sources) LabelLater(files []c.FileID, label string) {
	if len(files) == 0 || label == "" {
		return
	}
	s.mu.Lock()
	s.labels = append(s.labels, laterLabel{label: label, files: slices.Clone(files)})
	s.mu.Unlock()
	s.Kick()
}

// labelLater labels the batches made of the files waiting for one; a file
// not in a batch yet waits for the next pass.
func (s *Sources) labelLater(ctx context.Context) error {
	s.mu.Lock()
	todo := s.labels
	s.labels = nil
	s.mu.Unlock()
	var left []laterLabel
	for _, l := range todo {
		rest, err := s.labelBatches(ctx, l)
		if err != nil {
			return err
		}
		if len(rest.files) > 0 {
			left = append(left, rest)
		}
	}
	s.mu.Lock()
	s.labels = append(left, s.labels...)
	s.mu.Unlock()
	return nil
}

// labelBatches labels the unlabelled batches of l's files, and returns the
// files in none yet.
func (s *Sources) labelBatches(ctx context.Context, l laterLabel) (laterLabel, error) {
	rest := laterLabel{label: l.label}
	done := map[c.BatchID]bool{}
	for _, f := range l.files {
		b, ok, err := s.lib.BatchOf(ctx, f)
		switch {
		case err != nil:
			return rest, err
		case !ok:
			rest.files = append(rest.files, f)
		case b.Label == "" && !done[b.ID]:
			if err := s.lib.LabelBatch(ctx, 0, b.ID, l.label); err != nil {
				return rest, err
			}
			done[b.ID] = true
		}
	}
	return rest, nil
}

func NewSources(lib c.Library, files c.Files) *Sources {
	s := &Sources{
		lib: lib, wake: make(chan struct{}, 1), Fault: WriteFault,
		dirs: map[c.DirID]bool{}, files: map[c.FileID]bool{},
	}
	s.reader = sources.Reader{Lib: lib, Files: files, Fatal: s.fatal}
	return s
}

// fatal says whether an error ends a pass: a failed write of the store.
// Any other error fails only the file it came with.
func (s *Sources) fatal(err error) bool { return s.Fault != nil && s.Fault(err) != "" }

// Start reads what is not read in the whole library, then waits for more.
func (s *Sources) Start() {
	s.Found(nil)
	s.life.Go(s.loop)
}

// Found says that the scans found files in these folders, or anywhere in
// the library when dirs is nil.
func (s *Sources) Found(dirs []c.DirID) {
	s.mu.Lock()
	if dirs == nil {
		s.whole = true
	}
	for _, d := range dirs {
		s.dirs[d] = true
	}
	s.mu.Unlock()
	s.Kick()
}

// work takes what is to be looked at: the whole library, or the folders
// and files named since the last pass.
func (s *Sources) work() (whole bool, dirs []c.DirID, files []c.FileID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	whole, dirs, files = s.whole, slices.Collect(maps.Keys(s.dirs)), slices.Collect(maps.Keys(s.files))
	s.whole, s.dirs, s.files = false, map[c.DirID]bool{}, map[c.FileID]bool{}
	return whole, dirs, files
}

// Stop ends the loop between two files and waits for it.
func (s *Sources) Stop() { s.life.Stop() }

// Kick says that there may be files to read.
func (s *Sources) Kick() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Sources) loop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		}
		err := s.pass(ctx)
		s.Line.End(err)
		if err != nil && ctx.Err() == nil {
			log.Printf("sources: %v", err)
			if !s.wait(ctx, backlogRetry) {
				return
			}
			s.Found(nil) // look at everything again after a while
		}
	}
}

// pass reads every file not read with this version among those to look
// at, then groups them.
func (s *Sources) pass(ctx context.Context) error {
	ctx = c.Acting(ctx, c.BySources, api.JobSources)
	whole, dirs, files := s.work()
	ids, err := s.toLook(ctx, whole, dirs, files)
	if err != nil {
		return err
	}
	todo, err := s.lib.SourcesUnread(ctx, sources.Version(), ids)
	if err != nil {
		return err
	}
	s.Line.Begin(len(todo))
	if err := s.read(ctx, todo); err != nil {
		return err
	}
	regrouped, err := s.group(ctx, todo)
	if err == nil {
		err = s.labelLater(ctx)
	}
	if err == nil && (len(todo) > 0 || regrouped) {
		s.changed.call(struct{}{})
	}
	return err
}

// toLook is the files to look at: the whole library's, or those of the
// folders named and of the folders of the files named. Files counts only
// the library folders among them.
func (s *Sources) toLook(ctx context.Context, whole bool, dirs []c.DirID, files []c.FileID) ([]c.FileID, error) {
	if whole {
		return s.Files(ctx, nil)
	}
	if len(files) > 0 {
		rows, err := s.lib.Files(ctx, files)
		if err != nil {
			return nil, err
		}
		for _, f := range rows {
			dirs = append(dirs, f.Dir)
		}
	}
	if len(dirs) == 0 {
		return nil, nil
	}
	return s.Files(ctx, dirs)
}

// read reads the files a chunk at a time, waiting while the work is held,
// and logs what the pass did.
func (s *Sources) read(ctx context.Context, todo []c.FileID) error {
	p := s.reader.NewPass()
	var t sources.Tally
	defer func() {
		log.Printf("sources: read %d, skipped %d, failed %d, of %d", t.Read, t.Skipped, t.Failed, len(todo))
	}()
	for start := 0; start < len(todo); start += sourcesChunk {
		if !s.turn(ctx) {
			return ctx.Err()
		}
		got, err := p.Read(ctx, todo[start:min(start+sourcesChunk, len(todo))])
		t.Add(got)
		if err != nil {
			return err
		}
		s.Line.Add(got.Read + got.Skipped + got.Failed)
		s.Line.Later(t.Skipped)
		s.Line.Failed(got.Failed)
	}
	return nil
}

// group groups the files just read into batches: the whole library when
// many were read or it was never grouped with this version, otherwise the
// time around them. It says whether it grouped the whole library.
func (s *Sources) group(ctx context.Context, read []c.FileID) (bool, error) {
	if !s.turn(ctx) {
		return false, ctx.Err()
	}
	if len(read) > sourcesWholeAbove || !s.groupedWith(ctx, sources.Version()) {
		if err := sources.Group(ctx, s.lib, time.Time{}, time.Time{}); err != nil {
			return false, err
		}
		value, _ := json.Marshal(sources.Version())
		return true, s.lib.PutSetting(ctx, settingGrouped, string(value))
	}
	if len(read) == 0 {
		return false, nil
	}
	from, to, err := s.span(ctx, read)
	if err != nil {
		return false, err
	}
	return false, sources.Group(ctx, s.lib, from, to)
}

// groupedWith says whether the whole library was grouped with version.
func (s *Sources) groupedWith(ctx context.Context, version string) bool {
	raw, ok, err := s.lib.Setting(ctx, settingGrouped)
	var stored string
	return err == nil && ok && json.Unmarshal([]byte(raw), &stored) == nil && stored == version
}

// span is the first and the last creation time of the files.
func (s *Sources) span(ctx context.Context, ids []c.FileID) (from, to time.Time, err error) {
	files, err := s.lib.Files(ctx, ids)
	for i, f := range files {
		if i == 0 || f.CreatedAt.Before(from) {
			from = f.CreatedAt
		}
		if i == 0 || f.CreatedAt.After(to) {
			to = f.CreatedAt
		}
	}
	return from, to, err
}

// turn waits while the work is held; false once Stop was called.
func (s *Sources) turn(ctx context.Context) bool { return turn(ctx, s.Held) }

// wait waits for d or for Stop; false for Stop.
func (s *Sources) wait(ctx context.Context, d time.Duration) bool { return sleep(ctx, d) }

// Reread has files read again: one moved here outside the app, one whose
// name carries an MD5 now that the file's own is known.
func (s *Sources) Reread(ctx context.Context, ids []c.FileID) {
	if err := s.lib.ResetSourceReads(ctx, ids); err != nil {
		log.Printf("sources: %v", err)
		return
	}
	s.mu.Lock()
	for _, id := range ids {
		s.files[id] = true
	}
	s.mu.Unlock()
	s.Kick()
}

// UseSources has the sources read in the background: held with the
// backlog, kicked by what the scans find, and saying through
// sources.changed what a pass changed and waking the merge, whenever that
// is set up. Call it after UseBacklog.
func (k *Core) UseSources(s *Sources) {
	k.Sources = s
	s.Files = k.sourceFiles
	s.Line = k.sourcesLine()
	s.changed.add(func(struct{}) {
		k.SourcesChanged.Reset()
		if k.Merge != nil {
			k.Merge.Kick()
		}
	})
	if k.Backlog != nil {
		s.Held = k.Backlog.HeldFor(api.JobSources)
	}
	k.Scans.OnFound(func(_ context.Context, _ string, dirs []c.DirID) { s.Found(dirs) })
}

// sourceFiles are the images and videos directly in the folders, or of
// the library folders when dirs is nil.
func (k *Core) sourceFiles(ctx context.Context, dirs []c.DirID) ([]c.FileID, error) {
	if dirs != nil {
		return k.libraryFilesIn(ctx, dirs)
	}
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[c.FileID]bool{}
	out := []c.FileID{}
	for _, d := range roots {
		q := c.Query{
			Kinds: sourceKinds, Dirs: []c.DirID{d.ID}, Recursive: true, InLibrary: true,
			ShowHidden: k.showsHidden(),
		}
		ids, err := k.Lib.QueryIDs(ctx, q)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out, nil
}

// libraryFilesIn are the images and videos directly in those of the
// folders that are in the library today: marked or below a marked one, not
// excluded, and not hidden unless hidden files are shown (ADR 0043). A
// folder the owner only browses is never read.
func (k *Core) libraryFilesIn(ctx context.Context, dirs []c.DirID) ([]c.FileID, error) {
	kept := []c.DirID{}
	for _, id := range dirs {
		d, err := k.Lib.Dir(ctx, id)
		if err != nil && !errors.Is(err, c.ErrNoRow) {
			return nil, err
		}
		if err == nil && d.Library && !slices.Contains(kept, id) && (!d.Hidden || k.showsHidden()) {
			kept = append(kept, id)
		}
	}
	if len(kept) == 0 {
		return []c.FileID{}, nil
	}
	return k.Lib.QueryIDs(ctx, c.Query{Kinds: sourceKinds, Dirs: kept, ShowHidden: k.showsHidden()})
}

// probed runs what waits for a file's first read by the worker: the match
// against the missing files, then a new read of the sources of a file
// whose name carries an MD5, which the file's own now confirms or not.
func (k *Core) probed(ctx context.Context, id c.FileID) {
	k.mergeDue() // the probe wrote the file's metadata
	k.matchNew(ctx, id)
	if k.Sources == nil {
		return
	}
	files, err := k.Lib.Files(ctx, []c.FileID{id})
	if err != nil || len(files) == 0 {
		return
	}
	if sites.Match(c.Origin{}, files[0].Name).MD5 != "" {
		k.Sources.Reread(ctx, []c.FileID{id})
	}
}

// movedHere has the sources of a file that took a missing file's row read
// again, at its new name and with its own recorded origin.
func (k *Core) movedHere(ctx context.Context, id c.FileID) {
	if k.Sources != nil {
		k.Sources.Reread(ctx, []c.FileID{id})
	}
}

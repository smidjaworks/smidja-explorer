package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/conv"
	"reflib/internal/index"
	"reflib/internal/search"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// The browse as the assembly puts it together (ADR 0069 step 25): what it
// is handed of the thumbnails, the exchanges, the import from a folder and
// the search by a sentence, each read at the time of the call; and the
// Library and Settings services' calls over it, the rescan of the library
// folders with the settings it reads.

// useBrowser makes the browse over the base.
func (k *Core) useBrowser() {
	b := browse.NewBrowser(k.Base)
	b.RulesFollow = func(ctx context.Context, w browse.Went) {
		logError("the never-send folders after a move of "+w.From, k.neverSendFollows(ctx, w))
		logError("the folders left out after a move of "+w.From, k.leftOutFollows(ctx, w))
		if k.Describe != nil {
			logError("the asked folders after a move of "+w.From, k.Describe.dirWent(ctx, w))
		}
	}
	b.ForgetStored = func(ctx context.Context, files []c.FileID) { k.DropStored(ctx, files) }
	b.ImportHeld = func() string { return k.Exchanges.HeldReason() }
	b.ImportsDrop = func(ctx context.Context, sources []string, dest string) bool {
		return k.Importing.ImportsDrop(ctx, sources, dest)
	}
	b.ImportArrived = func(ctx context.Context, of any, d transfer.Done) { k.Importing.Arrived(ctx, of, d) }
	b.ImportFinished = func(ctx context.Context, of any, done []transfer.Done) *api.FolderImportResult {
		return k.Importing.Finished(ctx, of, done)
	}
	b.ImportKeep = func(ctx context.Context, of any, step c.StepID, r *api.FolderImportResult) {
		k.Importing.Keep(ctx, of, step, r)
	}
	b.LookCopyUp = func(ctx context.Context, folder int64) (api.CopyUpPlan, error) {
		return k.Importing.CopyUpPlan(ctx, folder)
	}
	b.StopLookCopyUp = func() { k.Importing.StopLook() }
	b.CopyUp = func(plan int64, taken string) (int64, error) { return k.Importing.CopyUp(plan, taken) }
	b.MeaningReady = func() bool { return len(k.Sentences.MeaningSources()) > 0 }
	b.ApplySentence = func(ctx context.Context, sentence string, st *api.SentenceState) {
		k.Sentences.ApplySentence(ctx, sentence, st)
	}
	b.ModelsFolder = func() string {
		if k.ModelsDir == nil {
			return ""
		}
		return k.ModelsDir()
	}
	b.FacesReady = func() bool {
		_, ok := k.faceModels()
		return ok
	}
	b.FacesLeft = k.photosLeftForFaces
	k.Browser = b
}

// photosLeftForFaces is how many photos the face models have still to
// look at or read, for a person searched (board 159); 0 while they do not
// run.
func (k *Core) photosLeftForFaces(ctx context.Context) (int, error) {
	m, ok := k.faceModels()
	if !ok || k.Describe == nil {
		return 0, nil
	}
	left, err := k.faceLeft.get(m, func() (facesLeft, error) { return k.Describe.facesLeft(ctx) })
	return left.due + left.toRead, err
}

// Matches says where each row matched the words of a search's text. A
// library file is looked for in all its indexed text, a file outside the
// library in its name only, as the search does. A sentence without words
// (like:"…") gives the sentence of each file's description that fits it
// best, "From the description" (board 86).
func (s *LibraryService) Matches(fileIDs []int64, text string) ([]api.RowMatch, error) {
	p := search.Parse(text)
	find := func(doc search.Document) (search.Hit, bool) { return search.Where(doc, p.Words, search.Line) }
	switch {
	case hasNameWord(p.Words):
	case p.Like != "":
		find = func(doc search.Document) (search.Hit, bool) { return search.Fitting(doc, p.Like) }
	default:
		return []api.RowMatch{}, nil
	}
	ctx := context.Background()
	shown, err := s.core.ShownFiles(ctx, conv.Typed[c.FileID](fileIDs))
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	docs, err := s.core.documents(ctx, shown)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	out := []api.RowMatch{}
	for _, id := range fileIDs {
		if doc, ok := docs[c.FileID(id)]; ok {
			if hit, ok := find(doc); ok {
				out = append(out, rowMatch(id, hit))
			}
		}
	}
	return out, nil
}

// hasNameWord says a word is not negated: it may match a name.
func hasNameWord(words []c.SearchWord) bool {
	return slices.ContainsFunc(words, func(w c.SearchWord) bool { return !w.Negated })
}

func rowMatch(id int64, hit search.Hit) api.RowMatch {
	marks := conv.Map(search.UTF16(hit.Excerpt, hit.Marks), func(s search.Span) api.TextSpan {
		return api.TextSpan{Start: s.Start, End: s.End}
	})

	return api.RowMatch{
		ID: id, Field: hit.Field, Excerpt: hit.Excerpt, CutStart: hit.CutStart, CutEnd: hit.CutEnd, Marks: marks,
	}
}

// documents is the text of files as the index holds it: all of it for a
// library file, the name alone for any other.
func (k *Core) documents(ctx context.Context, files []c.FileID) (map[c.FileID]search.Document, error) {
	rows, err := k.Lib.Files(ctx, files)
	if err != nil {
		return nil, err
	}
	inLib := map[c.DirID]bool{}
	var lib []c.FileID
	out := map[c.FileID]search.Document{}
	for _, f := range rows {
		on, seen := inLib[f.Dir]
		if !seen {
			d, err := k.Lib.Dir(ctx, f.Dir)
			if err != nil && !errors.Is(err, c.ErrNoRow) {
				return nil, err
			}
			on = err == nil && d.Library
			inLib[f.Dir] = on
		}
		if on {
			lib = append(lib, f.ID)
			continue
		}
		out[f.ID] = search.Document{{Column: search.ColName, Field: search.FieldName, Text: f.Name}}
	}
	docs, err := search.Documents(ctx, k.Lib, lib)
	for id, d := range docs {
		out[id] = d
	}
	return out, err
}

// SearchIndex is how much of the library the index covers.
func (s *LibraryService) SearchIndex() (api.SearchIndex, error) {
	ctx := context.Background()
	if s.core.Index != nil {
		status, err := s.core.Index.Status(ctx)
		return status, storeError(err, errFileUnknown())
	}
	cover, err := s.core.Lib.SearchCoverage(ctx)
	return api.SearchIndex{Files: cover.Files, Indexed: cover.Indexed}, storeError(err, errFileUnknown())
}

// putRules stores the rules, hands them to the scanner and walks the
// library folders again, so the marks follow. stored says the rules hold,
// also when the walk could not be started.
func (k *Core) putRules(ctx context.Context, r index.Rules) (stored bool, err error) {
	if err := k.StoreRules(ctx, r); err != nil {
		return false, err
	}
	return true, storeError(k.ScanLibrary(ctx), errFolderUnknown())
}

// Exclusions lists the excluded folders, those chosen here and those with a
// .ignore file, by path, and the excluded names.
func (s *SettingsService) Exclusions() (api.Exclusions, error) {
	ctx := context.Background()
	r, err := s.core.Rules(ctx)
	if err != nil {
		return api.Exclusions{}, storeError(err, errNotBuilt())
	}
	out := api.Exclusions{Dirs: []api.ExcludedDir{}, Patterns: r.Patterns}
	for _, d := range s.core.shownPaths(ctx, r.Dirs) {
		out.Dirs = append(out.Dirs, api.ExcludedDir{Path: d, Why: c.ExcludedBySetting})
	}
	marked, err := s.core.Lib.ExcludedDirs(ctx)
	if err != nil {
		return api.Exclusions{}, storeError(err, errNotBuilt())
	}
	for _, d := range marked {
		if d.Excluded == c.ExcludedByIgnore && !s.core.HidesDir(d) {
			out.Dirs = append(out.Dirs, api.ExcludedDir{Path: d.Path, Why: c.ExcludedByIgnore})
		}
	}
	slices.SortFunc(out.Dirs, func(a, b api.ExcludedDir) int { return strings.Compare(c.PathKey(a.Path), c.PathKey(b.Path)) })
	return out, nil
}

// ExcludeDir leaves a folder inside a library folder out of the library,
// as one step of undo (board 170), kept also when the walk after it could
// not be started: the folder is left out all the same.
func (s *SettingsService) ExcludeDir(path string) error {
	ctx := s.core.Browse()
	if !filepath.IsAbs(path) {
		return errPathNotFull()
	}
	path = c.CleanDirPath(path)
	if err := s.core.InLibrary(ctx, path); err != nil {
		return err
	}
	files, err := s.core.FolderFiles(ctx, path)
	if err != nil {
		return err
	}
	added, walked := s.core.setExcluded(ctx, path, true)
	if !added {
		return walked
	}
	d, err := s.core.Lib.DirByPath(ctx, path)
	if err != nil {
		d = c.Dir{Path: path}
	}
	s.core.FolderStep(ctx, browse.StepLeaveOut, files, d)
	return walked
}

// IncludeDir takes a folder chosen here off the list. A folder with a .ignore
// file stays excluded until the file goes.
func (s *SettingsService) IncludeDir(path string) error {
	_, err := s.core.setExcluded(context.Background(), c.CleanDirPath(path), false)
	return err
}

// setExcluded puts a folder on the list of those left out (out) or takes
// it off, and says whether the list changed: it did, too, when the error
// is of the walk after it.
func (k *Core) setExcluded(ctx context.Context, path string, out bool) (bool, error) {
	k.edits.Lock()
	defer k.edits.Unlock()
	r, err := k.Rules(ctx)
	if err != nil {
		return false, storeError(err, errNotBuilt())
	}
	listed := slices.ContainsFunc(r.Dirs, func(d string) bool { return c.PathKey(d) == c.PathKey(path) })
	switch {
	case out && listed, !out && !listed:
		return false, nil
	case out:
		r.Dirs = append(r.Dirs, path)
	default:
		r.Dirs = slices.DeleteFunc(r.Dirs, func(d string) bool { return c.PathKey(d) == c.PathKey(path) })
	}
	return k.putRules(ctx, r)
}

// leftOutFollows has the folders left out follow one the app renamed or
// moved. Merged into a folder that was there it is left out no more: that
// folder is in the library as the owner has it.
func (k *Core) leftOutFollows(ctx context.Context, w browse.Went) error {
	if w.Merged {
		return nil
	}
	k.edits.Lock()
	defer k.edits.Unlock()
	r, err := k.Rules(ctx)
	if err != nil {
		return err
	}
	dirs, changed := w.Paths(r.Dirs)
	if !changed {
		return nil
	}
	r.Dirs = dirs
	return k.StoreRules(ctx, r)
}

// SetExcludePatterns replaces the excluded names. A name with a separator
// in it is refused: the names match a folder's or a file's own name.
func (s *SettingsService) SetExcludePatterns(patterns []string) error {
	clean := make([]string, 0, len(patterns))
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.ContainsAny(p, `\/`) {
			return errPatternHasPath(p)
		}
		if !slices.ContainsFunc(clean, func(q string) bool { return strings.EqualFold(q, p) }) {
			clean = append(clean, p)
		}
	}
	ctx := context.Background()
	s.core.edits.Lock()
	defer s.core.edits.Unlock()
	r, err := s.core.Rules(ctx)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	r.Patterns = clean
	_, err = s.core.putRules(ctx, r)
	return err
}

// ShowIgnoreFile shows the .ignore file of an excluded folder in the file
// manager, so the owner can see what to remove to include the folder again.
func (s *SettingsService) ShowIgnoreFile(path string) error {
	file := filepath.Join(c.CleanDirPath(path), index.IgnoreFile)
	if err := s.core.Files.Reveal(s.core.Owner(c.ByOpen), file); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the file", err)
	}
	return nil
}

func errPatternHasPath(pattern string) error {
	return fail(api.APIInvalid, api.ReasonPatternHasPath, "A name cannot hold \\ or /", map[string]string{"pattern": pattern})
}

// ScanLibrary queues a walk of every library folder, with the exclusions and
// the switch for hidden files as stored: at start, when the owner asks for a
// rescan, and when either changes.
func (k *Core) ScanLibrary(ctx context.Context) error {
	if err := k.LoadRules(ctx); err != nil {
		return err
	}
	if err := k.loadShowHidden(ctx); err != nil {
		return err
	}
	if err := k.loadShowAppFiles(ctx); err != nil {
		return err
	}
	if err := k.LoadGrouping(ctx); err != nil {
		return err
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return err
	}
	k.Scans.Queue(conv.Map(marked, func(d c.Dir) string { return d.Path })...)
	return nil
}

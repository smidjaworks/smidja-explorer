package app

import (
	"context"
	"strings"
	"sync/atomic"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// LibraryService is api.LibraryAPI: browsing and what is done to files.
type LibraryService struct {
	core  *Core
	token atomic.Int64
}

var _ api.LibraryAPI = (*LibraryService)(nil)

func NewLibraryService(core *Core) *LibraryService { return &LibraryService{core: core} }

func (s *LibraryService) Query(ctx context.Context, f api.Filter) (api.QueryResult, error) {
	found, err := s.core.Lib.QueryIDs(ctx, toQuery(f))
	if err != nil {
		return api.QueryResult{}, storeError(err, errFileUnknown())
	}
	return api.QueryResult{Token: s.token.Add(1), IDs: plain(found)}, nil
}

// toQuery is Filter with the core's types.
func toQuery(f api.Filter) c.Query {
	return c.Query{
		Missing:     f.Missing,
		Text:        f.Text,
		Semantic:    f.Semantic,
		Dirs:        ids[c.DirID](f.Dirs),
		Recursive:   f.Recursive,
		AllTags:     ids[c.TagID](f.AllTags),
		AnyTags:     ids[c.TagID](f.AnyTags),
		NoTags:      ids[c.TagID](f.NoTags),
		TagStates:   names[c.TagState](f.TagStates),
		NeedsReview: f.NeedsReview,
		Kinds:       names[c.MediaKind](f.Kinds),
		Site:        f.Site,
		Batch:       c.BatchID(f.Batch),
		SimilarTo:   c.FileID(f.SimilarTo),
		Sort:        c.SortKey(f.Sort),
		Ascending:   f.Ascending,
	}
}

// Rows returns rows in the order of ids. An unknown ID is skipped.
func (s *LibraryService) Rows(fileIDs []int64) ([]api.FileRow, error) {
	files, err := s.core.Lib.Files(context.Background(), ids[c.FileID](fileIDs))
	if err != nil {
		return nil, err
	}
	return mapSlice(files, s.core.fileRow), nil
}

func (s *LibraryService) Detail(id int64) (api.FileDetail, error) {
	ctx := context.Background()
	files, err := s.core.Lib.Files(ctx, []c.FileID{c.FileID(id)})
	if err != nil {
		return api.FileDetail{}, storeError(err, errFileUnknown())
	}
	if len(files) == 0 {
		return api.FileDetail{}, errFileUnknown()
	}
	f := files[0]
	path, _ := s.core.Lib.Path(ctx, f.ID)
	d := api.FileDetail{Row: s.core.fileRow(f), Path: path, Note: f.Note, MD5: f.MD5, Sources: []api.SourceDTO{}, Tags: []api.TagOnFile{}}
	if o, ok, _ := s.core.Lib.OriginOf(ctx, f.ID); ok {
		d.OriginURL = o.HostURL
	}
	return d, nil
}

// Sidebar has no sections yet; they fill in as phases land.
func (s *LibraryService) Sidebar() (api.Sidebar, error) {
	e := []api.SidebarEntry{}
	return api.Sidebar{Dirs: e, Kinds: e, Sites: e, Batches: e, Medium: e, Subject: e}, nil
}

func (s *LibraryService) SetVisible(fileIDs []int64) error {
	s.core.Lib.SetVisible(ids[c.FileID](fileIDs))
	return nil
}

func (s *LibraryService) SetNote(id int64, note string) error {
	if err := s.core.Lib.SetNote(context.Background(), c.FileID(id), note); err != nil {
		return storeError(err, errFileUnknown())
	}
	return nil
}

func (s *LibraryService) Reveal(id int64) error {
	path, err := s.core.Lib.Path(context.Background(), c.FileID(id))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	if err := s.core.Plat.RevealInFileManager(path); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the file", err)
	}
	return nil
}

// OpenExternal opens a file with the program the system has for its type.
func (s *LibraryService) OpenExternal(id int64) error {
	path, err := s.core.Lib.Path(context.Background(), c.FileID(id))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	if err := s.core.Plat.Open(path); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonOpenFailed, "Could not open the file", err)
	}
	return nil
}

// CopyPaths puts the paths on the clipboard, one per line, folders first.
func (s *LibraryService) CopyPaths(files, dirs []int64) error {
	paths, err := s.core.paths(context.Background(), ids[c.FileID](files), ids[c.DirID](dirs))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	if len(paths) == 0 {
		return errFileUnknown()
	}
	if s.core.Clip == nil || !s.core.Clip(strings.Join(paths, "\n")) {
		return errCopyFailed()
	}
	return nil
}

var errLater = errNotBuilt()

func (s *LibraryService) RemoveMissing([]int64) error { return errLater }

// Rescan walks every library folder again, in the background.
func (s *LibraryService) Rescan() error {
	if err := s.core.ScanLibrary(context.Background()); err != nil {
		return storeError(err, errFolderUnknown())
	}
	return nil
}

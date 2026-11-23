package app

import (
	"context"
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
		return api.QueryResult{}, fail(api.APIUnavailable, "This search is not available yet")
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
	return mapSlice(files, fileRow), nil
}

func (s *LibraryService) Detail(id int64) (api.FileDetail, error) {
	ctx := context.Background()
	files, _ := s.core.Lib.Files(ctx, []c.FileID{c.FileID(id)})
	if len(files) == 0 {
		return api.FileDetail{}, fail(api.APINotFound, "This file is no longer known")
	}
	f := files[0]
	path, _ := s.core.Lib.Path(ctx, f.ID)
	d := api.FileDetail{Row: fileRow(f), Path: path, Note: f.Note, MD5: f.MD5, Sources: []api.SourceDTO{}, Tags: []api.TagOnFile{}}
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
		return fail(api.APINotFound, "This file is no longer known")
	}
	return nil
}

func (s *LibraryService) Reveal(id int64) error {
	path, err := s.core.Lib.Path(context.Background(), c.FileID(id))
	if err != nil {
		return fail(api.APINotFound, "This file is no longer known")
	}
	if err := s.core.Plat.RevealInFileManager(path); err != nil {
		return fail(api.APIFileSystem, "Could not show the file: "+err.Error())
	}
	return nil
}

var errLater = fail(api.APIUnavailable, "Not built yet")

func (s *LibraryService) Delete([]int64) error        { return errLater }
func (s *LibraryService) RemoveMissing([]int64) error { return errLater }
func (s *LibraryService) Rescan() error               { return errLater }
func (s *LibraryService) OpenExternal(int64) error    { return errLater }
func (s *LibraryService) CopyPaths([]int64) error     { return errLater }

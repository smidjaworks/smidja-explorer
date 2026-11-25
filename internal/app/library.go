package app

import (
	"context"
	"errors"
	"slices"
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

// Query lists the matching files in order. When the first key is a date,
// each file's date comes with it, for the date groups (board 30).
func (s *LibraryService) Query(ctx context.Context, f api.Filter) (api.QueryResult, error) {
	res, err := s.core.listed(ctx, s.core.toQuery(f))
	if err != nil {
		return api.QueryResult{}, storeError(err, errFileUnknown())
	}
	res.Token = s.token.Add(1)
	return res, nil
}

// listed is the files a query matches, with their dates when its first key is one.
func (k *Core) listed(ctx context.Context, q c.Query) (api.QueryResult, error) {
	if q.DateKey() == "" {
		found, err := k.Lib.QueryIDs(ctx, q)
		return api.QueryResult{IDs: plain(found)}, err
	}
	dated, err := k.Lib.QueryDated(ctx, q)
	ids, times := datedOut(dated)
	return api.QueryResult{IDs: ids, Times: times}, err
}

// datedOut is the files of a listing and their dates, apart, as the UI gets them.
func datedOut(dated []c.DatedFile) (ids, times []int64) {
	ids, times = make([]int64, len(dated)), make([]int64, len(dated))
	for i, d := range dated {
		ids[i], times[i] = int64(d.ID), ms(d.At)
	}
	return ids, times
}

// toQuery is Filter with the core's types, showing hidden files when the
// settings say so. The expanded view is of a library folder, so it leaves
// out the excluded folders below it, as the library does.
func (k *Core) toQuery(f api.Filter) c.Query {
	return c.Query{
		ShowHidden:  k.showsHidden(),
		Missing:     f.Missing,
		Text:        f.Text,
		Semantic:    f.Semantic,
		Dirs:        ids[c.DirID](f.Dirs),
		Recursive:   f.Recursive,
		InLibrary:   f.Recursive,
		AllTags:     ids[c.TagID](f.AllTags),
		AnyTags:     ids[c.TagID](f.AnyTags),
		NoTags:      ids[c.TagID](f.NoTags),
		TagStates:   names[c.TagState](f.TagStates),
		NeedsReview: f.NeedsReview,
		Kinds:       names[c.MediaKind](f.Kinds),
		Site:        f.Site,
		Batch:       c.BatchID(f.Batch),
		SimilarTo:   c.FileID(f.SimilarTo),
		Order:       orderIn(f.Order),
	}
}

// Rows returns rows in the order of ids. An unknown ID is skipped.
func (s *LibraryService) Rows(fileIDs []int64) ([]api.FileRow, error) {
	ctx := context.Background()
	files, err := s.core.Lib.Files(ctx, ids[c.FileID](fileIDs))
	if err != nil {
		return nil, err
	}
	rows := mapSlice(files, s.core.fileRow)
	if err := s.withFailures(ctx, rows); err != nil {
		return nil, err
	}
	return rows, s.withTags(ctx, rows)
}

// withFailures marks the rows whose thumbnail failed for good with why.
func (s *LibraryService) withFailures(ctx context.Context, rows []api.FileRow) error {
	failed, err := s.core.Lib.FailedOf(ctx, c.JobThumbnail, mapSlice(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) }))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	for i := range rows {
		rows[i].ThumbFailed = failed[c.FileID(rows[i].ID)]
	}
	return nil
}

// withTags puts the IDs of the owner's tags on each row.
func (s *LibraryService) withTags(ctx context.Context, rows []api.FileRow) error {
	files := make([]c.FileID, len(rows))
	for i, r := range rows {
		files[i] = c.FileID(r.ID)
	}
	on, err := s.core.Lib.TagsOf(ctx, files)
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	for i := range rows {
		rows[i].Tags = plain(on[c.FileID(rows[i].ID)])
	}
	return nil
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
	d := api.FileDetail{Row: s.core.fileRow(f), Path: path, Note: f.Note, MD5: f.MD5, Sources: []api.SourceDTO{}}
	if o, ok, _ := s.core.Lib.OriginOf(ctx, f.ID); ok {
		d.OriginURL = o.HostURL
	}
	tags, err := s.tagsOn(ctx, f.ID)
	if err != nil {
		return api.FileDetail{}, err
	}
	d.Tags = tags
	for _, tag := range tags {
		d.Row.Tags = append(d.Row.Tags, tag.TagID)
	}
	return d, nil
}

// tagsOn is the tags the owner put on a file, by name. Suggestions are shown
// from phase 3; a rejected tag is not on the file.
func (s *LibraryService) tagsOn(ctx context.Context, file c.FileID) ([]api.TagOnFile, error) {
	as, err := s.core.Lib.Assignments(ctx, file)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	byID := make(map[c.TagID]c.Tag, len(tags))
	for _, t := range tags {
		byID[t.ID] = t
	}
	out := []api.TagOnFile{}
	for _, a := range as {
		t, ok := byID[a.Tag]
		if !ok || a.State != c.TagConfirmed {
			continue
		}
		out = append(out, api.TagOnFile{
			TagID: int64(t.ID), Name: t.Name, Type: string(t.Type), State: string(a.State),
			Score: float64(a.Confidence), Producers: a.Producers,
		})
	}
	slices.SortFunc(out, func(a, b api.TagOnFile) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out, nil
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
	return openError(s.core.Plat.Open(path))
}

// openError turns a refusal of the system to open a file into what the UI
// shows.
func openError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, c.ErrTooLong):
		return fail(api.APIFileSystem, api.ReasonOpenTooLong, "The path is too long for Windows to open the file", nil)
	}
	return withDetail(api.APIFileSystem, api.ReasonOpenFailed, "Could not open the file", err)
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

// Rescan walks every library folder again, in the background.
func (s *LibraryService) Rescan() error {
	if err := s.core.ScanLibrary(context.Background()); err != nil {
		return storeError(err, errFolderUnknown())
	}
	return nil
}

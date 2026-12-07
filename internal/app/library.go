package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"reflib/internal/api"
	"reflib/internal/conv"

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
// The text is a search (ADR 0045): what it searched for comes with the
// result; a tag, batch or kind it names that the library lacks finds nothing.
// A sentence orders the best files that fit it (ADR 0059), with their fit.
func (s *LibraryService) Query(ctx context.Context, f api.Filter) (api.QueryResult, error) {
	q, state, found, err := s.core.filterQuery(ctx, f)
	res := api.QueryResult{IDs: []int64{}, Times: []int64{}}
	switch sentence := sentenceOf(f); {
	case err != nil || !found:
	case sentence != "":
		res, err = s.core.listedLike(ctx, q, sentence, &state.Sentence)
	default:
		res, err = s.core.listed(ctx, q)
	}
	if err == nil && found {
		err = s.core.sizeCounts(ctx, q, len(res.IDs), &state.Size)
	}
	if err != nil {
		return api.QueryResult{}, storeError(err, errFileUnknown())
	}
	if res.Fit == nil {
		res.Fit, res.FitBy = []float64{}, [][]api.SourceFit{}
	}
	res.Search = state
	res.Token = s.token.Add(1)
	return res, nil
}

// listed is the files a query matches, with their dates when its first key is one.
func (k *Core) listed(ctx context.Context, q c.Query) (api.QueryResult, error) {
	if q.DateKey() == "" {
		found, err := k.Lib.QueryIDs(ctx, q)
		return api.QueryResult{IDs: conv.Plain(found)}, err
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
		ShowHidden:    k.ShowsHidden(),
		AppFiles:      k.appFiles.Load(),
		FoldSequences: k.foldSeq.Load() && f.Collection == 0,
		Missing:       f.Missing,
		Text:          f.Text,
		Semantic:      f.Semantic,
		Dirs:          conv.Typed[c.DirID](f.Dirs),
		Recursive:     f.Recursive,
		InLibrary:     f.Recursive,
		AllTags:       conv.Typed[c.TagID](f.AllTags),
		AnyTags:       conv.Typed[c.TagID](f.AnyTags),
		NoTags:        conv.Typed[c.TagID](f.NoTags),
		TagStates:     names[c.TagState](f.TagStates),
		SuggestedTags: conv.Typed[c.TagID](f.SuggestedTags),
		NeedsReview:   f.NeedsReview,
		Kinds:         names[c.MediaKind](f.Kinds),
		Site:          f.Site,
		Batch:         c.BatchID(f.Batch),
		Collection:    c.CollectionID(f.Collection),
		SimilarTo:     c.FileID(f.SimilarTo),
		Order:         searchOrderIn(f.Order),
	}
}

// searchOrderIn is orderIn that keeps a leading "Best match" or "Your
// order", which only a query may have: a folder's order and the default
// never do.
func searchOrderIn(in []api.SortBy) []c.SortBy {
	if len(in) > 0 && (in[0].Key == api.SortMatch || in[0].Key == api.SortPosition) {
		return append([]c.SortBy{{Key: c.SortKey(in[0].Key), Ascending: in[0].Ascending}}, orderIn(in[1:])...)
	}
	return orderIn(in)
}

// Rows returns rows in the order of ids. An unknown ID is skipped.
func (s *LibraryService) Rows(fileIDs []int64) ([]api.FileRow, error) {
	return s.core.Rows(context.Background(), conv.Typed[c.FileID](fileIDs))
}

// Rows are the rows of the files, in the order of ids. An unknown ID is
// skipped.
func (k *Core) Rows(ctx context.Context, ids []c.FileID) ([]api.FileRow, error) {
	files, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	rows := conv.Map(files, k.FileRow)
	if err := k.withFailures(ctx, rows); err != nil {
		return nil, err
	}
	if err := k.withSequences(ctx, rows); err != nil {
		return nil, err
	}
	return rows, k.withTags(ctx, rows)
}

// rowsWith is rows with each row's value beside it, read from value by
// its file; an unknown file is skipped with its value.
func rowsWith[V any](ctx context.Context, k *Core, ids []c.FileID, value map[c.FileID]V) ([]api.FileRow, []V, error) {
	rows, err := k.Rows(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return rows, conv.Map(rows, func(r api.FileRow) V { return value[c.FileID(r.ID)] }), nil
}

// rowFiles are the files of rows, in their order.
func rowFiles(rows []api.FileRow) []c.FileID {
	return conv.Map(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) })
}

// withFailures marks the rows whose thumbnail failed for good with why.
func (k *Core) withFailures(ctx context.Context, rows []api.FileRow) error {
	failed, err := k.Lib.FailedOf(ctx, c.JobThumbnail, rowFiles(rows))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	for i := range rows {
		rows[i].ThumbFailed = failed[c.FileID(rows[i].ID)]
	}
	return nil
}

// withTags puts the IDs of the owner's tags on each row, and of the
// suggested ones for the tiles (ADR 0054).
func (k *Core) withTags(ctx context.Context, rows []api.FileRow) error {
	files := rowFiles(rows)
	on, err := k.Lib.TagsOf(ctx, files)
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	sugg, err := k.Lib.SuggestedTagsOf(ctx, files)
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	for i := range rows {
		id := c.FileID(rows[i].ID)
		rows[i].Tags, rows[i].Suggested = conv.Plain(on[id]), conv.Plain(sugg[id])
	}
	return nil
}

func (s *LibraryService) Detail(id int64) (api.FileDetail, error) {
	ctx := context.Background()
	f, err := s.core.File(ctx, c.FileID(id))
	if err != nil {
		return api.FileDetail{}, err
	}
	path, _ := s.core.Lib.Path(ctx, f.ID)
	d := api.FileDetail{
		Row: s.core.FileRow(f), Path: path, Note: f.Note, MD5: f.MD5, Sources: []api.Source{}, Sent: []api.SentLine{},
		StandIn: api.StandIn{
			Source: f.StandIn.Source, Width: f.StandIn.Width, Height: f.StandIn.Height, Adapter: adapterName(f.Name),
		},
	}
	if o, ok, _ := s.core.Lib.OriginOf(ctx, f.ID); ok {
		d.OriginURL = o.HostURL
	}
	tags, err := s.tagsOn(ctx, f.ID)
	if err != nil {
		return api.FileDetail{}, err
	}
	d.Tags = tags
	for _, tag := range tags {
		d.Row.Tags = append(d.Row.Tags, tag.Tag)
	}
	if d.Description, err = s.core.description(ctx, f.ID); err != nil {
		return api.FileDetail{}, storeError(err, errFileUnknown())
	}
	d.Sent, err = s.core.sentLines(ctx, f.ID)
	return d, storeError(err, errFileUnknown())
}

// tagsOn is the tags the owner put on a file, by name. Suggestions are shown
// from phase 3; a rejected tag is not on the file.
func (s *LibraryService) tagsOn(ctx context.Context, file c.FileID) ([]api.TagOnFile, error) {
	as, err := s.core.Lib.Assignments(ctx, file)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	byID, err := s.core.Vocabulary(ctx)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	out := []api.TagOnFile{}
	for _, a := range as {
		t, ok := byID[a.Tag]
		if !ok || a.State != c.TagConfirmed {
			continue
		}
		out = append(out, api.TagOnFile{
			Tag: int64(t.ID), Name: t.Name, Type: string(t.Type), State: string(a.State),
			Score: float64(a.Confidence), Producers: a.Producers,
		})
	}
	slices.SortFunc(out, func(a, b api.TagOnFile) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out, nil
}

// SetVisible puts the jobs of the files the grid draws first in the queue,
// in their order (ADR 0026).
func (s *LibraryService) SetVisible(fileIDs []int64) error {
	s.core.Lib.SetVisible(conv.Typed[c.FileID](fileIDs))
	return nil
}

func (s *LibraryService) SetNote(id int64, note string) error {
	ctx := context.Background()
	info := stepOf("file.note", 1)
	if path, err := s.core.Lib.Path(ctx, c.FileID(id)); err == nil {
		info.Args["name"] = filepath.Base(path)
	}
	err := s.core.InStep(ctx, info, func(step c.StepID) error {
		return storeError(s.core.Lib.SetNote(ctx, step, c.FileID(id), note), errFileUnknown())
	})
	if err == nil {
		s.core.indexChanged()
	}
	return err
}

func (s *LibraryService) SetTurn(id int64, turn int) error {
	return storeError(s.core.Lib.SetTurn(context.Background(), c.FileID(id), turn), errFileUnknown())
}

func (s *LibraryService) Reveal(id int64) error {
	path, err := s.core.filePath(context.Background(), id)
	if err != nil {
		return err
	}
	if err := s.core.Files.Reveal(s.core.Owner(c.ByOpen), path); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the file", err)
	}
	return nil
}

// OpenExternal opens a file with the program the system has for its type.
func (s *LibraryService) OpenExternal(id int64) error {
	path, err := s.core.filePath(context.Background(), id)
	if err != nil {
		return err
	}
	return openError(s.core.Files.OpenWithSystem(s.core.Owner(c.ByOpen), path))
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
	paths, err := s.core.paths(context.Background(), conv.Typed[c.FileID](files), conv.Typed[c.DirID](dirs))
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

// Rescan walks every library folder again, in the background.
func (s *LibraryService) Rescan() error {
	return storeError(s.core.ScanLibrary(context.Background()), errFolderUnknown())
}

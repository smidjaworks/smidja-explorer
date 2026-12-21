package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/outside"
	"reflib/internal/app/feature/thumbwork"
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
	q, state, found, err := s.core.FilterQuery(ctx, f)
	res := api.QueryResult{IDs: []int64{}, Times: []int64{}}
	switch sentence := outside.SentenceOf(f); {
	case err != nil || !found:
	case sentence != "":
		res, err = s.core.Sentences.ListedLike(ctx, q, sentence, &state.Sentence)
	default:
		res, err = s.core.Listed(ctx, q)
		if err == nil {
			err = s.core.PersonCounts(ctx, q, len(res.IDs), &state)
		}
	}
	if err == nil && found {
		err = s.core.Sentences.SizeCounts(ctx, q, len(res.IDs), &state.Size)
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

// Rows returns rows in the order of ids. An unknown ID is skipped.
func (s *LibraryService) Rows(fileIDs []int64) ([]api.FileRow, error) {
	return s.core.Rows(context.Background(), conv.Typed[c.FileID](fileIDs))
}

func (s *LibraryService) Detail(id int64) (api.FileDetail, error) {
	ctx := context.Background()
	f, err := s.core.File(ctx, c.FileID(id))
	if err != nil {
		return api.FileDetail{}, err
	}
	path, err := s.core.Lib.Path(ctx, f.ID)
	logError("a file's detail: its path", err)
	d := api.FileDetail{
		Row: s.core.FileRow(f), Path: path, Note: f.Note, MD5: f.MD5, Sources: []api.Source{}, Sent: []api.SentLine{},
		StandIn: api.StandIn{
			Source: f.StandIn.Source, Width: f.StandIn.Width, Height: f.StandIn.Height, Adapter: thumbwork.AdapterName(f.Name),
		},
	}
	o, ok, err := s.core.Lib.OriginOf(ctx, f.ID)
	logError("a file's detail: its origin", err)
	if ok {
		d.OriginURL = o.HostURL
	}
	marks, err := s.core.Lib.NsfwOf(ctx, []c.FileID{f.ID})
	if err != nil {
		return api.FileDetail{}, storeError(err, errFileUnknown())
	}
	d.Row.Nsfw, d.NsfwBy = base.NsfwOut(marks[f.ID]), s.core.NsfwFolder(ctx, marks[f.ID].By)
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
	info.Args[base.ArgFiles] = strconv.FormatInt(id, 10)
	err := s.core.InStep(ctx, info, func(step c.StepID) error {
		return storeError(s.core.Lib.SetNote(ctx, step, c.FileID(id), note), errFileUnknown())
	})
	if err == nil {
		s.core.IndexChanged()
	}
	return err
}

func (s *LibraryService) SetTurn(id int64, turn int) error {
	return storeError(s.core.Lib.SetTurn(context.Background(), c.FileID(id), turn), errFileUnknown())
}

func (s *LibraryService) Reveal(id int64) error {
	path, err := s.core.FilePath(context.Background(), id)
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
	path, err := s.core.FilePath(context.Background(), id)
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
	paths, err := s.core.Paths(context.Background(), conv.Typed[c.FileID](files), conv.Typed[c.DirID](dirs))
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

package app

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/outside"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/conv"
	"reflib/internal/meaning"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The descriptions' tab (board 96): every library picture by what the
// description model made of it, searched by the words of the descriptions
// (the search index's caption column) or by a sentence's meaning (the
// descriptions' vectors only), filtered by model, time, folder and state.

// DescriptionsService is api.DescriptionsAPI.
type DescriptionsService struct{ core *Core }

var _ api.DescriptionsAPI = (*DescriptionsService)(nil)

func NewDescriptionsService(core *Core) *DescriptionsService {
	return &DescriptionsService{core: core}
}

// captionerID is the description model in use; "" for none.
func (k *Core) captionerID() string {
	if k.Models == nil {
		return ""
	}
	if role, ok := k.Models.Registry().Captioner(); ok {
		return role.Info().ID
	}
	return ""
}

// describedOrders are the tab's orders as the store reads them; the
// newest first by default.
var describedOrders = map[string]c.DescribedOrder{api.SortBestMatch: c.OrderBest, api.SortName: c.OrderName}

// describedStates are the tab's states as the store reads them.
var describedStates = map[string]c.DescribedState{
	api.ShowDescribed: c.DescribedNow, api.ShowEarlier: c.DescribedEarlier,
	api.ShowFailed: c.DescribedFailed, api.ShowNone: c.DescribedNone,
}

// showOf is a store state in the tab's words.
func showOf(s c.DescribedState) string {
	for show, st := range describedStates {
		if st == s {
			return show
		}
	}
	return api.ShowDescribed
}

// scanOf is the store's scan of a query, without its words.
func (k *Core) scanOf(q api.DescriptionQuery) c.DescriptionScan {
	state, ok := describedStates[q.State]
	if !ok {
		state = c.DescribedNow
	}
	by := q.Model
	if by == api.ModelByYou {
		by = c.ByOwner
	}
	return c.DescriptionScan{
		State: state, Model: k.captionerID(), Exts: thumbwork.ProbedExts(), By: by,
		Since: base.TimeOfMs(q.SinceMs), Dir: c.DirID(q.Dir), Nsfw: k.Nsfw(),
	}
}

// scanFor is scanOf with the files of the group the query names, if any
// (ADR 0080).
func (k *Core) scanFor(ctx context.Context, q api.DescriptionQuery) (c.DescriptionScan, error) {
	scan := k.scanOf(q)
	var err error
	scan.Only, err = k.groupFiles(ctx, q.Group)
	return scan, err
}

// List is a page of the pictures the query finds.
func (s *DescriptionsService) List(ctx context.Context, q api.DescriptionQuery, offset, limit int) (api.DescriptionPage, error) {
	k := s.core
	scan, err := k.scanFor(ctx, q)
	if err != nil {
		return api.DescriptionPage{}, err
	}
	if q.Meaning && strings.TrimSpace(q.Text) != "" {
		return k.listByMeaning(ctx, q, scan, offset, limit)
	}
	words := search.Parse(q.Text).Words
	scan.Words, scan.Order = words, describedOrders[q.Sort]
	scan.Offset, scan.Limit = offset, limit
	page, err := k.Lib.Descriptions(ctx, scan)
	if err != nil {
		return api.DescriptionPage{}, storeError(err, errNotBuilt())
	}
	rows, err := k.descriptionRows(ctx, page.Files, scan, words)
	return api.DescriptionPage{Rows: rows, Total: page.Total}, storeError(err, errNotBuilt())
}

// Files are the IDs of every picture the query finds, in the list's
// order: Ctrl+A picks them all, the rows still read as they come on
// screen (board 113, D6).
func (s *DescriptionsService) Files(ctx context.Context, q api.DescriptionQuery) ([]int64, error) {
	k := s.core
	scan, err := k.scanFor(ctx, q)
	if err != nil {
		return nil, err
	}
	if q.Meaning && strings.TrimSpace(q.Text) != "" {
		files, _, err := k.filesByMeaning(ctx, q, scan)
		return conv.Plain(files), err
	}
	scan.Words, scan.Order = search.Parse(q.Text).Words, describedOrders[q.Sort]
	scan.Limit = math.MaxInt32
	page, err := k.Lib.Descriptions(ctx, scan)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	return conv.Plain(page.Files), nil
}

// RowsOf is the rows of the files given, in their order, the words marked
// as List marks them; Score is 0; a file hidden since is left out. Reading walks the list as it was when it
// opened (board 239), which a page read later is no longer sure to be.
func (s *DescriptionsService) RowsOf(ctx context.Context, q api.DescriptionQuery, files []int64) ([]api.DescriptionRow, error) {
	k := s.core
	var words []c.SearchWord
	if !q.Meaning {
		words = search.Parse(q.Text).Words
	}
	shown, err := k.ShownFiles(ctx, conv.Typed[c.FileID](files))
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	rows, err := k.descriptionRows(ctx, shown, k.scanOf(q), words)
	return rows, storeError(err, errNotBuilt())
}

// listByMeaning is a page of the files the text model finds the sentence
// fits best, at most api.SentenceLimit, among those the filters keep:
// best first, or newest first by the store's order.
func (k *Core) listByMeaning(ctx context.Context, q api.DescriptionQuery, scan c.DescriptionScan, offset, limit int) (api.DescriptionPage, error) {
	files, score, err := k.filesByMeaning(ctx, q, scan)
	if err != nil {
		return api.DescriptionPage{}, err
	}
	total := len(files)
	files = conv.Window(files, offset, limit)
	rows, err := k.descriptionRows(ctx, files, scan, nil)
	for i := range rows {
		rows[i].Score = score[c.FileID(rows[i].File)]
	}
	return api.DescriptionPage{Rows: rows, Total: total}, storeError(err, errNotBuilt())
}

// filesByMeaning are every file the search line's search by meaning finds
// the sentence fits (board 135: the picture's and the description's
// rankings joined), at most api.SentenceLimit, among those the filters
// keep, in the list's order, with each one's estimate. Best match keeps
// the joined order, as the search line does.
func (k *Core) filesByMeaning(ctx context.Context, q api.DescriptionQuery, scan c.DescriptionScan) ([]c.FileID, map[c.FileID]float64, error) {
	srcs := k.Sentences.MeaningSources()
	if len(srcs) == 0 {
		return nil, nil, fail(api.APIUnavailable, api.ReasonNoEmbedder, "No model reads a sentence", nil)
	}
	sources := conv.Map(srcs, func(s outside.SentenceSource) meaning.Source { return s.Source })
	hidden, err := k.WithHidden(ctx, nil)
	if err != nil {
		return nil, nil, storeError(err, errNotBuilt())
	}
	shown := func(f c.FileID) bool { return !hidden[f] }
	found, err := meaning.Search(ctx, sources, strings.TrimSpace(q.Text), shown, api.SentenceLimit)
	if err != nil {
		return nil, nil, storeError(err, errNotBuilt())
	}
	score := make(map[c.FileID]float64, len(found))
	rank := make(map[c.FileID]int, len(found))
	in := inSet(scan.Only)
	scan.Only = make([]c.FileID, 0, len(found))
	for i, f := range found {
		if in != nil && !in[f.File] {
			continue
		}
		score[f.File], rank[f.File] = f.Estimate, i
		scan.Only = append(scan.Only, f.File)
	}
	scan.Limit = len(found)
	if q.Sort == api.SortName {
		scan.Order = c.OrderName
	}
	page, err := k.Lib.Descriptions(ctx, scan)
	if err != nil {
		return nil, nil, storeError(err, errNotBuilt())
	}
	files := page.Files
	if q.Sort == api.SortBestMatch {
		slices.SortStableFunc(files, func(a, b c.FileID) int { return cmp.Compare(rank[a], rank[b]) })
	}
	return files, score, nil
}

// inSet is the files as a set; nil for nil, which keeps every file.
func inSet(files []c.FileID) map[c.FileID]bool {
	if files == nil {
		return nil
	}
	out := make(map[c.FileID]bool, len(files))
	for _, f := range files {
		out[f] = true
	}
	return out
}

// shownCaptions is what each file shows: the owner's words, else the
// model in use's description, else the newest; with the reason of a
// failed job of the model in use.
type shownCaptions struct {
	model  string
	own    map[c.FileID][]c.Evidence
	models map[c.FileID][]c.Evidence
	failed map[c.FileID]string
}

// readShown reads what the files show.
func (k *Core) readShown(ctx context.Context, files []c.FileID, model string) (shownCaptions, error) {
	out := shownCaptions{model: model, failed: map[c.FileID]string{}}
	var err error
	if out.models, err = k.Lib.EvidenceOf(ctx, c.ProducerCaptioner, files); err != nil {
		return out, err
	}
	if out.own, err = k.Lib.EvidenceOf(ctx, c.ProducerManual, files); err != nil {
		return out, err
	}
	jobs, err := k.Lib.JobsFor(ctx, c.JobDescribe, files)
	for _, j := range jobs {
		if j.Producer == c.ProducerCaptioner && j.Model == model && j.State == c.JobFailed {
			out.failed[j.File] = j.LastError
		}
	}
	return out, err
}

// of is a file's description as shown.
func (s shownCaptions) of(file c.FileID) api.Description {
	out := api.Description{Fields: []api.DescriptionField{}}
	if e, ok := currentCaption(s.models[file], s.model); ok {
		out = descriptionOf(e, s.model)
	}
	if own, ok := ownCaptionOf(s.own[file]); ok {
		out = editedOver(own, out)
	}
	return out
}

// descriptionRows are the tab's rows of the files, in their order.
func (k *Core) descriptionRows(ctx context.Context, ids []c.FileID, scan c.DescriptionScan, words []c.SearchWord) ([]api.DescriptionRow, error) {
	out := make([]api.DescriptionRow, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	files, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return out, err
	}
	shown, err := k.readShown(ctx, ids, scan.Model)
	if err != nil {
		return out, err
	}
	paths := dirPaths{lib: k.Lib, seen: map[c.DirID]string{}}
	byID := keyed(files, func(f c.File) c.FileID { return f.ID })
	for _, id := range ids {
		f, ok := byID[id]
		if !ok {
			continue
		}
		row, err := describedRow(ctx, f, shown, &paths, words)
		if err != nil {
			return out, err
		}
		row.State = showOf(scan.State)
		out = append(out, row)
	}
	return out, nil
}

// describedRow is one file's row: its description on one line, the words marked.
func describedRow(ctx context.Context, f c.File, shown shownCaptions, paths *dirPaths, words []c.SearchWord) (api.DescriptionRow, error) {
	dir, err := paths.of(ctx, f.Dir)
	if err != nil {
		return api.DescriptionRow{}, err
	}
	d := shown.of(f.ID)
	row := api.DescriptionRow{
		File: int64(f.ID), Name: f.Name, DirPath: dir, Text: oneLine(d.Text), Marks: []api.TextSpan{},
		Model: d.Model, Current: d.Current, Edited: d.Edited, MadeMs: d.MadeMs, Reason: shown.failed[f.ID],
	}
	doc := search.Document{{Column: search.ColCaption, Field: search.FieldDescribed, Text: row.Text}}
	if hit, ok := search.Where(doc, words, search.Lines); ok && len(words) > 0 {
		m := rowMatch(row.File, hit)
		row.Text, row.CutStart, row.CutEnd, row.Marks = m.Excerpt, m.CutStart, m.CutEnd, m.Marks
	}
	return row, nil
}

// oneLine is a text with its line ends as spaces.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// dirPaths reads the folders' paths once each.
type dirPaths struct {
	lib  c.FileLookup
	seen map[c.DirID]string
}

func (p *dirPaths) of(ctx context.Context, id c.DirID) (string, error) {
	if path, ok := p.seen[id]; ok {
		return path, nil
	}
	d, err := p.lib.Dir(ctx, id)
	if err != nil && !errors.Is(err, c.ErrNoRow) {
		return "", err
	}
	p.seen[id] = d.Path
	return d.Path, nil
}

// Counts are the heading's and the menus' counts.
func (s *DescriptionsService) Counts() (api.DescriptionCounts, error) {
	k := s.core
	model := k.captionerID()
	got, err := k.Lib.CountDescriptions(context.Background(), model, thumbwork.ProbedExts(), k.Nsfw())
	if err != nil {
		return api.DescriptionCounts{}, storeError(err, errNotBuilt())
	}
	_, meaning := k.Sentences.DescriptionsSource()
	out := api.DescriptionCounts{
		Images: got.Images, Described: got.Described, Earlier: got.Earlier, Failed: got.Failed,
		None: got.None, Edited: got.Edited, Model: model, Meaning: meaning, Models: []api.DescriptionModel{},
	}
	for id, n := range got.Models {
		out.Models = append(out.Models, api.DescriptionModel{Model: id, Count: n, Current: id == model})
	}
	slices.SortFunc(out.Models, func(a, b api.DescriptionModel) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Model, b.Model))
	})
	return out, nil
}

// Of is a file's whole description, for Reading.
func (s *DescriptionsService) Of(file int64) (api.Description, error) {
	if _, err := s.core.File(context.Background(), c.FileID(file)); err != nil {
		return api.Description{}, err
	}
	d, err := s.core.description(context.Background(), c.FileID(file))
	return d, storeError(err, errFileUnknown())
}

// touched has the views read the files' descriptions again, and the
// text model read them again.
func (k *Core) touched(files ...c.FileID) {
	if k.Describe != nil {
		k.Describe.describeAgain(context.Background(), files)
	}
	k.Described.Add(conv.Plain(files)...)
}

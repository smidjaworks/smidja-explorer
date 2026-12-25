package app

import (
	"context"
	"math"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/feature/outside"
	"reflib/internal/conv"
	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/search"
	"reflib/internal/shape"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// Assistant is mcp.Library over the core: the reads and writes an
// assistant may make (ADR 0028), each through the scope of what it may
// see. It is never handed the owner's files or the platform.
type Assistant struct {
	k *Core
	// owner is the command line's: the owner at a terminal, whom the
	// never-send rules do not concern (ADR 0028).
	owner bool
	// extension is a canvas's bridge (extensionbridge.go): the scope is
	// kept to the extension's library folders, within (none for all).
	extension bool
	within    []c.DirID
}

var _ mcp.Library = (*Assistant)(nil)

// NewAssistant is the library as the MCP server sees it.
func NewAssistant(k *Core) *Assistant { return &Assistant{k: k} }

func (a *Assistant) Access(ctx context.Context) (mcp.Access, error) { return a.k.assistantAccess(ctx) }

// page is an offset and a limit as the tools take them: a limit of 0 is
// the default, PageMax at most.
func page(offset, limit int) (int, int) {
	if limit <= 0 {
		limit = mcp.PageDefault
	}
	return max(offset, 0), min(limit, mcp.PageMax)
}

// page is a list's page: the tools' pages, or for the command line, as many
// as it asks for, and the whole list when no limit is given.
func (a *Assistant) page(offset, limit int) (int, int) {
	switch {
	case !a.owner:
		return page(offset, limit)
	case limit <= 0:
		limit = math.MaxInt32
	}
	return max(offset, 0), limit
}

// Info is the library as library_info gives it.
func (a *Assistant) Info(ctx context.Context) (mcp.LibraryInfo, error) {
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.LibraryInfo{}, err
	}
	access, err := a.k.assistantAccess(ctx)
	if err != nil {
		return mcp.LibraryInfo{}, err
	}
	info := mcp.LibraryInfo{
		App: instance.AppName, Version: a.k.Version, Shape: mcp.Shape, Access: access.Level, Tools: toolsOn(access),
		Limits:   mcp.Limits{Page: mcp.PageMax, Thumbnail: mcp.ThumbnailMax},
		Folders:  []mcp.FolderCount{},
		TagKinds: conv.Map(c.TagKinds, func(t c.TagType) string { return string(t) }),
	}
	for _, root := range s.roots {
		n, err := a.k.Lib.CountQuery(ctx, s.limited(c.Query{Dirs: []c.DirID{root.ID}, Recursive: true}))
		if err != nil {
			return mcp.LibraryInfo{}, err
		}
		info.Folders = append(info.Folders, mcp.FolderCount{Name: root.Name, Files: n})
		info.Files += n
	}
	info.Ready, err = a.ready(ctx, s)
	return info, err
}

// toolsOn are the tools the access allows now.
func toolsOn(access mcp.Access) []string {
	out := []string{}
	for _, t := range mcp.Tools {
		if ok, _ := access.Allows(t); ok {
			out = append(out, t.Name)
		}
	}
	return out
}

// ready is how much of the images the assistant may see each model has
// read. The images are counted in the library; their IDs are listed only
// to count the vectors, which are in vectors.db.
func (a *Assistant) ready(ctx context.Context, s *assistantScope) (mcp.Ready, error) {
	q := s.limited(c.Query{Kinds: []c.MediaKind{c.KindImage}})
	model, err := a.k.Embedder(ctx)
	embedded := err == nil && model != "" && a.k.Vectors != nil
	total, images, err := a.images(ctx, q, embedded)
	if err != nil || total == 0 {
		return mcp.Ready{}, err
	}
	share := func(n int) float64 { return float64(int(float64(n)/float64(total)*1000)) / 1000 }
	var out mcp.Ready
	if embedded {
		has, err := a.k.Vectors.CountFilesWithVectors(ctx, model, images)
		if err != nil {
			return mcp.Ready{}, err
		}
		out.Vectors = share(has)
	}
	if model := a.k.captionerID(); model != "" {
		described, err := a.k.Lib.CountFilesWithEvidenceIn(ctx, c.ProducerCaptioner, model, q)
		if err != nil {
			return mcp.Ready{}, err
		}
		out.Descriptions = share(described)
	}
	palettes, err := a.k.Lib.CountPalettesIn(ctx, q)
	out.Palettes = share(palettes)
	return out, err
}

// images counts the images of q, and lists them only when the vectors
// are to be counted over them.
func (a *Assistant) images(ctx context.Context, q c.Query, list bool) (int, []c.FileID, error) {
	if list {
		ids, err := a.k.Lib.QueryIDs(ctx, q)
		return len(ids), ids, err
	}
	n, err := a.k.Lib.CountQuery(ctx, q)
	return n, nil, err
}

// Search lists the files a search line finds, a page at a time.
func (a *Assistant) Search(ctx context.Context, args mcp.SearchArgs) (mcp.SearchAnswer, error) {
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.SearchAnswer{}, err
	}
	order, err := assistantOrder(args.Sort)
	if err != nil {
		return mcp.SearchAnswer{}, err
	}
	f := api.Filter{Text: args.Query, Order: order, Scope: api.ScopeLibrary}
	l, err := a.searchLine(ctx, s, f)
	if err != nil {
		return mcp.SearchAnswer{}, err
	}
	if l.state.Sentence.Reason != "" {
		return mcp.SearchAnswer{}, mcp.Fail(mcp.CodeUnavailable, "no model that searches by a sentence (like:) is in use")
	}
	empty := mcp.SearchAnswer{Files: []mcp.FileRef{}, Unknown: l.unknown}
	if !l.found {
		return empty, nil
	}
	q, err := a.inFolder(ctx, s, l.q, args.Folder)
	if err == nil {
		q, err = a.inCollection(ctx, s, q, args.Collection)
	}
	if err != nil {
		return empty, err
	}
	ids, err := a.found(ctx, q, f, &l.state)
	if err != nil {
		return empty, err
	}
	offset, limit := a.page(args.Offset, args.Limit)
	refs, err := s.refs(ctx, conv.Typed[c.FileID](conv.Window(ids, offset, limit)))
	return mcp.SearchAnswer{Total: len(ids), Offset: offset, Files: refs}, err
}

// line is a search line read: its query and the search's state, what it
// names that the library lacks, and whether it can find anything.
type line struct {
	q       c.Query
	state   api.SearchState
	unknown shape.Unknown
	found   bool
}

// searchLine reads a search line. Beside what the window says the library
// lacks, it names the sites and sequences no file has, and a tag the rules
// never name, which is unknown to an assistant like any other.
func (a *Assistant) searchLine(ctx context.Context, s *assistantScope, f api.Filter) (line, error) {
	q, state, found, err := a.k.TagFilterQuery(ctx, f)
	if err != nil {
		return line{}, err
	}
	parsed := search.Parse(f.Text)
	l := line{q: q, state: state}
	if err := a.unknownTags(ctx, s, parsed, &l.state); err != nil {
		return line{}, err
	}
	l.unknown = unknownOf(l.state)
	if err := a.unseenBatch(ctx, s, q.Batch, parsed.Batch, &l.unknown); err != nil {
		return line{}, err
	}
	if err := a.unseenSources(ctx, s, parsed, &l.unknown); err != nil {
		return line{}, err
	}
	l.found = found && l.unknown.Empty()
	return l, nil
}

// unseenSources puts in u the site and the sequences a line names that only
// files the assistant may not see have, as if the library lacked them: a
// site known only from never-sent files is not told apart from one no file
// comes from. The owner's scope sees every file, and is told as it is.
func (a *Assistant) unseenSources(ctx context.Context, s *assistantScope, parsed search.Parsed, u *shape.Unknown) error {
	if s.owner {
		return nil
	}
	site := parsed.Site
	if site != "" && site != c.SiteUnknown && !slices.Contains(u.UnknownSites, site) {
		q := s.base
		q.Site = site
		seen, err := a.k.Lib.CountQuery(ctx, q)
		if err != nil {
			return err
		}
		if seen == 0 {
			u.UnknownSites = append(u.UnknownSites, site)
		}
	}
	for _, term := range parsed.Sequences {
		if term.Name == "" || slices.Contains(u.UnknownSequences, term.Name) {
			continue
		}
		q := s.base
		q.Sequences = []c.SequenceTerm{{Name: term.Name}}
		seen, err := a.k.Lib.CountQuery(ctx, q)
		if err != nil {
			return err
		}
		if seen == 0 {
			u.UnknownSequences = append(u.UnknownSequences, term.Name)
		}
	}
	return nil
}

// unseenBatch puts in u the batch a line names when only files the
// assistant may not see are in it, as unseenSources does a site.
func (a *Assistant) unseenBatch(ctx context.Context, s *assistantScope, batch c.BatchID, label string, u *shape.Unknown) error {
	if s.owner || label == "" || slices.Contains(u.UnknownBatches, label) {
		return nil
	}
	q := s.base
	q.Batch = batch
	seen, err := a.k.Lib.CountQuery(ctx, q)
	if err == nil && seen == 0 {
		u.UnknownBatches = append(u.UnknownBatches, label)
	}
	return err
}

// unknownTags puts in the state the tags a line names that the rules never
// name, as if the library lacked them.
func (a *Assistant) unknownTags(ctx context.Context, s *assistantScope, parsed search.Parsed, state *api.SearchState) error {
	if len(s.tags) == 0 {
		return nil
	}
	named, err := a.k.TagsByKey(ctx)
	if err != nil {
		return err
	}
	terms := parsed.Tags
	for _, m := range parsed.Media {
		terms = append(terms, search.TagTerm{Name: m.Value, Type: c.TagMedium})
	}
	for _, term := range terms {
		tags := slices.DeleteFunc(slices.Clone(named[tagkey.Alias(term.Name)]), func(t c.Tag) bool {
			return (term.Type != "" && t.Type != term.Type) || t.Builtin == c.TagNsfw
		})
		if len(tags) > 0 && !slices.ContainsFunc(tags, func(t c.Tag) bool { return s.tagShown(t.ID) }) {
			state.UnknownTags = append(state.UnknownTags, term.Name)
		}
	}
	return nil
}

// unknownOf are the terms of a search line that made it find nothing, as
// the window's state names them.
func unknownOf(state api.SearchState) shape.Unknown {
	return shape.Unknown{
		UnknownTags: state.UnknownTags, UnknownBatches: state.UnknownBatches, UnknownKinds: state.UnknownKinds,
		UnknownColours: state.UnknownColours,
		UnknownSizes:   conv.Map(state.UnknownSizes, func(b api.BadSize) string { return b.Value }),
		UnknownSites:   state.UnknownSites, UnknownSequences: state.UnknownSequences, NoMinus: state.NoMinus,
	}
}

// inFolder is a search's query kept to the scope and, when one is given,
// to a folder and below it.
func (a *Assistant) inFolder(ctx context.Context, s *assistantScope, q c.Query, folder string) (c.Query, error) {
	q.Dirs, q.Recursive = nil, false
	if folder != "" {
		dir, err := s.folderNamed(ctx, folder)
		if err != nil {
			return q, err
		}
		q.Dirs, q.Recursive = []c.DirID{dir.ID}, true
	}
	return s.limited(q), nil
}

// found is every file a search's query finds, in order: by a sentence's
// fit when it has one.
func (a *Assistant) found(ctx context.Context, q c.Query, f api.Filter, state *api.SearchState) ([]int64, error) {
	var res api.QueryResult
	var err error
	if sentence := outside.SentenceOf(f); sentence != "" {
		res, err = a.k.Sentences.ListedLike(ctx, q, sentence, &state.Sentence)
	} else {
		res, err = a.k.Listed(ctx, q)
	}
	return res.IDs, err
}

// assistantOrder is the order a search's sort names, the newest first when
// none; an unknown one is refused.
func assistantOrder(sort string) ([]api.SortBy, error) {
	switch sort {
	case "", "added", string(c.SortCreated):
		return []api.SortBy{{Key: string(c.SortCreated)}}, nil
	case string(c.SortName):
		return []api.SortBy{{Key: sort, Ascending: true}}, nil
	case string(c.SortModified), string(c.SortSize), api.SortMatch:
		return []api.SortBy{{Key: sort}}, nil
	}
	return nil, &mcp.Error{Code: mcp.CodeInvalid, Message: "sort by added, modified, name, size or match", Name: sort}
}

// fileOf is the one file a call names, as an answer names it.
func (a *Assistant) fileOf(ctx context.Context, s *assistantScope, name string) (mcp.FileRef, error) {
	id, err := s.fileNamed(ctx, name)
	if err != nil {
		return mcp.FileRef{}, err
	}
	refs, err := s.refs(ctx, []c.FileID{id})
	if err != nil {
		return mcp.FileRef{}, err
	}
	if len(refs) == 0 {
		return mcp.FileRef{}, mcp.NotFound(name)
	}
	return refs[0], nil
}

// partsAsked are the parts of a file get_file was asked for, all of them
// when none; an unknown one is refused.
func partsAsked(asked []string) ([]string, error) {
	if len(asked) == 0 {
		return mcp.FileParts, nil
	}
	for _, p := range asked {
		if !slices.Contains(mcp.FileParts, p) {
			return nil, &mcp.Error{Code: mcp.CodeInvalid, Message: "no such part", Name: p}
		}
	}
	return asked, nil
}

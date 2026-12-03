package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/sites"

	c "reflib/internal/contracts"
)

// SourceService is api.SourceAPI: the sites and the batches of the library
// (ADR 0043, design board 36).
type SourceService struct{ core *Core }

var _ api.SourceAPI = (*SourceService)(nil)

func NewSourceService(core *Core) *SourceService { return &SourceService{core} }

// maxBatchPage is the most batches one call returns.
const maxBatchPage = 500

func errBatchUnknown() error {
	return fail(api.APINotFound, api.ReasonBatchUnknown, "This batch is no longer known", nil)
}

// Sites are the sites with files, in the list's order, then the files with
// none found.
func (s *SourceService) Sites() ([]api.SiteCount, error) {
	counts, err := s.core.Counts.Sites(context.Background())
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	return siteCounts(counts), nil
}

// siteCounts is the sites with files as the UI gets them: in the list's
// order, then the files with none found.
func siteCounts(counts []c.SiteCount) []api.SiteCount {
	bySite := keyed(counts, func(sc c.SiteCount) string { return sc.Site })
	out := []api.SiteCount{}
	for _, site := range sites.All() {
		if n := bySite[site.ID].Files; n > 0 {
			out = append(out, api.SiteCount{Site: site.ID, Name: site.Name, Files: n})
		}
	}
	if n := bySite[""].Files; n > 0 {
		out = append(out, api.SiteCount{Site: api.SiteUnknown, Files: n})
	}
	return out
}

func (s *SourceService) Batches(offset, limit int) (api.BatchPage, error) {
	ctx := context.Background()
	page, total, err := s.core.Lib.BatchPage(ctx, offset, pageLimit(limit, maxBatchPage, maxBatchPage))
	if err != nil {
		return api.BatchPage{}, storeError(err, errNotBuilt())
	}
	places := s.core.newPlaces(ctx)
	return api.BatchPage{Batches: conv.Map(page, func(b c.Batch) api.BatchDTO { return s.core.batchDTO(ctx, b, places) }), Total: total}, nil
}

// Batch is one batch by its ID; batch_unknown when it is gone.
func (s *SourceService) Batch(id int64) (api.BatchDTO, error) {
	ctx := context.Background()
	b, ok, err := s.core.Lib.Batch(ctx, c.BatchID(id))
	if err != nil {
		return api.BatchDTO{}, storeError(err, errBatchUnknown())
	}
	if !ok {
		return api.BatchDTO{}, errBatchUnknown()
	}
	return s.core.batchDTO(ctx, b, s.core.newPlaces(ctx)), nil
}

// SetBatchLabel labels a batch, trimmed; an empty label takes it off.
func (s *SourceService) SetBatchLabel(id int64, label string) error {
	ctx := context.Background()
	err := s.core.inStep(ctx, stepOf("batch.label", 0, "label", strings.TrimSpace(label)), func(step c.StepID) error {
		return storeError(s.core.Lib.LabelBatch(ctx, step, c.BatchID(id), strings.TrimSpace(label)), errBatchUnknown())
	})
	if err == nil {
		s.core.SourcesChanged.Reset()
	}
	return err
}

func (s *SourceService) FileSource(id int64) (api.FileSource, error) {
	ctx := context.Background()
	f, err := s.core.file(ctx, c.FileID(id))
	if err != nil {
		return api.FileSource{}, err
	}
	out := api.FileSource{Sources: []api.SourceDTO{}, Found: []string{}}
	if in, err := s.core.dirInLibrary(ctx, f.Dir); err != nil || !in {
		return out, storeError(err, errFileUnknown())
	}
	if err := s.core.fileSite(ctx, f.ID, &out); err != nil {
		return api.FileSource{}, storeError(err, errFileUnknown())
	}
	b, ok, err := s.core.Lib.BatchOf(ctx, f.ID)
	if err != nil {
		return api.FileSource{}, storeError(err, errFileUnknown())
	}
	if ok {
		dto := s.core.batchDTO(ctx, b, s.core.newPlaces(ctx))
		out.Batch = &dto
	}
	return out, nil
}

// dirInLibrary says whether a folder is in the library today: marked or
// below a marked one, not excluded. Sites and batches show its files only
// (ADR 0043).
func (k *Core) dirInLibrary(ctx context.Context, dir c.DirID) (bool, error) {
	d, err := k.Lib.Dir(ctx, dir)
	if errors.Is(err, c.ErrNoRow) {
		return false, nil
	}
	return err == nil && d.Library, err
}

// fileSite fills in what the reading of sources found for a file.
func (k *Core) fileSite(ctx context.Context, id c.FileID, out *api.FileSource) error {
	read, ok, err := k.Lib.SiteOf(ctx, id)
	if err != nil || !ok {
		return err
	}
	out.Read, out.Site, out.SiteName, out.Confidence = true, read.Site, siteName(read.Site), read.Confidence
	o, has, err := k.Lib.OriginOf(ctx, id)
	if err != nil {
		return err
	}
	if has {
		out.HostURL, out.ReferrerURL = o.HostURL, o.ReferrerURL
	}
	srcs, err := k.Lib.SourcesOf(ctx, id)
	if err != nil {
		return err
	}
	out.Sources = conv.Map(srcs, func(s c.Source) api.SourceDTO {
		return api.SourceDTO{Site: s.Site, Artist: s.Author, PostURL: s.PostURL, Caption: s.Caption, PostedMs: ms(s.PostedAt)}
	})

	out.Found, err = k.foundFrom(ctx, id, read.Site)
	return err
}

// foundOrder is the order of FileSource.Found.
var foundOrder = []string{api.FoundOrigin, api.FoundFilename, api.FoundSidecar}

// foundFrom are the producers whose claim names the site, in foundOrder;
// none for no site.
func (k *Core) foundFrom(ctx context.Context, id c.FileID, site string) ([]string, error) {
	found := []string{}
	if site == "" {
		return found, nil
	}
	evidence, err := k.Lib.EvidenceFor(ctx, id)
	if err != nil {
		return found, err
	}
	named := map[string]bool{}
	for _, e := range evidence {
		var claim c.SourceClaim
		if e.Kind == c.EvidenceSource && json.Unmarshal(e.Payload, &claim) == nil && claim.Site == site {
			named[e.Producer] = true
		}
	}
	for _, p := range foundOrder {
		if named[p] {
			found = append(found, p)
		}
	}
	return found, nil
}

// places names the folders of the batches of one answer: their paths, read
// once each, and the library folders they are in.
type places struct {
	paths map[c.DirID]string
	roots []c.Dir
}

// newPlaces starts the names of one answer. Without the library folders a
// folder is named by its whole path.
func (k *Core) newPlaces(ctx context.Context) *places {
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		roots = nil
	}
	return &places{paths: map[c.DirID]string{}, roots: roots}
}

// pathOf is a folder's path; empty when the library no longer has it.
func (k *Core) pathOf(ctx context.Context, p *places, dir c.DirID) string {
	path, ok := p.paths[dir]
	if !ok {
		if d, err := k.Lib.Dir(ctx, dir); err == nil {
			path = d.Path
		}
		p.paths[dir] = path
	}
	return path
}

// placeOf is a path inside the innermost library folder that holds it:
// that folder's name and the rest (Refs\Armor); the path itself when none
// holds it.
func placeOf(path string, roots []c.Dir) string {
	var in *c.Dir
	for i := range roots {
		if path != "" && c.Within(path, roots[i].Path) && (in == nil || len(roots[i].Path) > len(in.Path)) {
			in = &roots[i]
		}
	}
	if in == nil {
		return path
	}
	rest, err := filepath.Rel(in.Path, path)
	name := in.Name
	if name == "" {
		name = in.Path
	}
	if err != nil || rest == "." {
		return name
	}
	return filepath.Join(name, rest)
}

// batchDTO is a batch as the UI gets it.
func (k *Core) batchDTO(ctx context.Context, b c.Batch, p *places) api.BatchDTO {
	path := k.pathOf(ctx, p, b.Dir)
	return api.BatchDTO{
		ID: int64(b.ID), Site: b.Site, SiteName: siteName(b.Site), Dir: int64(b.Dir), DirPath: path,
		Place: placeOf(path, p.roots), Label: b.Label, StartMs: ms(b.StartedAt), EndMs: ms(b.EndedAt),
		Files: b.FileCount,
	}
}

// OpenURL opens a web address in the system's browser: http and https only.
func (s *SourceService) OpenURL(address string) error {
	if !c.WebAddress(address) {
		return fail(api.APIInvalid, api.ReasonURLRefused, "Only a web address is opened", nil)
	}
	if err := s.core.Plat.OpenURL(address); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonURLOpenFailed, "Could not open the address", err)
	}
	return nil
}

// siteName is a site's own name, or "" for none or one the list lacks.
func siteName(id string) string {
	s, _ := sites.Find(id)
	return s.Name
}

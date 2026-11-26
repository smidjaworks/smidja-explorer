package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"reflib/internal/api"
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
	counts, err := s.core.Lib.SiteCounts(context.Background())
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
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
	return out, nil
}

func (s *SourceService) Batches(offset, limit int) (api.BatchPage, error) {
	ctx := context.Background()
	if limit < 0 || limit > maxBatchPage {
		limit = maxBatchPage
	}
	page, total, err := s.core.Lib.BatchPage(ctx, offset, limit)
	if err != nil {
		return api.BatchPage{}, storeError(err, errNotBuilt())
	}
	paths := map[c.DirID]string{}
	return api.BatchPage{Batches: mapSlice(page, func(b c.Batch) api.BatchDTO { return s.core.batchDTO(ctx, b, paths) }), Total: total}, nil
}

// SetBatchLabel labels a batch, trimmed; an empty label takes it off.
func (s *SourceService) SetBatchLabel(id int64, label string) error {
	err := s.core.Lib.LabelBatch(context.Background(), c.BatchID(id), strings.TrimSpace(label))
	if err == nil {
		s.core.SourcesChanged.Reset()
	}
	return storeError(err, errBatchUnknown())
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
		dto := s.core.batchDTO(ctx, b, map[c.DirID]string{})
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
	out.Sources = mapSlice(srcs, func(s c.Source) api.SourceDTO {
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

// batchDTO is a batch as the UI gets it; paths keeps the folders' paths
// of one answer.
func (k *Core) batchDTO(ctx context.Context, b c.Batch, paths map[c.DirID]string) api.BatchDTO {
	path, ok := paths[b.Dir]
	if !ok {
		if d, err := k.Lib.Dir(ctx, b.Dir); err == nil {
			path = d.Path
		}
		paths[b.Dir] = path
	}
	return api.BatchDTO{
		ID: int64(b.ID), Site: b.Site, SiteName: siteName(b.Site), DirID: int64(b.Dir), Dir: path,
		Label: b.Label, StartMs: ms(b.StartedAt), EndMs: ms(b.EndedAt), Files: b.FileCount,
	}
}

// siteName is a site's own name, or "" for none or one the list lacks.
func siteName(id string) string {
	s, _ := sites.Find(id)
	return s.Name
}

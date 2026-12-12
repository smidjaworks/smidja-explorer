package origins

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/counts"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// SourceService is api.SourceAPI: the sites and the batches of the library
// (ADR 0043, design board 36).
type SourceService struct{ o *Origins }

var _ api.SourceAPI = (*SourceService)(nil)

// NewSourceService is the sites and the batches of the origins.
func NewSourceService(o *Origins) *SourceService { return &SourceService{o} }

// maxBatchPage is the most batches one call returns.
const maxBatchPage = 500

func errBatchUnknown() error {
	return apierr.New(api.APINotFound, api.ReasonBatchUnknown, "This batch is no longer known", nil)
}

// Sites are the sites with files, in the list's order, then the files with
// none found.
func (s *SourceService) Sites() ([]api.SiteCount, error) {
	got, err := s.o.Counts.Sites(context.Background())
	if err != nil {
		return nil, apierr.Store(err, apierr.NotBuilt())
	}
	return counts.SiteCounts(got), nil
}

func (s *SourceService) Batches(offset, limit int) (api.BatchPage, error) {
	ctx := context.Background()
	page, total, err := s.o.Lib.BatchPage(ctx, offset, conv.Limit(limit, maxBatchPage, maxBatchPage), s.o.Nsfw())
	if err != nil {
		return api.BatchPage{}, apierr.Store(err, apierr.NotBuilt())
	}
	places := s.o.NewPlaces(ctx)
	return api.BatchPage{Batches: conv.Map(page, func(b c.Batch) api.Batch { return s.o.batchDTO(ctx, b, places) }), Total: total}, nil
}

// Batch is one batch by its ID; batch_unknown when it is gone.
func (s *SourceService) Batch(id int64) (api.Batch, error) {
	ctx := context.Background()
	b, ok, err := s.o.Lib.Batch(ctx, c.BatchID(id), s.o.Nsfw())
	if err != nil {
		return api.Batch{}, apierr.Store(err, errBatchUnknown())
	}
	if !ok {
		return api.Batch{}, errBatchUnknown()
	}
	return s.o.batchDTO(ctx, b, s.o.NewPlaces(ctx)), nil
}

// SetBatchLabel labels a batch, trimmed; an empty label takes it off.
func (s *SourceService) SetBatchLabel(id int64, label string) error {
	ctx := context.Background()
	err := s.o.InStep(ctx, base.StepOf("batch.label", 0, "label", strings.TrimSpace(label)), func(step c.StepID) error {
		return apierr.Store(s.o.Lib.LabelBatch(ctx, step, c.BatchID(id), strings.TrimSpace(label)), errBatchUnknown())
	})
	if err == nil {
		s.o.SourcesChanged.Reset()
	}
	return err
}

func (s *SourceService) FileSource(id int64) (api.FileSource, error) {
	ctx := context.Background()
	f, err := s.o.File(ctx, c.FileID(id))
	if err != nil {
		return api.FileSource{}, err
	}
	out := api.FileSource{Sources: []api.Source{}, Found: []string{}}
	if in, err := s.o.dirInLibrary(ctx, f.Dir); err != nil || !in {
		return out, apierr.Store(err, apierr.FileUnknown())
	}
	if err := s.o.fileSite(ctx, f.ID, &out); err != nil {
		return api.FileSource{}, apierr.Store(err, apierr.FileUnknown())
	}
	b, ok, err := s.o.Lib.BatchOf(ctx, f.ID, s.o.Nsfw())
	if err != nil {
		return api.FileSource{}, apierr.Store(err, apierr.FileUnknown())
	}
	if ok {
		dto := s.o.batchDTO(ctx, b, s.o.NewPlaces(ctx))
		out.Batch = &dto
	}
	return out, nil
}

// dirInLibrary says whether a folder is in the library today: marked or
// below a marked one, not excluded. Sites and batches show its files only
// (ADR 0043).
func (k *Origins) dirInLibrary(ctx context.Context, dir c.DirID) (bool, error) {
	d, err := k.Lib.Dir(ctx, dir)
	if errors.Is(err, c.ErrNoRow) {
		return false, nil
	}
	return err == nil && d.Library, err
}

// fileSite fills in what the reading of sources found for a file.
func (k *Origins) fileSite(ctx context.Context, id c.FileID, out *api.FileSource) error {
	read, ok, err := k.Lib.SiteOf(ctx, id)
	if err != nil || !ok {
		return err
	}
	out.Read, out.Site, out.SiteName, out.Confidence = true, read.Site, base.SiteName(read.Site), read.Confidence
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
	out.Sources = conv.Map(srcs, func(s c.Source) api.Source {
		return api.Source{Site: s.Site, Artist: s.Author, PostURL: s.PostURL, Caption: s.Caption, PostedMs: base.Ms(s.PostedAt)}
	})

	evidence, err := k.Lib.EvidenceFor(ctx, id)
	if err != nil {
		return err
	}
	claims := sourceClaims(evidence)
	out.Found = foundFrom(claims, read.Site)
	out.FoundBy, err = k.foundBy(ctx, claims)
	return err
}

// foundOrder is the order of FileSource.Found.
var foundOrder = []string{api.FoundOrigin, api.FoundFilename, api.FoundSidecar, api.FoundExtension}

// producedClaim is a source claim of the evidence, with what made it.
type producedClaim struct {
	ev    c.Evidence
	claim c.SourceClaim
}

// sourceClaims are the source claims of the evidence that read.
func sourceClaims(evidence []c.Evidence) []producedClaim {
	var out []producedClaim
	for _, e := range evidence {
		var claim c.SourceClaim
		if e.Kind == c.EvidenceSource && json.Unmarshal(e.Payload, &claim) == nil {
			out = append(out, producedClaim{ev: e, claim: claim})
		}
	}
	return out
}

// foundFrom are the producers whose claim names the site, in foundOrder;
// none for no site.
func foundFrom(claims []producedClaim, site string) []string {
	found := []string{}
	if site == "" {
		return found
	}
	named := map[string]bool{}
	for _, p := range claims {
		if p.claim.Site == site {
			named[p.ev.Producer] = true
		}
	}
	for _, p := range foundOrder {
		if named[p] {
			found = append(found, p)
		}
	}
	return found
}

// foundBy are the extensions whose evidence claims a source of the file
// (one row each: its strongest claim, capped), by ID; each marked older
// when the version that answered is not the one installed.
func (k *Origins) foundBy(ctx context.Context, claims []producedClaim) ([]api.FoundBy, error) {
	out := []api.FoundBy{}
	for _, p := range claims {
		id, version, ok := strings.Cut(p.ev.Model, "@")
		if p.ev.Producer != c.ProducerExtension || !ok {
			continue
		}
		f := api.FoundBy{
			Extension: id, Version: version, Site: p.claim.Site, PostURL: p.claim.PostURL, Artist: p.claim.Artist,
			Confidence: p.claim.Confidence, AtMs: base.Ms(p.ev.CreatedAt),
		}
		e, err := k.Lib.Extension(ctx, id)
		switch {
		case err == nil:
			f.Older = e.Version != version
		case !errors.Is(err, c.ErrNoRow):
			return nil, err
		}
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b api.FoundBy) int { return strings.Compare(a.Extension, b.Extension) })
	return out, nil
}

// batchDTO is a batch as the UI gets it.
func (k *Origins) batchDTO(ctx context.Context, b c.Batch, p *base.Places) api.Batch {
	path := k.PathOf(ctx, p, b.Dir)
	return api.Batch{
		ID: int64(b.ID), Site: b.Site, SiteName: base.SiteName(b.Site), Dir: int64(b.Dir), DirPath: path,
		Place: base.PlaceOf(path, p.Roots), Label: b.Label, StartMs: base.Ms(b.StartedAt), EndMs: base.Ms(b.EndedAt),
		Files: b.FileCount,
	}
}

// OpenURL opens a web address in the system's browser: http and https only.
func (s *SourceService) OpenURL(address string) error {
	if !c.WebAddress(address) {
		return apierr.New(api.APIInvalid, api.ReasonURLRefused, "Only a web address is opened", nil)
	}
	if err := s.o.Plat.OpenURL(address); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonURLOpenFailed, "Could not open the address", err)
	}
	return nil
}

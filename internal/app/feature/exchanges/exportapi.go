package exchanges

import (
	"context"
	"path/filepath"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// ExportService is api.ExportAPI: the export and the import (ADR 0046 §4,
// §5, board 43). Every exported method is callable from the UI.
type ExportService struct {
	x *Exchanges
}

var _ api.ExportAPI = (*ExportService)(nil)

// NewExportService is the export and the import of x.
func NewExportService(x *Exchanges) *ExportService { return &ExportService{x: x} }

func (s *ExportService) ExportPlan(collection int64) (api.ExportPlan, error) {
	ctx := context.Background()
	in := c.CollectionID(collection)
	plan := api.ExportPlan{Name: exportName(time.Now()), Folder: s.x.DefaultFolder()}
	if in != 0 {
		col, err := s.x.collectionOf(ctx, in)
		if err != nil {
			return plan, err
		}
		plan.Collection, plan.Builtin = col.Name, col.Builtin
	}
	ids, err := s.x.Lib.ExportIDs(ctx, in)
	if err != nil {
		return plan, apierr.Store(err, apierr.NotBuilt())
	}
	all, err := s.x.Lib.CountQuery(ctx, c.Query{WholeLibrary: true, ShowHidden: true})
	if err != nil {
		return plan, apierr.Store(err, apierr.NotBuilt())
	}
	plan.Files, plan.AllFiles, plan.Bytes = len(ids), all, int64(len(ids))*exportLineBytes
	return plan, nil
}

// exportName is the default name of an export made on that day.
func exportName(at time.Time) string { return "reflib-export-" + at.Format("2006-01-02") + ".jsonl" }

// DefaultFolder is where an export goes by default: the folder of the last
// one, or Documents.
func (k *Exchanges) DefaultFolder() string {
	if path, _ := ReadLastExport(k.DataDir); path != "" {
		return filepath.Dir(path)
	}
	return k.DocumentsFolder()
}

// collectionOf is the collection with the ID.
func (k *Exchanges) collectionOf(ctx context.Context, id c.CollectionID) (c.Collection, error) {
	all, err := k.Lib.Collections(ctx, c.NsfwAll)
	if err != nil {
		return c.Collection{}, apierr.Store(err, apierr.NotBuilt())
	}
	for _, col := range all {
		if col.ID == id {
			return col, nil
		}
	}
	return c.Collection{}, apierr.New(api.APINotFound, api.ReasonCollectionUnknown, "The collection is gone", nil)
}

func (s *ExportService) Export(collection int64, folder, name string) error {
	if collection != 0 {
		if _, err := s.x.collectionOf(context.Background(), c.CollectionID(collection)); err != nil {
			return err
		}
	}
	return s.x.startExport(c.CollectionID(collection), folder, name)
}

func (s *ExportService) LastExport() (api.LastExport, error) {
	path, at := ReadLastExport(s.x.DataDir)
	return api.LastExport{Path: path, AtMs: base.Ms(at)}, nil
}

func (s *ExportService) PickExport(title, filter string) (string, error) {
	return s.x.ChooseFile(base.FileDialog{Title: title, Name: filter}, base.DialogExport)
}

func (s *ExportService) ReadHeader(path string) (api.ExportHeader, error) {
	ctx := s.x.Browse()
	f, h, _, err := s.x.openExport(ctx, path)
	if err != nil {
		return api.ExportHeader{}, err
	}
	_ = f.Close()
	return s.x.headerOut(ctx, path, h), nil
}

// headerOut is the header as the import's dialog shows it, each root with
// the same folder here when it exists.
func (k *Exchanges) headerOut(ctx context.Context, path string, h exchange.Header) api.ExportHeader {
	out := api.ExportHeader{
		Path: path, Version: h.Version, App: h.App, ExportedMs: h.ExportedAt, Files: h.Counts.Files,
		Tags: h.Counts.Tags, Aliases: h.Counts.Aliases, Collections: h.Counts.Collections, Views: h.Counts.Views,
		Collection: h.Collection, Roots: make([]api.ExportRoot, 0, len(h.Roots)),
	}
	for _, r := range h.Roots {
		root := api.ExportRoot{ID: r.ID, Path: r.Path, Library: r.Library, Files: r.Files}
		if e, err := k.Files.Stat(ctx, r.Path); err == nil && (e.Dir || e.Link) {
			root.Here = r.Path
		}
		out.Roots = append(out.Roots, root)
	}
	return out
}

func (s *ExportService) Import(path string, roots []api.RootChoice) error {
	return s.x.startImport(path, roots)
}

func (s *ExportService) Exchange() (api.Exchange, error) { return s.x.Now(), nil }

func (s *ExportService) StopExchange() error {
	s.x.StopExchange()
	return nil
}

func (s *ExportService) Unmatched(limit int) ([]api.UnmatchedFile, error) {
	return s.x.unmatched(limit)
}

func (s *ExportService) LookAgain() error { return s.x.lookAgain() }

func (s *ExportService) SaveUnmatched(title, name string) (string, error) {
	path, err := s.x.ChooseFile(base.FileDialog{Title: title, Save: true, Name: name}, base.DialogList)
	if err != nil || path == "" {
		return "", err
	}
	return path, s.x.saveUnmatched(s.x.Owner(c.BySaveList), path)
}

func (s *ExportService) RevealExport() error {
	path, _ := ReadLastExport(s.x.DataDir)
	if now := s.x.Now(); now.Kind == api.ExchangeExport && now.Export != nil {
		path = now.Export.Path
	}
	if path == "" {
		return apierr.New(api.APINotFound, api.ReasonFileUnknown, "There is no export", nil)
	}
	if err := s.x.Files.Reveal(s.x.Owner(c.ByOpen), path); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the export", err)
	}
	return nil
}

// PendingImport is the export the start-up window chose to fill this new
// library from, once; empty when there is none.
func (s *ExportService) PendingImport() (string, error) {
	if s.x.TakeImport == nil {
		return "", nil
	}
	return s.x.TakeImport(), nil
}

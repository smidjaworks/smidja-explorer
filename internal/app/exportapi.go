package app

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/api"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// ExportService is api.ExportAPI: the export and the import (ADR 0046 §4,
// §5, board 43). Every exported method is callable from the UI.
type ExportService struct {
	core *Core
}

var _ api.ExportAPI = (*ExportService)(nil)

func NewExportService(core *Core) *ExportService { return &ExportService{core: core} }

func (s *ExportService) ExportPlan(collection int64) (api.ExportPlan, error) {
	ctx := context.Background()
	in := c.CollectionID(collection)
	plan := api.ExportPlan{Name: exportName(time.Now()), Folder: s.core.exportFolder()}
	if in != 0 {
		col, err := s.core.collectionOf(ctx, in)
		if err != nil {
			return plan, err
		}
		plan.Collection, plan.Builtin = col.Name, col.Builtin
	}
	ids, err := s.core.Lib.ExportIDs(ctx, in)
	if err != nil {
		return plan, storeError(err, errNotBuilt())
	}
	all, err := s.core.Lib.QueryIDs(ctx, c.Query{WholeLibrary: true, ShowHidden: true})
	if err != nil {
		return plan, storeError(err, errNotBuilt())
	}
	plan.Files, plan.AllFiles, plan.Bytes = len(ids), len(all), int64(len(ids))*exportLineBytes
	return plan, nil
}

// exportName is the default name of an export made on that day.
func exportName(at time.Time) string { return "reflib-export-" + at.Format("2006-01-02") + ".jsonl" }

// exportFolder is where an export goes by default: the folder of the last
// one, or Documents.
func (k *Core) exportFolder() string {
	if path, _ := ReadLastExport(k.DataDir); path != "" {
		return filepath.Dir(path)
	}
	if places, err := k.Plat.Places(); err == nil {
		for _, p := range places {
			if p.Kind == "known" && p.Name == "Documents" {
				return p.Path
			}
		}
	}
	home, _ := os.UserHomeDir()
	return home
}

// collectionOf is the collection with the ID.
func (k *Core) collectionOf(ctx context.Context, id c.CollectionID) (c.Collection, error) {
	all, err := k.Lib.Collections(ctx)
	if err != nil {
		return c.Collection{}, storeError(err, errNotBuilt())
	}
	for _, col := range all {
		if col.ID == id {
			return col, nil
		}
	}
	return c.Collection{}, fail(api.APINotFound, api.ReasonCollectionUnknown, "The collection is gone", nil)
}

func (s *ExportService) Export(collection int64, folder, name string) error {
	if collection != 0 {
		if _, err := s.core.collectionOf(context.Background(), c.CollectionID(collection)); err != nil {
			return err
		}
	}
	return s.core.startExport(c.CollectionID(collection), folder, name)
}

func (s *ExportService) LastExport() (api.LastExport, error) {
	path, at := ReadLastExport(s.core.DataDir)
	return api.LastExport{Path: path, Ms: unixMs(at)}, nil
}

func (s *ExportService) PickExport(title, filter string) (string, error) {
	return s.core.pickFile(title, false, filter)
}

// pickFile asks with the system's dialog; a failure is logged and taken as
// cancelled.
func (k *Core) pickFile(title string, save bool, name string) (string, error) {
	if k.PickFile == nil {
		return "", errNotBuilt()
	}
	path, err := k.PickFile(title, save, name)
	if err != nil {
		log.Printf("file dialog: %v", err)
		return "", nil
	}
	return path, nil
}

func (s *ExportService) ReadHeader(path string) (api.ExportHeader, error) {
	ctx := browse()
	f, h, _, err := s.core.openExport(ctx, path)
	if err != nil {
		return api.ExportHeader{}, err
	}
	_ = f.Close()
	return s.core.headerOut(ctx, path, h), nil
}

// headerOut is the header as the import's dialog shows it, each root with
// the same folder here when it exists.
func (k *Core) headerOut(ctx context.Context, path string, h exchange.Header) api.ExportHeader {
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
	return s.core.startImport(path, roots)
}

func (s *ExportService) Exchange() (api.Exchange, error) { return s.core.exchangeNow(), nil }

func (s *ExportService) StopExchange() error {
	s.core.stopExchange()
	return nil
}

func (s *ExportService) Unmatched(limit int) ([]api.UnmatchedFile, error) {
	return s.core.unmatched(limit)
}

func (s *ExportService) LookAgain() error { return s.core.lookAgain() }

func (s *ExportService) SaveUnmatched(title, name string) (string, error) {
	path, err := s.core.pickFile(title, true, name)
	if err != nil || path == "" {
		return "", err
	}
	return path, s.core.saveUnmatched(owner(c.BySaveList), path)
}

func (s *ExportService) RevealExport() error {
	path, _ := ReadLastExport(s.core.DataDir)
	if now := s.core.exchangeNow(); now.Kind == api.ExchangeExport && now.Export != nil {
		path = now.Export.Path
	}
	if path == "" {
		return fail(api.APINotFound, api.ReasonFileUnknown, "There is no export", nil)
	}
	if err := s.core.Files.Reveal(owner(c.ByOpen), path); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the export", err)
	}
	return nil
}

// PendingImport is the export the start-up window chose to fill this new
// library from, once; empty when there is none.
func (s *ExportService) PendingImport() (string, error) {
	if s.core.Integrity == nil {
		return "", nil
	}
	return s.core.Integrity.TakeImport(), nil
}

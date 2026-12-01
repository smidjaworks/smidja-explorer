package main

import (
	"context"
	"io/fs"
	"path/filepath"

	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// seedFile is a file as the later steps need it.
type seedFile struct {
	id   c.FileID
	dir  c.DirID
	at   int64 // created, Unix nanoseconds
	site string
}

// scan records every folder and file of the tree, oldest file first in
// each folder, and makes the tree a library folder.
func (s *seeder) scan(ctx context.Context, tree string) error {
	byDir := map[string][]c.ScanEntry{}
	var order []string
	err := filepath.WalkDir(tree, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		if _, ok := byDir[dir]; !ok {
			order = append(order, dir)
		}
		byDir[dir] = append(byDir[dir], c.ScanEntry{
			Name: d.Name(), Kind: index.KindOf(d.Name()), Size: info.Size(),
			CreatedAt: info.ModTime(), ModifiedAt: info.ModTime(),
		})
		return nil
	})
	if err != nil {
		return err
	}
	for _, dir := range order {
		if err := s.scanDir(ctx, dir, byDir[dir]); err != nil {
			return err
		}
	}
	top, err := s.lib.EnsureDir(ctx, tree)
	if err != nil {
		return err
	}
	return s.lib.SetLibrary(ctx, top.ID, true)
}

// scanDir records one folder's files and reads back their IDs.
func (s *seeder) scanDir(ctx context.Context, dir string, entries []c.ScanEntry) error {
	if err := s.lib.UpsertScan(ctx, dir, entries); err != nil {
		return err
	}
	d, err := s.lib.DirByPath(ctx, dir)
	if err != nil {
		return err
	}
	dated, err := s.lib.QueryDated(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortCreated, Ascending: true}}})
	if err != nil {
		return err
	}
	for _, f := range dated {
		s.files = append(s.files, seedFile{id: f.ID, dir: d.ID, at: f.At.UnixNano()})
	}
	return nil
}

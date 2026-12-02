package main

import (
	"context"

	c "reflib/internal/contracts"
	"reflib/internal/index"
	"reflib/internal/platform"
)

// seedFile is a file as the later steps need it.
type seedFile struct {
	id   c.FileID
	dir  c.DirID
	at   int64 // created, Unix nanoseconds
	site string
}

// scan records every folder and file of the tree as the app's scanner does,
// makes the tree a library folder, and reads back the files, oldest first
// in each folder.
func (s *seeder) scan(ctx context.Context, tree string) error {
	ctx = c.WithActor(ctx, c.Actor{By: "tool.perfseed"})
	scanner := &index.Scanner{Store: s.lib, Files: platform.NewFiles()}
	if _, err := scanner.ScanTree(ctx, tree, nil); err != nil {
		return err
	}
	top, err := s.lib.EnsureDir(ctx, tree)
	if err != nil {
		return err
	}
	if err := s.lib.SetLibrary(ctx, top.ID, true); err != nil {
		return err
	}
	return s.readBack(ctx, top)
}

// readBack lists the files of d and every folder below it, a folder at a
// time, oldest first in each.
func (s *seeder) readBack(ctx context.Context, d c.Dir) error {
	dated, err := s.lib.QueryDated(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortCreated, Ascending: true}}})
	if err != nil {
		return err
	}
	for _, f := range dated {
		s.files = append(s.files, seedFile{id: f.ID, dir: d.ID, at: f.At.UnixNano()})
	}
	subdirs, err := s.lib.ChildDirs(ctx, d.ID)
	if err != nil {
		return err
	}
	for _, sub := range subdirs {
		if err := s.readBack(ctx, sub); err != nil {
			return err
		}
	}
	return nil
}

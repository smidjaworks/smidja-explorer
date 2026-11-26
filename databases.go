package main

import (
	"context"
	"io"
	"log"
	"path/filepath"

	"reflib/internal/app"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/sqlitedb"
	"reflib/internal/thumbs/sqlitethumbs"
)

// database is one database file the app opens at start.
type database struct {
	schema  sqlitedb.Schema
	path    string
	open    func(ctx context.Context) error // opens and closes it, which brings it up to date
	hasCopy bool
}

// databasesOf are the database files of the data folder dir.
func databasesOf(dir string) []database {
	lib := filepath.Join(dir, sqlitelib.FileName)
	thumbs := filepath.Join(dir, sqlitethumbs.FileName)
	return []database{
		{schema: sqlitelib.Schema, path: lib, open: openClose(sqlitelib.Open, lib), hasCopy: true},
		{schema: sqlitethumbs.Schema, path: thumbs, open: openClose(sqlitethumbs.Open, thumbs)},
	}
}

// openClose opens the store at path and closes it again.
func openClose[S io.Closer](open func(context.Context, string) (S, error), path string) func(context.Context) error {
	return func(ctx context.Context) error {
		s, err := open(ctx, path)
		if err != nil {
			return err
		}
		return s.Close()
	}
}

// databasesFirst shows the start-up window in place of the app when a
// database of the data folder was written by a newer app, or needs an
// update after this one was updated, and reports whether it did (design
// board "Start-up"). A newer file is never opened or changed.
func databasesFirst(folder app.DataFolder) bool {
	dir := folder.Path
	updates, newer := updatesOf(dir)
	if newer == "" && len(updates) == 0 {
		return false
	}
	sh := &shell{dataDir: dir} // what happens is written in the data folder's log
	sh.startLog()
	defer sh.closeLog()
	if newer != "" {
		log.Printf("start-up: %s was written by a newer version of the app; it is not opened", newer)
		runStartup(dir, func(pick func(string) (string, error), restart, quit func()) *app.StartupService {
			return app.NewNewerService(folder, newer, sqlitelib.FileName, version, pick, restart, quit)
		})
		return true
	}
	runStartup(dir, func(_ func(string) (string, error), restart, quit func()) *app.StartupService {
		return app.NewUpdatingService(dir, updates, restart, quit)
	})
	return true
}

// updatesOf reads the state of each database of dir: the ones that need an
// update, or the path of one from a newer app.
func updatesOf(dir string) (updates []app.DatabaseUpdate, newer string) {
	for _, db := range databasesOf(dir) {
		st, err := db.schema.State(context.Background(), db.path)
		if err != nil {
			log.Fatalf("read the schema of %s: %v", db.path, err)
		}
		if st.Newer != "" {
			return nil, db.path
		}
		if st.Update() {
			updates = append(updates, app.DatabaseUpdate{Path: db.path, Run: db.open, HasCopy: db.hasCopy})
		}
	}
	return updates, ""
}

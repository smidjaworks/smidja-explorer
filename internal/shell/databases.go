package shell

import (
	"cmp"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/app/feature/exchanges"

	"reflib/internal/api"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/contracts"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/sqlitedb"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/vectors/sqlitevec"
)

// database is one database file the app opens at start.
type database struct {
	schema  sqlitedb.Schema
	path    string
	open    func(ctx context.Context) error // opens and closes it, which brings it up to date
	hasCopy bool
	verify  func(ctx context.Context) error // checks it after an update; nil checks nothing
	remade  bool                            // set aside and made again when damaged (openRemakeable)
}

// databasesOf are the database files of the data folder dir.
func databasesOf(dir string) []database {
	lib := filepath.Join(dir, sqlitelib.FileName)
	thumbs := filepath.Join(dir, sqlitethumbs.FileName)
	vecs := filepath.Join(dir, sqlitevec.FileName)
	texts := filepath.Join(dir, sqlitevec.TextFileName)
	return []database{
		{schema: sqlitelib.Schema, path: lib, open: openClose(sqlitelib.Open, lib), hasCopy: true, verify: verifyLibrary(lib)},
		{schema: sqlitethumbs.Schema, path: thumbs, open: openClose(sqlitethumbs.Open, thumbs), remade: true},
		{schema: sqlitevec.Schema, path: vecs, open: openClose(sqlitevec.Open, vecs), remade: true},
		{schema: sqlitevec.Schema, path: texts, open: openClose(sqlitevec.Open, texts), remade: true},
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

// verifyLibrary checks library.db after an update: the links between rows,
// then the quick check (ADR 0046 §6).
func verifyLibrary(path string) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if err := sqlitedb.ForeignKeyCheck(ctx, path); err != nil {
			return err
		}
		return sqlitedb.QuickCheckReadOnly(ctx, path)
	}
}

// databasesFirst shows the start-up window in place of the app when a
// database of the data folder was written by a newer app, or needs an
// update after this one was updated, or library.db is to be checked first
// (after an update or an unclean end), and reports whether it did (design
// boards "Start-up" and 44). A newer file is never opened or changed, and a
// damaged one is never updated.
func databasesFirst(folder datafolder.DataFolder, plat contracts.Platform, gw *gateway, sessions *datafolder.Sessions, lang *datafolder.LanguageService) bool {
	dir := folder.Path
	lib := filepath.Join(dir, sqlitelib.FileName)
	restore := datafolder.PendingRestore(dir, lib, sessions) // first: it finishes a restore cut short
	updates, newer := updatesOf(dir)
	reason := startReason(newer, restore, lib, sessions, plat, len(updates) > 0)
	if newer == "" && reason == "" && len(updates) == 0 {
		return false
	}
	sh := &shell{dataDir: dir} // what happens is written in the data folder's log
	sh.startLog()
	defer sh.closeLog()
	switch {
	case newer != "":
		log.Printf("start-up: %s was written by a newer version of the app; it is not opened", newer)
		runStartup(dir, lang, func(pick func(string) (string, error), restart, quit func()) *datafolder.StartupService {
			return datafolder.NewNewerService(folder, newer, sqlitelib.FileName, version, pick, restart, quit)
		})
	case reason == "" && !sqlitedb.Exists(lib):
		runStartup(dir, lang, func(_ func(string) (string, error), restart, quit func()) *datafolder.StartupService {
			return datafolder.NewUpdatingService(dir, updates, restart, quit)
		})
	default:
		plan := checkPlan(dir, lib, cmp.Or(reason, api.CheckUpdated), plat, gw)
		plan.Restore = restore
		runStartupSized(dir, lang, checkWindow, func(_ func(string) (string, error), restart, quit func()) *datafolder.StartupService {
			return datafolder.NewCheckingService(dir, plan, updates, sessions, restart, quit)
		})
	}
	return true
}

// startReason is why library.db is checked in the start-up window, or ""
// for no check: not when a newer app wrote a database; a restore the owner
// chose (board 122) before any other reason.
func startReason(newer, restore, lib string, sessions *datafolder.Sessions, plat contracts.Platform, updateDue bool) string {
	switch {
	case newer != "":
		return ""
	case restore != "":
		return api.CheckRestore
	case sqlitedb.Exists(lib):
		return sessions.Now().CheckReason(plat.ProcessRunning, lastVersion(lib), version, updateDue)
	}
	return ""
}

// checkPlan is what the start-up window checks in library.db at lib.
func checkPlan(dir, lib, reason string, plat contracts.Platform, gw *gateway) datafolder.LibraryCheckPlan {
	return datafolder.LibraryCheckPlan{
		Path: lib, Reason: reason, Version: version,
		Settle: func(ctx context.Context) error {
			l, err := sqlitelib.Open(ctx, lib) // up to date by now: nothing is migrated
			if err != nil {
				return err
			}
			defer l.Close()
			return datafolder.RecordVersion(ctx, l, version)
		},
		ReadBytes:  func() (int64, error) { return plat.ProcessReadBytes(os.Getpid()) },
		LastExport: func() (string, time.Time) { return exchanges.ReadLastExport(dir) },
		ShowLog: func() error {
			return gw.files.Reveal(gw.run.Acting(context.Background(), contracts.ByOpen, ""), filepath.Join(datafolder.LogDir(dir), datafolder.LogName))
		},
	}
}

// lastVersion is the version that last opened the library at path, read
// without changing it; empty when it cannot be read.
func lastVersion(path string) string {
	l, err := sqlitelib.OpenReadOnly(path)
	if err != nil {
		return ""
	}
	defer l.Close()
	v, err := datafolder.LastVersion(context.Background(), l)
	if err != nil {
		log.Printf("start-up: the version that last opened the library: %v", err)
	}
	return v
}

// updatesOf reads the state of each database of dir: the ones that need an
// update, or the path of one from a newer app.
func updatesOf(dir string) (updates []datafolder.DatabaseUpdate, newer string) {
	for _, db := range databasesOf(dir) {
		st, err := db.schema.State(context.Background(), db.path)
		if err != nil && db.remade && sqlitedb.IsCorrupt(err) {
			log.Printf("start-up: %s is damaged; it is set aside and made again when opened: %v", db.path, err)
			continue
		}
		if err != nil {
			log.Fatalf("read the schema of %s: %v", db.path, err)
		}
		if st.Newer != "" {
			return nil, db.path
		}
		if st.Update() {
			updates = append(updates, datafolder.DatabaseUpdate{Path: db.path, Run: db.open, HasCopy: db.hasCopy, Verify: db.verify})
		}
	}
	return updates, ""
}

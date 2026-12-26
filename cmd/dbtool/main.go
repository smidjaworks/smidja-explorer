// Command dbtool looks after the schema of the app's database files:
// library.db, thumbs.db and vectors.db. The app applies pending migrations by
// itself when it opens a file; this tool is for development: seeing what is
// applied, undoing a migration while writing it, and starting a new one.
//
//	dbtool status             what is applied and what is pending
//	dbtool migrate            apply everything pending
//	dbtool rollback           undo the last group that was applied
//	dbtool new <name>         create an empty up and down script
//
// -store says which file's schema: library (the default), thumbs or vectors.
// -db names the file; without it the tool uses the one in the app's own data
// folder. For example: dbtool -store thumbs status.
// migrate and rollback refuse while the app runs on the folder the file is
// in: quit it from the tray first. rollback refuses a file that is not there;
// migrate makes one.
// Run it through the tasks db:status, db:migrate, db:rollback and db:new.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"
	"reflib/internal/sqlitedb"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/vectors/sqlitevec"
)

// store is one database file the tool knows: its name in the data folder
// and its schema.
type store struct {
	fileName string
	schema   sqlitedb.Schema
}

var stores = map[string]store{
	"library": {sqlitelib.FileName, sqlitelib.Schema},
	"thumbs":  {sqlitethumbs.FileName, sqlitethumbs.Schema},
	"vectors": {sqlitevec.FileName, sqlitevec.Schema},
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "dbtool:", err)
		os.Exit(1)
	}
}

// options is what the command line says.
type options struct {
	store   string // library, thumbs or vectors
	path    string // the database file; empty for the one in the data folder
	command string
	name    string // of the new migration
}

// parse reads the command line. Flags may stand before or after the command.
func parse(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("dbtool", flag.ContinueOnError)
	flags.StringVar(&o.path, "db", "", "the database file; default: the store's file in the app's data folder")
	flags.StringVar(&o.store, "store", "library", "whose schema: library, thumbs or vectors")
	words := []string{"", ""} // the command and the name
	for i := 0; ; i++ {
		if err := flags.Parse(args); err != nil {
			return o, err
		}
		if flags.NArg() == 0 {
			break
		}
		if i < len(words) {
			words[i] = flags.Arg(0)
		}
		args = flags.Args()[1:]
	}
	o.command, o.name = words[0], words[1]
	return o, nil
}

func run(ctx context.Context, args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	st, ok := stores[o.store]
	if !ok {
		return fmt.Errorf("unknown store %q; want library, thumbs or vectors", o.store)
	}
	switch o.command {
	case "new":
		return create(st.schema, o.name)
	case "status", "migrate", "rollback":
	default: // before anything is opened or created
		return fmt.Errorf("unknown command %q; want status, migrate, rollback or new <name>", o.command)
	}
	if o.path == "" {
		if o.path, err = defaultPath(st); err != nil {
			return err
		}
	}
	if o.command == "status" {
		return status(ctx, o.store, st.schema, o.path)
	}
	if err := changeable(platform.New(), o.command, o.path); err != nil {
		return err
	}
	db, err := sqlitedb.Connect(o.path)
	if err != nil {
		return err
	}
	defer db.Close()
	fmt.Println(o.store+":", o.path)
	return change(ctx, o.command, st.schema, db, o.path)
}

// defaultPath is the store's file in the data folder the app uses, found
// as the app finds it: REFLIB_DATA, else the system's default and the
// folder its bootstrap file names.
func defaultPath(st store) (string, error) {
	folders, err := instance.FindFolders(platform.New().DataDir, os.ReadFile)
	if err != nil {
		return "", err
	}
	return filepath.Join(folders.Data, st.fileName), nil
}

// changeable refuses what must not be changed: a file whose folder a copy
// of the app serves, as its queries would meet tables and columns that are
// gone, and for rollback a file that is not there, which would be made. The
// app is asked for by the folder's path as it is and with its links followed,
// since its channel is named after the path it was given.
func changeable(channel contracts.LocalChannel, command, path string) error {
	if _, err := os.Stat(path); err != nil && command == "rollback" {
		return fmt.Errorf("rollback undoes migrations of an existing file and creates none; %s is not there (%w)", path, err)
	}
	folder, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return err
	}
	folders := []string{folder}
	if followed, err := filepath.EvalSymlinks(folder); err == nil {
		folders = append(folders, followed)
	}
	for _, f := range folders {
		if err := notServed(channel, f); err != nil {
			return err
		}
	}
	return nil
}

// notServed is an error while a copy of the app serves the data folder, or
// when that cannot be told.
func notServed(channel contracts.LocalChannel, folder string) error {
	conn, err := channel.DialLocal(instance.PipeName(folder))
	switch {
	case errors.Is(err, contracts.ErrNoListener), errors.Is(err, contracts.ErrNotOnThisSystem):
		return nil
	case err != nil:
		return fmt.Errorf("does the app run on %s? %w", folder, err)
	}
	_ = conn.Close()
	return fmt.Errorf("the app runs on %s: quit it from the tray first", folder)
}

// change runs migrate or rollback, the commands that change the file.
func change(ctx context.Context, command string, schema sqlitedb.Schema, db *bun.DB, path string) error {
	if command == "rollback" {
		ran, err := schema.Rollback(ctx, db, path)
		return report("rolled back", ran, err)
	}
	ran, err := schema.Migrate(ctx, db, path)
	return report("applied", ran, err)
}

func report(what string, names []string, err error) error {
	for _, n := range names {
		fmt.Println(what+":", n)
	}
	if err == nil && len(names) == 0 {
		fmt.Println("nothing to do")
	}
	return err
}

// status lists what the file holds. It only reads: a file that is not
// there is refused, not created, and the table of migrations is not made.
func status(ctx context.Context, name string, schema sqlitedb.Schema, path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("status reads an existing file and creates none; %s is not there (%w)", path, err)
	}
	db, err := sqlitedb.ConnectReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	fmt.Println(name+":", path)
	all, newer, err := schema.Read(ctx, db)
	if err != nil {
		return err
	}
	if newer != "" {
		fmt.Println("written by a newer build: it holds migration", newer)
	}
	for _, mig := range all {
		state := "pending"
		if mig.IsApplied() {
			state = "applied " + mig.MigratedAt.Local().Format("2006-01-02 15:04")
		}
		fmt.Printf("%-24s %s_%s\n", state, mig.Name, mig.Comment)
	}
	return nil
}

// create writes an empty pair of scripts into the store's migrations folder.
// It must be run from the repository root.
func create(schema sqlitedb.Schema, name string) error {
	if _, err := os.Stat(schema.Dir); err != nil {
		return fmt.Errorf("run this from the repository root: %w", err)
	}
	if !migrationName.MatchString(name) {
		return fmt.Errorf("a migration's name is of a-z, 0-9, _ and -, not %q", name)
	}
	stamp, err := nextStamp(schema.Dir, time.Now())
	if err != nil {
		return err
	}
	for _, way := range []string{"up", "down"} {
		path := filepath.Join(schema.Dir, fmt.Sprintf("%d_%s.tx.%s.sql", stamp, name, way))
		if err := os.WriteFile(path, []byte(stub), 0o644); err != nil {
			return err
		}
		fmt.Println("created:", path)
	}
	return nil
}

// migrationName is what the name of a migration may be.
var migrationName = regexp.MustCompile(`^[0-9a-z_-]+$`)

// stampStep is what is added to the newest stamp when the clock is not
// past it.
const stampStep = 10

// nextStamp is the number a new migration's files start with: the time now
// in UTC, or, when the folder holds a migration with that number or a later
// one, the next after the newest. Migrations run in the order of their
// numbers, so a new one is never put before one there.
func nextStamp(dir string, now time.Time) (int64, error) {
	stamp, err := strconv.ParseInt(now.UTC().Format("20060102150405"), 10, 64)
	if err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	for _, e := range entries {
		number, _, _ := strings.Cut(e.Name(), "_")
		if n, err := strconv.ParseInt(number, 10, 64); err == nil && n >= stamp {
			stamp = n + stampStep
		}
	}
	return stamp, nil
}

// stub is what a new script starts as.
const stub = `-- What this changes and why.
-- One statement per block; blocks are separated by a line holding --bun:split

SELECT 1;

--bun:split
SELECT 1;
`

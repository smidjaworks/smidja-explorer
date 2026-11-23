// Command dbtool looks after the schema of library.db. The app applies
// pending migrations by itself when it starts; this tool is for development:
// seeing what is applied, undoing a migration while writing it, and starting
// a new one.
//
//	dbtool status             what is applied and what is pending
//	dbtool migrate            apply everything pending
//	dbtool rollback           undo the last group that was applied
//	dbtool new <name>         create an empty up and down script
//
// -db names the file; without it the tool uses the app's own data folder.
// Run it through the tasks db:status, db:migrate, db:rollback and db:new.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/uptrace/bun"

	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "dbtool:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("dbtool", flag.ContinueOnError)
	path := flags.String("db", "", "the library file; default: library.db in the app's data folder")
	if err := flags.Parse(args); err != nil {
		return err
	}
	command, name := flags.Arg(0), flags.Arg(1)
	if command == "new" {
		return create(ctx, name)
	}
	if *path == "" {
		dir, err := platform.New().DataDir()
		if err != nil {
			return err
		}
		*path = filepath.Join(dir, sqlitelib.FileName)
	}
	db, err := sqlitelib.Connect(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	fmt.Println("library:", *path)

	switch command {
	case "status":
		return status(ctx, db)
	case "migrate":
		ran, err := sqlitelib.Migrate(ctx, db, *path)
		return report("applied", ran, err)
	case "rollback":
		ran, err := sqlitelib.Rollback(ctx, db, *path)
		return report("rolled back", ran, err)
	}
	return fmt.Errorf("unknown command %q; want status, migrate, rollback or new <name>", command)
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

func status(ctx context.Context, db *bun.DB) error {
	m, err := sqlitelib.Migrator(db)
	if err != nil {
		return err
	}
	if err := m.Init(ctx); err != nil {
		return err
	}
	all, err := m.MigrationsWithStatus(ctx)
	if err != nil {
		return err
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

// create writes an empty pair of scripts into the migrations folder. It must
// be run from the repository root.
func create(ctx context.Context, name string) error {
	if _, err := os.Stat(sqlitelib.MigrationsDir); err != nil {
		return fmt.Errorf("run this from the repository root: %w", err)
	}
	m, err := sqlitelib.Migrator(nil) // writing the files needs no database
	if err != nil {
		return err
	}
	files, err := m.CreateTxSQLMigrations(ctx, name)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := os.WriteFile(f.Path, []byte(stub), 0o644); err != nil {
			return err
		}
		fmt.Println("created:", f.Path)
	}
	return nil
}

// stub is what a new script starts as.
const stub = `-- What this changes and why.
-- One statement per block; blocks are separated by a line holding --bun:split

SELECT 1;

--bun:split
SELECT 1;
`

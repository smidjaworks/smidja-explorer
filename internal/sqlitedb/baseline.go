package sqlitedb

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// ErrTooOld means the file holds some of the migrations a baseline replaced
// but not all: it was last opened by a build older than the last of them,
// and this build no longer has the scripts that would bring it up to date.
// A build from before the baseline opens it, and then this one can.
var ErrTooOld = errors.New("the file was written by a version of the app too old to update")

// replaced reports whether the file records every migration s.Replaces
// names: a file from before the baseline, whose schema was the baseline's
// when the last of them ran. Migrations after the baseline it may hold as
// well. A file that records some of them but not all is ErrTooOld. The
// table of migrations must be there.
func (s Schema) replaced(ctx context.Context, db bun.IDB) (bool, error) {
	if len(s.Replaces) == 0 {
		return false, nil
	}
	var names []string
	err := db.NewSelect().TableExpr(migrationsTable).ColumnExpr("name").Scan(ctx, &names)
	if err != nil {
		return false, err
	}
	old := map[string]bool{}
	for _, name := range s.Replaces {
		old[name] = true
	}
	hits := 0
	for _, name := range names {
		if old[name] {
			hits++
		}
	}
	switch {
	case hits == 0:
		return false, nil
	case hits == len(s.Replaces):
		return true, nil
	default:
		return false, ErrTooOld
	}
}

// adopt records the baseline in place of the migrations it replaced, when
// the file holds all of those; the later ones it holds stay recorded. The schema is not touched: it is the
// baseline's already. A file that is copied before a change is copied
// first.
func (s Schema) adopt(ctx context.Context, db *bun.DB, path string) error {
	ok, err := s.replaced(ctx, db)
	if err != nil || !ok {
		return err
	}
	base, err := s.baseline()
	if err != nil {
		return err
	}
	if s.CopyBeforeChange {
		if err := backUp(ctx, db, path); err != nil {
			return err
		}
	}
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewDelete().TableExpr(migrationsTable).
			Where("name IN (?)", bun.List(s.Replaces)).Exec(ctx)
		if err != nil {
			return err
		}
		row := &migrate.Migration{Name: base.Name, GroupID: 1, MigratedAt: time.Now()}
		_, err = tx.NewInsert().Model(row).ModelTableExpr(migrationsTable).Exec(ctx)
		return err
	})
}

// baseline is the schema's first migration, the one Replaces stands behind.
func (s Schema) baseline() (migrate.Migration, error) {
	set, err := s.migrations()
	if err != nil {
		return migrate.Migration{}, err
	}
	sorted := set.Sorted()
	if len(sorted) == 0 {
		return migrate.Migration{}, errors.New("the schema has no migrations")
	}
	return sorted[0], nil
}

// asAdopted is what Read reports for a file that adopt would change: the
// baseline applied and the later migrations as the file records them, as
// the file will be once it is opened.
func asAdopted(all migrate.MigrationSlice) migrate.MigrationSlice {
	out := make(migrate.MigrationSlice, len(all))
	copy(out, all)
	if len(out) > 0 {
		out[0].ID = 1
		out[0].GroupID = 1
		out[0].MigratedAt = time.Now()
	}
	return out
}

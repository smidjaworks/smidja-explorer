package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// asideKey is the key a hidden row is set aside under: one no name or path
// can have (a name never holds a slash, a clean path never two), so no
// listing matches it again.
func asideKey(k string, id int64) string { return k + "//aside/" + strconv.FormatInt(id, 10) }

func (l *Library) RenameFile(ctx context.Context, id c.FileID, name string, kind c.MediaKind) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var row fileRow
		if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
			return noRow(err)
		}
		k := key(name)
		if k != row.NameKey {
			if err := setFileAside(ctx, tx, row.DirID, k); err != nil {
				return err
			}
		}
		ext := c.FileExt(name)
		q := tx.NewUpdate().Model((*fileRow)(nil)).
			Set("name = ?", name).Set("name_key = ?", k).Set("ext = ?", ext).Set("kind = ?", kind).
			Where("id = ?", row.ID)
		if ext != row.Ext {
			q = q.Set("probed = ?", false)
		}
		_, err := q.Exec(ctx)
		return err
	})
}

// setFileAside moves a hidden row off the name k in a folder. A row on
// screen there is ErrNameTaken.
func setFileAside(ctx context.Context, tx bun.Tx, dir int64, k string) error {
	var other fileRow
	err := tx.NewSelect().Model(&other).Where("dir_id = ?", dir).Where("name_key = ?", k).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !other.Missing && other.DeletedAt == 0 {
		return c.ErrNameTaken
	}
	_, err = tx.NewUpdate().Model((*fileRow)(nil)).Set("name_key = ?", asideKey(k, other.ID)).
		Where("id = ?", other.ID).Exec(ctx)
	return err
}

func (l *Library) RenameDir(ctx context.Context, id c.DirID, name string) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var row dirRow
		if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
			return noRow(err)
		}
		if row.ParentID == 0 {
			return fmt.Errorf("rename %s: a drive keeps its name", row.Path)
		}
		newPath := c.CleanDirPath(filepath.Join(filepath.Dir(row.Path), name))
		if newKey := c.PathKey(newPath); newKey != row.PathKey {
			if err := setDirsAside(ctx, tx, newKey); err != nil {
				return err
			}
		}
		if _, err := tx.NewUpdate().Model((*dirRow)(nil)).Set("name = ?", name).Where("id = ?", row.ID).Exec(ctx); err != nil {
			return err
		}
		return movePaths(ctx, tx, row.Path, newPath)
	})
}

// subtree is the folder at the key and every folder below it.
func subtree(ctx context.Context, tx bun.Tx, k string) ([]dirRow, error) {
	below := k + string(filepath.Separator)
	var rows []dirRow
	err := tx.NewSelect().Model(&rows).
		WhereOr("path_key = ?", k).
		WhereOr("substr(path_key, 1, ?) = ?", utf8.RuneCountInString(below), below).
		Scan(ctx)
	return rows, err
}

// setDirsAside moves missing folder rows off the paths a folder takes. A
// folder on screen there is ErrNameTaken.
func setDirsAside(ctx context.Context, tx bun.Tx, k string) error {
	rows, err := subtree(ctx, tx, k)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if !r.Missing {
			return c.ErrNameTaken
		}
	}
	for _, r := range rows {
		if _, err := tx.NewUpdate().Model((*dirRow)(nil)).Set("path_key = ?", asideKey(r.PathKey, r.ID)).
			Where("id = ?", r.ID).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// movePaths gives the folder at from and every folder below it the path
// under to. Keys are worked out here: SQLite's lower() folds ASCII only.
func movePaths(ctx context.Context, tx bun.Tx, from, to string) error {
	rows, err := subtree(ctx, tx, c.PathKey(from))
	if err != nil {
		return err
	}
	for _, r := range rows {
		if len(r.Path) < len(from) || !strings.EqualFold(r.Path[:len(from)], from) {
			return fmt.Errorf("rename %s: %s is not below it", from, r.Path)
		}
		path := to + r.Path[len(from):]
		if _, err := tx.NewUpdate().Model((*dirRow)(nil)).Set("path = ?", path).Set("path_key = ?", c.PathKey(path)).
			Where("id = ?", r.ID).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// noRow turns "no rows" into ErrNoRow.
func noRow(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return c.ErrNoRow
	}
	return err
}

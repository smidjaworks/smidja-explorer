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
func asideKey(k string, id int64) string { return k + asideMark + strconv.FormatInt(id, 10) }

const asideMark = "//aside/"

func (l *Library) MoveFile(ctx context.Context, id c.FileID, dir c.DirID, name string, kind c.MediaKind) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var row fileRow
		if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
			return found(err)
		}
		k := c.NameKey(name)
		if k != row.NameKey || int64(dir) != row.DirID {
			if err := setFileAside(ctx, tx, int64(dir), k); err != nil {
				return err
			}
		}
		ext := c.FileExt(name)
		q := tx.NewUpdate().Model((*fileRow)(nil)).
			Set("dir_id = ?", int64(dir)).Set("name = ?", name).Set("name_key = ?", k).Set("ext = ?", ext).Set("kind = ?", kind).
			Where("id = ?", row.ID)
		if ext != row.Ext {
			q = q.Set("probed = ?", false)
		}
		if _, err := q.Exec(ctx); err != nil {
			return err
		}
		return syncPinPaths(ctx, tx)
	})
}

func (l *Library) SetFileAside(ctx context.Context, id c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var row fileRow
		if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
			return found(err)
		}
		if strings.Contains(row.NameKey, asideMark) {
			return nil
		}
		return setFileAside(ctx, tx, row.DirID, row.NameKey)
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

func (l *Library) MoveDir(ctx context.Context, id, parent c.DirID, name string) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		row, up, err := movedDirs(ctx, tx, id, parent)
		if err != nil {
			return err
		}
		newPath := c.CleanDirPath(filepath.Join(up.Path, name))
		if newKey := c.PathKey(newPath); newKey != row.PathKey {
			if err := setDirsAside(ctx, tx, newKey); err != nil {
				return err
			}
		}
		if err := placeDir(ctx, tx, row, up, name); err != nil {
			return err
		}
		if err := movePaths(ctx, tx, row.Path, newPath); err != nil {
			return err
		}
		if err := syncViewPaths(ctx, tx); err != nil {
			return err
		}
		return syncPinPaths(ctx, tx)
	})
}

// movedDirs reads the folder to move and its new parent, and refuses a
// move of a drive or into the folder itself or below it.
func movedDirs(ctx context.Context, tx bun.Tx, id, parent c.DirID) (row, up dirRow, err error) {
	if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
		return row, up, found(err)
	}
	if err := tx.NewSelect().Model(&up).Where("id = ?", int64(parent)).Scan(ctx); err != nil {
		return row, up, found(err)
	}
	if row.ParentID == 0 {
		return row, up, fmt.Errorf("move %s: a drive keeps its name and place", row.Path)
	}
	if c.Within(up.Path, row.Path) {
		return row, up, fmt.Errorf("move %s into %s: %w", row.Path, up.Path, c.ErrIntoItself)
	}
	return row, up, nil
}

// placeDir gives the folder its new name and parent; a folder that changes
// parent has its subtree marked, since it may come into the library or go
// out of it.
func placeDir(ctx context.Context, tx bun.Tx, row, up dirRow, name string) error {
	if _, err := tx.NewUpdate().Model((*dirRow)(nil)).Set("name = ?", name).Set("parent_id = ?", up.ID).
		Where("id = ?", row.ID).Exec(ctx); err != nil {
		return err
	}
	if up.ID != row.ParentID {
		return markSubtree(ctx, tx, row.ID)
	}
	return nil
}

// subtree is the folder at the key and every folder below it. A row set
// aside keeps the path it had, so its key starts with that path: it is not
// one of them.
func subtree(ctx context.Context, tx bun.Tx, k string) ([]dirRow, error) {
	below := k + string(filepath.Separator)
	var rows []dirRow
	err := tx.NewSelect().Model(&rows).
		Where("path_key = ? OR substr(path_key, 1, ?) = ?", k, utf8.RuneCountInString(below), below).
		Where("instr(path_key, ?) = 0", asideMark).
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
		if len(r.Path) < len(from) || !c.SamePath(r.Path[:len(from)], from) {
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

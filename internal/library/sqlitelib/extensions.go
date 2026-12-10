package sqlitelib

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The extensions the owner registered and what they found
// (docs/design/extensions.md §14). Neither table marks an area.

// extensionRow is one row of the table extensions.
type extensionRow struct {
	bun.BaseModel `bun:"table:extensions,alias:ex"`

	ID             string  `bun:"id,pk"`
	Name           string  `bun:"name"`
	Version        string  `bun:"version"`
	Form           string  `bun:"form"`
	Path           string  `bun:"path"`
	Address        string  `bun:"address"`
	Manifest       string  `bun:"manifest"`
	ManifestSHA256 string  `bun:"manifest_sha256"`
	ProgramSHA256  string  `bun:"program_sha256"`
	Command        string  `bun:"command"`
	Granted        string  `bun:"granted"`
	Scope          string  `bun:"scope"`
	Enabled        bool    `bun:"enabled"`
	Cap            float64 `bun:"cap"`
	CallKey        string  `bun:"call_key"`
	Signer         string  `bun:"signer"`
	AddedAt        int64   `bun:"added_at"`
	SeenAt         int64   `bun:"seen_at"`
}

// extensionRowOf is an extension as its row.
func extensionRowOf(e c.Extension) extensionRow {
	e = e.Stored()
	return extensionRow{
		ID: e.ID, Name: e.Name, Version: e.Version, Form: string(e.Form), Path: e.Path, Address: e.Address,
		Manifest: string(e.Manifest), ManifestSHA256: e.ManifestSHA256, ProgramSHA256: e.ProgramSHA256,
		Command: e.Command, Granted: string(e.Granted), Scope: string(e.Scope), Enabled: e.On, Cap: e.Cap,
		CallKey: e.CallKey, Signer: e.Signer, AddedAt: nanos(e.Added), SeenAt: nanos(e.Seen),
	}
}

// extension is the row as the store's callers see it.
func (r extensionRow) extension() c.Extension {
	return c.Extension{
		ID: r.ID, Name: r.Name, Version: r.Version, Form: c.ExtensionForm(r.Form), Path: r.Path, Address: r.Address,
		Manifest: json.RawMessage(r.Manifest), ManifestSHA256: r.ManifestSHA256, ProgramSHA256: r.ProgramSHA256,
		Command: r.Command, Granted: json.RawMessage(r.Granted), Scope: json.RawMessage(r.Scope), On: r.Enabled, Cap: r.Cap,
		CallKey: r.CallKey, Signer: r.Signer, Added: fromNanos(r.AddedAt), Seen: fromNanos(r.SeenAt),
	}
}

// PutExtension adds or replaces an extension; one replaced keeps its
// added_at.
func (l *Library) PutExtension(ctx context.Context, e c.Extension) error {
	if !e.Valid() {
		return c.ErrBadExtension
	}
	row := extensionRowOf(e)
	_, err := l.db.NewInsert().Model(&row).
		On("CONFLICT (id) DO UPDATE").
		Set("name = EXCLUDED.name, version = EXCLUDED.version, form = EXCLUDED.form, path = EXCLUDED.path").
		Set("address = EXCLUDED.address, manifest = EXCLUDED.manifest, manifest_sha256 = EXCLUDED.manifest_sha256").
		Set("program_sha256 = EXCLUDED.program_sha256, command = EXCLUDED.command, granted = EXCLUDED.granted").
		Set("scope = EXCLUDED.scope, enabled = EXCLUDED.enabled, cap = EXCLUDED.cap, call_key = EXCLUDED.call_key").
		Set("signer = EXCLUDED.signer, seen_at = EXCLUDED.seen_at").
		Exec(ctx)
	return err
}

// InsertExtension adds an extension; ErrExists when its ID has a row.
func (l *Library) InsertExtension(ctx context.Context, e c.Extension) error {
	if !e.Valid() {
		return c.ErrBadExtension
	}
	row := extensionRowOf(e)
	res, err := l.db.NewInsert().Model(&row).On("CONFLICT (id) DO NOTHING").Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return cmp.Or(err, c.ErrExists)
	}
	return nil
}

// SetExtensionAgreed writes the manifest read, the grant and the command.
func (l *Library) SetExtensionAgreed(ctx context.Context, id string, a c.ExtensionAgreed) error {
	if !a.Valid(a.Granted) {
		return c.ErrBadExtension
	}
	q := setRead(l.db.NewUpdate().Model((*extensionRow)(nil)), a.ExtensionRead).
		Set("granted = ?", string(orEmptyList(a.Granted))).Set("command = ?", a.Command).Where("id = ?", id)
	return rowChanged(q.Exec(ctx))
}

// SetExtensionVersion writes the manifest read and its folder, and the
// grant and the signer when given.
func (l *Library) SetExtensionVersion(ctx context.Context, id string, v c.ExtensionVersion) error {
	if !v.Valid(v.Granted) {
		return c.ErrBadExtension
	}
	q := setRead(l.db.NewUpdate().Model((*extensionRow)(nil)), v.ExtensionRead).Set("path = ?", v.Path)
	if v.Granted != nil {
		q = q.Set("granted = ?", string(orEmptyList(v.Granted)))
	}
	if v.Signer != "" {
		q = q.Set("signer = ?", v.Signer)
	}
	return rowChanged(q.Where("id = ?", id).Exec(ctx))
}

// setRead sets the columns a manifest read writes.
func setRead(q *bun.UpdateQuery, r c.ExtensionRead) *bun.UpdateQuery {
	return q.Set("name = ?", r.Name).Set("version = ?", r.Version).Set("address = ?", r.Address).
		Set("manifest = ?", string(r.Manifest)).Set("manifest_sha256 = ?", r.ManifestSHA256).
		Set("program_sha256 = ?", r.ProgramSHA256)
}

// orEmptyList is a grant as the row keeps it: [] for none.
func orEmptyList(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage("[]")
	}
	return raw
}

func (l *Library) Extension(ctx context.Context, id string) (c.Extension, error) {
	var row extensionRow
	err := l.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Extension{}, c.ErrNoRow
	}
	return row.extension(), err
}

func (l *Library) Extensions(ctx context.Context) ([]c.Extension, error) {
	var rows []extensionRow
	if err := l.db.NewSelect().Model(&rows).Order("id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, extensionRow.extension), nil
}

func (l *Library) SetExtensionOn(ctx context.Context, id string, on bool) error {
	return l.setExtension(ctx, id, "enabled = ?", on)
}

func (l *Library) SetExtensionGrant(ctx context.Context, id string, granted json.RawMessage) error {
	if !json.Valid(granted) {
		return c.ErrBadExtension
	}
	return l.setExtension(ctx, id, "granted = ?", string(granted))
}

func (l *Library) SetExtensionScope(ctx context.Context, id string, scope json.RawMessage) error {
	if !json.Valid(scope) {
		return c.ErrBadExtension
	}
	return l.setExtension(ctx, id, "scope = ?", string(scope))
}

func (l *Library) SetExtensionSeen(ctx context.Context, id string, at time.Time) error {
	return l.setExtension(ctx, id, "seen_at = ?", nanos(at))
}

func (l *Library) SetExtensionServed(ctx context.Context, id, version string, manifest json.RawMessage, name string) error {
	if manifest == nil {
		return l.setExtension(ctx, id, "version = ?", version)
	}
	if !json.Valid(manifest) {
		return c.ErrBadExtension
	}
	q := l.db.NewUpdate().Model((*extensionRow)(nil)).
		Set("version = ?", version).Set("manifest = ?", string(manifest)).Set("name = ?", name).
		Where("id = ?", id)
	return rowChanged(q.Exec(ctx))
}

// setExtension writes one column of an extension's row; ErrNoRow when
// there is none.
func (l *Library) setExtension(ctx context.Context, id, set string, value any) error {
	return rowChanged(l.db.NewUpdate().Model((*extensionRow)(nil)).Set(set, value).Where("id = ?", id).Exec(ctx))
}

// rowChanged is an update's error, ErrNoRow when it changed no row.
func rowChanged(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return c.ErrNoRow
	}
	return err
}

// RemoveExtension deletes the row, and with dropResults its results, in
// one transaction.
func (l *Library) RemoveExtension(ctx context.Context, id string, dropResults bool) ([]c.FileID, error) {
	var files []c.FileID
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*extensionRow)(nil)).Where("id = ?", id).Exec(ctx); err != nil {
			return err
		}
		if !dropResults {
			return nil
		}
		var err error
		files, err = dropResultsOf(ctx, tx, id)
		return err
	})
	return files, err
}

// extensionResultRow is one row of the table extension_results.
type extensionResultRow struct {
	bun.BaseModel `bun:"table:extension_results,alias:er"`

	FileID      int64  `bun:"file_id,pk"`
	ExtensionID string `bun:"extension_id,pk"`
	Hook        string `bun:"hook,pk"`
	Version     string `bun:"version"`
	Payload     string `bun:"payload"`
	At          int64  `bun:"at"`
}

// result is the row as the store's callers see it.
func (r extensionResultRow) result() c.ExtensionResult {
	return c.ExtensionResult{
		File: c.FileID(r.FileID), Extension: r.ExtensionID, Hook: r.Hook, Version: r.Version,
		Payload: json.RawMessage(r.Payload), At: fromNanos(r.At),
	}
}

func (l *Library) PutExtensionResult(ctx context.Context, r c.ExtensionResult) error {
	if !r.Valid() {
		return c.ErrBadExtension
	}
	row := extensionResultRow{
		FileID: int64(r.File), ExtensionID: r.Extension, Hook: r.Hook, Version: r.Version,
		Payload: string(r.Payload), At: nanos(r.At),
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", row.FileID); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&row).
			On("CONFLICT (file_id, extension_id, hook) DO UPDATE").
			Set("version = EXCLUDED.version, payload = EXCLUDED.payload, at = EXCLUDED.at").
			Exec(ctx)
		return err
	})
}

func (l *Library) ExtensionResultsFor(ctx context.Context, files []c.FileID) (map[c.FileID][]c.ExtensionResult, error) {
	out := map[c.FileID][]c.ExtensionResult{}
	err := eachChunk(files, func(part []int64) error {
		var rows []extensionResultRow
		if err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			out[c.FileID(r.FileID)] = append(out[c.FileID(r.FileID)], r.result())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for file := range out {
		slices.SortFunc(out[file], c.CompareExtensionResults)
	}
	return out, nil
}

func (l *Library) ExtensionResults(ctx context.Context, extension string) ([]c.ExtensionResult, error) {
	var rows []extensionResultRow
	err := l.db.NewSelect().Model(&rows).Where("extension_id = ?", extension).
		Order("file_id", "hook").Scan(ctx)
	if err != nil {
		return nil, err
	}
	return conv.Map(rows, extensionResultRow.result), nil
}

func (l *Library) DropExtensionResults(ctx context.Context, extension string) ([]c.FileID, error) {
	var files []c.FileID
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var err error
		files, err = dropResultsOf(ctx, tx, extension)
		return err
	})
	return files, err
}

// dropResultsOf deletes every result of an extension and returns the
// files that had one, in order.
func dropResultsOf(ctx context.Context, tx bun.Tx, extension string) ([]c.FileID, error) {
	var ids []int64
	err := tx.NewSelect().Model((*extensionResultRow)(nil)).ColumnExpr("DISTINCT file_id").
		Where("extension_id = ?", extension).Order("file_id").Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	_, err = tx.NewDelete().Model((*extensionResultRow)(nil)).Where("extension_id = ?", extension).Exec(ctx)
	return conv.Typed[c.FileID](ids), err
}

func (l *Library) DropExtensionResultsOf(ctx context.Context, extension string, files []c.FileID) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return eachChunk(files, func(part []int64) error {
			_, err := tx.NewDelete().Model((*extensionResultRow)(nil)).
				Where("extension_id = ?", extension).Where("file_id IN (?)", bun.List(part)).Exec(ctx)
			return err
		})
	})
}

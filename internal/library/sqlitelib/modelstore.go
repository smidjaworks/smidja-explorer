package sqlitelib

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The installed models and their roles (ADR 0047 §10), and the backlog's
// reads (§17).

type modelRow struct {
	bun.BaseModel `bun:"table:models,alias:m"`

	ID              string `bun:"id,pk"`
	Role            string `bun:"role"`
	Manifest        string `bun:"manifest"`
	InstalledAt     int64  `bun:"installed_at"`
	State           string `bun:"state"`
	StateDetail     string `bun:"state_detail"`
	LicenceSHA256   string `bun:"licence_sha256"`
	LicenceAccepted int64  `bun:"licence_accepted"`
	BytesDone       int64  `bun:"bytes_done"`
	BytesTotal      int64  `bun:"bytes_total"`
	Crashes         int    `bun:"crashes"`
	Labels          string `bun:"labels"`
	QueuedAt        int64  `bun:"queued_at"`
}

// storedLabel is a label as the labels column holds it: [name, ns, [series...]].
type storedLabel []any

func labelsJSON(labels []c.Label) string {
	out := make([]storedLabel, len(labels))
	for i, lb := range labels {
		series := lb.Series
		if series == nil {
			series = []string{}
		}
		out[i] = storedLabel{lb.Name, lb.NS, series}
	}
	return toJSON(out)
}

// labelsOf reads the labels column; a damaged one gives none.
func labelsOf(text string) []c.Label {
	var rows [][]json.RawMessage
	if json.Unmarshal([]byte(text), &rows) != nil {
		return []c.Label{}
	}
	out := make([]c.Label, 0, len(rows))
	for _, r := range rows {
		var lb c.Label
		if len(r) > 0 {
			_ = json.Unmarshal(r[0], &lb.Name)
		}
		if len(r) > 1 {
			_ = json.Unmarshal(r[1], &lb.NS)
		}
		if len(r) > 2 {
			_ = json.Unmarshal(r[2], &lb.Series)
		}
		out = append(out, lb)
	}
	return out
}

func (r modelRow) model() c.InstalledModel {
	return c.InstalledModel{
		ID: r.ID, Role: c.ModelRole(r.Role), Manifest: json.RawMessage(r.Manifest), Labels: labelsOf(r.Labels),
		InstalledAt: fromNanos(r.InstalledAt), State: c.ModelState(r.State), StateDetail: r.StateDetail,
		LicenceSHA256: r.LicenceSHA256, LicenceAccepted: fromNanos(r.LicenceAccepted),
		BytesDone: r.BytesDone, BytesTotal: r.BytesTotal, Crashes: r.Crashes, QueuedAt: r.QueuedAt,
	}
}

func newModelRow(m c.InstalledModel) modelRow {
	manifest := string(m.Manifest)
	if manifest == "" {
		manifest = "{}"
	}
	return modelRow{
		ID: m.ID, Role: string(m.Role), Manifest: manifest, InstalledAt: nanos(m.InstalledAt),
		State: string(m.State), StateDetail: m.StateDetail, LicenceSHA256: m.LicenceSHA256,
		LicenceAccepted: nanos(m.LicenceAccepted), BytesDone: m.BytesDone, BytesTotal: m.BytesTotal,
		Crashes: m.Crashes, Labels: labelsJSON(m.Labels), QueuedAt: m.QueuedAt,
	}
}

type modelRoleRow struct {
	bun.BaseModel `bun:"table:model_roles,alias:mr"`

	Role      string `bun:"role,pk"`
	ActiveID  string `bun:"active_id,nullzero"`
	PendingID string `bun:"pending_id,nullzero"`
}

func (l *Library) PutModel(ctx context.Context, m c.InstalledModel) error {
	if m.InstalledAt.IsZero() {
		m.InstalledAt = l.clock()
	}
	if m.State == "" {
		m.State = c.ModelDownloading
	}
	row := newModelRow(m)
	q := l.db.NewInsert().Model(&row).On("CONFLICT (id) DO UPDATE")
	for _, col := range []string{
		"role", "manifest", "installed_at", "state", "state_detail", "licence_sha256",
		"licence_accepted", "bytes_done", "bytes_total", "crashes", "labels",
	} {
		q = q.Set("? = EXCLUDED.?", bun.Ident(col), bun.Ident(col))
	}
	_, err := q.Exec(ctx)
	return err
}

func (l *Library) Models(ctx context.Context) ([]c.InstalledModel, error) {
	var rows []modelRow
	if err := l.db.NewSelect().Model(&rows).Order("m.id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, modelRow.model), nil
}

func (l *Library) Model(ctx context.Context, id string) (c.InstalledModel, error) {
	var row modelRow
	if err := l.db.NewSelect().Model(&row).Where("m.id = ?", id).Scan(ctx); err != nil {
		return c.InstalledModel{}, found(err)
	}
	return row.model(), nil
}

// setModel runs one update of a model's row; ErrNoRow when there is none.
func (l *Library) setModel(ctx context.Context, id string, set func(q *bun.UpdateQuery) *bun.UpdateQuery) error {
	return changed(set(l.db.NewUpdate().Model((*modelRow)(nil))).Where("id = ?", id).Exec(ctx))
}

func (l *Library) SetModelState(ctx context.Context, id string, state c.ModelState, detail string) error {
	return l.setModel(ctx, id, func(q *bun.UpdateQuery) *bun.UpdateQuery {
		return q.Set("crashes = CASE WHEN state = ?0 AND ?1 <> ?0 THEN 0 ELSE crashes END", string(c.ModelDisabled), string(state)).
			Set("state = ?", string(state)).Set("state_detail = ?", detail)
	})
}

func (l *Library) QueueModel(ctx context.Context, id string, at int64) error {
	return l.setModel(ctx, id, func(q *bun.UpdateQuery) *bun.UpdateQuery {
		return q.Set("crashes = CASE WHEN state = ? THEN 0 ELSE crashes END", string(c.ModelDisabled)).
			Set("state = ?", string(c.ModelQueued)).Set("state_detail = ''").Set("queued_at = ?", at)
	})
}

func (l *Library) SetDownload(ctx context.Context, id string, done, total int64) error {
	return l.setModel(ctx, id, func(q *bun.UpdateQuery) *bun.UpdateQuery {
		return q.Set("bytes_done = ?", done).Set("bytes_total = ?", total)
	})
}

func (l *Library) AcceptLicence(ctx context.Context, id, sha256 string, at time.Time) error {
	return l.setModel(ctx, id, func(q *bun.UpdateQuery) *bun.UpdateQuery {
		return q.Set("licence_sha256 = ?", sha256).Set("licence_accepted = ?", nanos(at))
	})
}

func (l *Library) CountCrash(ctx context.Context, id string) (int, error) {
	var n int
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := changed(tx.NewUpdate().Model((*modelRow)(nil)).Set("crashes = crashes + 1").
			Where("id = ?", id).Exec(ctx)); err != nil {
			return err
		}
		return tx.NewSelect().Model((*modelRow)(nil)).Column("crashes").Where("id = ?", id).Scan(ctx, &n)
	})
	return n, err
}

func (l *Library) DeleteModel(ctx context.Context, id string) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var files []int64
		if err := tx.NewSelect().Model((*evidenceRow)(nil)).Distinct().Column("file_id").
			Where("model = ?", id).Scan(ctx, &files); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*evidenceRow)(nil)).Where("model = ?", id).Exec(ctx); err != nil {
			return err
		}
		if err := markDue(ctx, tx, files, false); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*jobRow)(nil)).Where("model = ?", id).Exec(ctx); err != nil {
			return err
		}
		return changed(tx.NewDelete().Model((*modelRow)(nil)).Where("id = ?", id).Exec(ctx))
	})
}

func (l *Library) Roles(ctx context.Context) ([]c.RoleSlot, error) {
	var rows []modelRoleRow
	if err := l.db.NewSelect().Model(&rows).Order("mr.role").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r modelRoleRow) c.RoleSlot {
		return c.RoleSlot{Role: c.ModelRole(r.Role), Active: r.ActiveID, Pending: r.PendingID}
	}), nil
}

func (l *Library) SetActive(ctx context.Context, role c.ModelRole, id string) error {
	return l.changeRole(ctx, role, func(r *modelRoleRow) error {
		r.ActiveID = id
		return nil
	}, id)
}

func (l *Library) SetPending(ctx context.Context, role c.ModelRole, id string) error {
	return l.changeRole(ctx, role, func(r *modelRoleRow) error {
		r.PendingID = id
		return nil
	}, id)
}

func (l *Library) PromotePending(ctx context.Context, role c.ModelRole) error {
	return l.changeRole(ctx, role, func(r *modelRoleRow) error {
		if r.PendingID == "" {
			return c.ErrNoRow
		}
		r.ActiveID, r.PendingID = r.PendingID, ""
		return nil
	}, "")
}

// changeRole reads a role's row (empty when it has none), changes it, and
// writes it back; the jobs of a model that left every role go.
func (l *Library) changeRole(ctx context.Context, role c.ModelRole, change func(r *modelRoleRow) error, id string) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if id != "" {
			if ok, err := tx.NewSelect().Model((*modelRow)(nil)).Where("id = ?", id).Exists(ctx); err != nil || !ok {
				return orNoRow(err)
			}
		}
		row := modelRoleRow{Role: string(role)}
		if err := tx.NewSelect().Model(&row).WherePK().Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		before := []string{row.ActiveID, row.PendingID}
		if err := change(&row); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&row).On("CONFLICT (role) DO UPDATE").
			Set("active_id = EXCLUDED.active_id").Set("pending_id = EXCLUDED.pending_id").Exec(ctx); err != nil {
			return err
		}
		return dropLeftJobs(ctx, tx, before)
	})
}

// orNoRow is ErrNoRow when a check found nothing and had no error.
func orNoRow(err error) error {
	if err != nil {
		return err
	}
	return c.ErrNoRow
}

// dropLeftJobs deletes the pending describe jobs of the models that no
// longer hold a role, active or pending (ADR 0047 §17).
func dropLeftJobs(ctx context.Context, tx bun.Tx, models []string) error {
	for _, id := range models {
		if id == "" {
			continue
		}
		held, err := tx.NewSelect().Model((*modelRoleRow)(nil)).
			Where("mr.active_id = ? OR mr.pending_id = ?", id, id).Exists(ctx)
		if err != nil {
			return err
		}
		if held {
			continue
		}
		if _, err := tx.NewDelete().Model((*jobRow)(nil)).Where("kind = ?", c.JobDescribe).
			Where("model = ?", id).Where("state = ?", c.JobPending).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// claimSettled is the condition on a file f that its new-file claim has
// settled (ADR 0043): no longer new, with no identity choice open.
const claimSettled = `(NOT f.fresh AND NOT EXISTS (SELECT 1 FROM identity_choices AS ic WHERE ic.file_id = f.id))`

func (l *Library) DescribeDue(ctx context.Context, s c.DescribeScan) ([]c.FileID, error) {
	ids := []int64{}
	if s.Limit <= 0 || len(s.Kinds) == 0 || len(s.Exts) == 0 {
		return []c.FileID{}, nil
	}
	err := l.db.NewSelect().Model((*fileRow)(nil)).Column("f.id").
		Where("f.id > ?", int64(s.After)).Where("NOT f.missing").Where("f.deleted_at = 0").
		Where("f.kind IN (?)", bun.List(s.Kinds)).Where("f.ext IN (?)", bun.List(s.Exts)).Where(claimSettled).
		Where("f.dir_id IN "+inLibraries).
		Where("NOT EXISTS (SELECT 1 FROM evidence AS e WHERE e.file_id = f.id AND e.model = ? AND e.producer = ?)", s.Model, s.Producer).
		Where("? = '' OR EXISTS (SELECT 1 FROM evidence AS n WHERE n.file_id = f.id AND n.producer = ?)", s.Needs, s.Needs).
		Where("NOT ? OR EXISTS (SELECT 1 FROM review_items AS r WHERE r.file_id = f.id AND r.kind = ?)", s.NewNames, c.ReviewUnresolved).
		Order("f.id").Limit(int64(s.Limit)).Scan(ctx, &ids)
	return conv.Map(ids, func(id int64) c.FileID { return c.FileID(id) }), err
}

func (l *Library) CountModelJobs(ctx context.Context, producer, model string) (c.JobCounts, error) {
	var rows []struct {
		State string `bun:"state"`
		N     int    `bun:"n"`
	}
	err := l.db.NewSelect().Model((*jobRow)(nil)).Column("state").ColumnExpr("COUNT(*) AS n").
		Where("kind = ?", c.JobDescribe).Where("producer = ?", producer).Where("model = ?", model).
		Group("state").Scan(ctx, &rows)
	var out c.JobCounts
	for _, r := range rows {
		addCount(&out, c.JobState(r.State), r.N)
	}
	return out, err
}

// addCount adds n jobs of a state to the counts.
func addCount(out *c.JobCounts, state c.JobState, n int) {
	switch state {
	case c.JobPending:
		out.Pending += n
	case c.JobRunning:
		out.Running += n
	case c.JobFailed:
		out.Failed += n
	}
}

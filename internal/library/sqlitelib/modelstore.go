package sqlitelib

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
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
		"licence_accepted", "bytes_done", "bytes_total", "crashes", "labels", "queued_at",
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

// ownCaptionSQL is the condition on a file f that the owner wrote its
// description.
const ownCaptionSQL = `EXISTS (SELECT 1 FROM evidence AS o WHERE o.file_id = f.id AND o.producer = ? AND o.kind = ?)`

func (l *Library) Unsettled(ctx context.Context, files []c.FileID) ([]c.FileID, error) {
	return unsettled(ctx, l.db, files)
}

// unsettled are those of the files whose claim has not settled, by ID,
// each once.
func unsettled(ctx context.Context, db bun.IDB, files []c.FileID) ([]c.FileID, error) {
	var out []int64
	err := eachChunk(files, func(part []int64) error {
		var ids []int64
		err := db.NewSelect().Model((*fileRow)(nil)).Column("f.id").Where("f.id IN (?)", bun.List(part)).
			Where("NOT "+claimSettled).Scan(ctx, &ids)
		out = append(out, ids...)
		return err
	})
	slices.Sort(out)
	return conv.Typed[c.FileID](slices.Compact(out)), err
}

func (l *Library) DescribeDue(ctx context.Context, s c.DescribeScan) ([]c.FileID, error) {
	ids := []int64{}
	if s.Limit <= 0 || len(s.Kinds) == 0 || len(s.Exts) == 0 {
		return []c.FileID{}, nil
	}
	err := l.describeDue(s).Scan(ctx, &ids)
	return conv.Typed[c.FileID](ids), err
}

// describeDue is a page of DescribeDue: the IDs after the cursor, in order.
func (l *Library) describeDue(s c.DescribeScan) *bun.SelectQuery {
	return l.describeScan(s, pagedFile).Column("f.id").Where("f.id > ?", int64(s.After)).
		Order("f.id").Limit(int64(s.Limit))
}

// describeScan are the files a describe scan reads, whatever its cursor:
// in a library folder, on disk, of its kinds and extensions, their claim
// settled, with what it needs and without the model's evidence. A file's
// review items are read through review_items_file: the unary + keeps
// SQLite from reading every unresolved item, through review_items_keyed,
// for each file. base is countedFile, or pagedFile for a page.
func (l *Library) describeScan(s c.DescribeScan, base string) *bun.SelectQuery {
	q := l.db.NewSelect().Model((*fileRow)(nil)).Where(base).
		Where("f.kind IN (?)", bun.List(s.Kinds)).Where("f.ext IN (?)", bun.List(s.Exts)).Where(claimSettled).
		Where("? = '' OR EXISTS (SELECT 1 FROM evidence AS n WHERE n.file_id = f.id AND n.producer = ?) OR (? AND "+ownCaptionSQL+")",
			s.Needs, s.Needs, s.Needs == c.ProducerCaptioner, c.ProducerManual, c.EvidenceOwnCaption).
		Where("NOT ? OR EXISTS (SELECT 1 FROM review_items AS r WHERE r.file_id = f.id AND +r.kind = ?)", s.NewNames, c.ReviewUnresolved)
	if s.Producer != "" {
		q = q.Where("NOT EXISTS (SELECT 1 FROM evidence AS e WHERE e.file_id = f.id AND e.model = ? AND e.producer = ?)", s.Model, s.Producer)
	}
	return q
}

// The parts of CountDescribeLeft's condition. ruledDirsSQL walks down
// from each folder with a rule of the role, so a folder's nearest rule is
// the one met at the least depth; with no rule it reads nothing.
const (
	ruledDirsSQL = `SELECT rr.dir_id AS dir_id, rr.mode AS mode, 0 AS depth FROM role_rules AS rr WHERE rr.role = ?
	UNION ALL
	SELECT d.id, up.mode, up.depth + 1 FROM ruled AS up JOIN dirs AS d ON d.parent_id = up.dir_id`
	nearestRuleSQL = `LEFT JOIN (SELECT dir_id, mode, MIN(depth) AS depth FROM ruled GROUP BY dir_id) AS nr ON nr.dir_id = f.dir_id`
	// conditionYesSQL is FilesMatching's answer yes, in its order.
	conditionYesSQL = `CASE
		WHEN EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id = ? AND a.state = 'confirmed') THEN 1
		WHEN EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id = ? AND a.state = 'rejected') THEN 0
		WHEN nr.mode = 'always' THEN 1
		WHEN nr.mode = 'never' THEN 0
		ELSE COALESCE((SELECT cs.score >= ? FROM condition_scores AS cs
			WHERE cs.file_id = f.id AND cs.tag_id = ? AND cs.model_id = ?), 0)
	END = 1`
	exampleSQL   = `EXISTS (SELECT 1 FROM file_tags AS x WHERE x.file_id = f.id AND x.tag_id IN (?) AND x.state = 'confirmed')`
	notFailedSQL = `f.id NOT IN (SELECT j.file_id FROM jobs AS j WHERE j.state = ? AND j.kind = ? AND j.producer = ? AND j.model = ?)`
)

func (l *Library) CountDescribeLeft(ctx context.Context, q c.DescribeLeft) (int, error) {
	s := q.Scan
	if len(s.Kinds) == 0 || len(s.Exts) == 0 {
		return 0, nil
	}
	sel := l.describeScan(s, countedFile).Where(notFailedSQL, c.JobFailed, c.JobDescribe, s.Producer, s.Model)
	if s.Needs != "" && q.NeedsModel != "" {
		sel = sel.Where("EXISTS (SELECT 1 FROM evidence AS n WHERE n.file_id = f.id AND n.model = ? AND n.producer = ?)", q.NeedsModel, s.Needs)
	}
	if q.Cond != nil {
		tag, err := l.conditionTag(ctx, *q.Cond)
		if err != nil {
			return 0, err
		}
		sel = sel.WithRecursive("ruled", l.db.NewRaw(ruledDirsSQL, string(q.Role))).Join(nearestRuleSQL).
			WhereGroup(" AND ", func(w *bun.SelectQuery) *bun.SelectQuery {
				w = w.Where(conditionYesSQL, tag, tag, q.Cond.Min, tag, q.Cond.Model)
				if len(q.Examples) > 0 {
					w = w.WhereOr(exampleSQL, bun.List(conv.Plain(q.Examples)))
				}
				return w
			})
	}
	n, err := sel.Count(ctx)
	return int(n), err
}

func (l *Library) CountModelJobs(ctx context.Context, producer, model string) (c.JobCounts, error) {
	var rows []struct {
		State string `bun:"state"`
		N     int    `bun:"n"`
	}
	err := l.db.NewSelect().Model((*jobRow)(nil)).Column("state").ColumnExpr("COUNT(*) AS n").
		Where("state IN (?)", bun.List(jobStates)).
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

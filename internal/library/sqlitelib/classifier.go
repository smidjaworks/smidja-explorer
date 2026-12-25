package sqlitelib

import (
	"cmp"
	"context"
	"encoding/binary"
	"math"
	"slices"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The classifier's rules and the tags due for a fit (ADR 0047 §8), the
// census of the taggers' names (§3), and the owner's look-alike answers
// (§7).

type classifierRuleRow struct {
	bun.BaseModel `bun:"table:classifier_rules,alias:cr"`

	TagID     int64   `bun:"tag_id,pk"`
	ModelID   string  `bun:"model_id,pk"`
	Kind      string  `bun:"kind"`
	Weights   []byte  `bun:"weights"`
	Bias      float64 `bun:"bias"`
	CalibA    float64 `bun:"calib_a"`
	CalibB    float64 `bun:"calib_b"`
	Positives int     `bun:"positives"`
	Negatives int     `bun:"negatives"`
	Version   int     `bun:"version"`
	FittedAt  int64   `bun:"fitted_at"`
}

// float32s stores a vector as float32, little endian.
func float32s(v []float32) []byte {
	out := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(f))
	}
	return out
}

// fromFloat32s reads what float32s stored.
func fromFloat32s(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

func (r classifierRuleRow) rule() c.ClassifierRule {
	return c.ClassifierRule{
		Tag: c.TagID(r.TagID), Model: r.ModelID, Kind: c.RuleKind(r.Kind), Weights: fromFloat32s(r.Weights),
		Bias: r.Bias, CalibA: r.CalibA, CalibB: r.CalibB, Positives: r.Positives, Negatives: r.Negatives,
		Version: r.Version, FittedAt: fromNanos(r.FittedAt),
	}
}

type classifierDueRow struct {
	bun.BaseModel `bun:"table:classifier_due,alias:cd"`

	TagID int64 `bun:"tag_id,pk"`
	Seq   int64 `bun:"seq"`
}

// markClassifierSQL marks tags due with a seq above every other.
const markClassifierSQL = `INSERT INTO classifier_due (tag_id, seq)
	SELECT t.id, (SELECT COALESCE(MAX(seq), 0) FROM classifier_due) + ROW_NUMBER() OVER (ORDER BY t.id)
	FROM tags AS t WHERE t.id IN (?)
	ON CONFLICT (tag_id) DO UPDATE SET seq = EXCLUDED.seq`

func (l *Library) MarkClassifierDue(ctx context.Context, tags []c.TagID) error {
	if len(tags) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return eachChunk(tags, func(part []int64) error {
			_, err := tx.NewRaw(markClassifierSQL, bun.List(part)).Exec(ctx)
			return err
		})
	})
}

func (l *Library) ClassifierDue(ctx context.Context, limit int) ([]c.ClassifierTicket, error) {
	out := []c.ClassifierTicket{}
	var rows []classifierDueRow
	if err := l.db.NewSelect().Model(&rows).Order("cd.seq").Apply(sqlitedb.Limit(limit)).Scan(ctx); err != nil {
		return nil, err
	}
	for _, r := range rows {
		out = append(out, c.ClassifierTicket{Tag: c.TagID(r.TagID), Mark: r.Seq})
	}
	return out, nil
}

func (l *Library) ClearClassifierDue(ctx context.Context, t c.ClassifierTicket) error {
	_, err := l.db.NewDelete().Model((*classifierDueRow)(nil)).
		Where("tag_id = ?", int64(t.Tag)).Where("seq = ?", t.Mark).Exec(ctx)
	return err
}

func (l *Library) PutClassifierRule(ctx context.Context, r c.ClassifierRule) (err error) {
	defer l.changes.Told(c.AreaRules, &err)
	row := classifierRuleRow{
		TagID: int64(r.Tag), ModelID: r.Model, Kind: string(r.Kind), Weights: float32s(r.Weights),
		Bias: r.Bias, CalibA: r.CalibA, CalibB: r.CalibB, Positives: r.Positives, Negatives: r.Negatives,
		Version: r.Version, FittedAt: nanos(r.FittedAt),
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(r.Tag)); err != nil {
			return err
		}
		q := tx.NewInsert().Model(&row).On("CONFLICT (tag_id, model_id) DO UPDATE")
		for _, col := range []string{"kind", "weights", "bias", "calib_a", "calib_b", "positives", "negatives", "version", "fitted_at"} {
			q = q.Set("? = EXCLUDED.?", bun.Ident(col), bun.Ident(col))
		}
		_, err := q.Exec(ctx)
		return err
	})
}

func (l *Library) DeleteClassifierRule(ctx context.Context, tag c.TagID, model string) (err error) {
	defer l.changes.Told(c.AreaRules, &err)
	_, err = l.db.NewDelete().Model((*classifierRuleRow)(nil)).
		Where("tag_id = ?", int64(tag)).Where("model_id = ?", model).Exec(ctx)
	return err
}

func (l *Library) ClassifierRules(ctx context.Context, model string) ([]c.ClassifierRule, error) {
	var rows []classifierRuleRow
	if err := l.db.NewSelect().Model(&rows).Where("cr.model_id = ?", model).Order("cr.tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, classifierRuleRow.rule), nil
}

// ---- the census ----

type censusRow struct {
	bun.BaseModel `bun:"table:name_census,alias:nc"`

	Key       string `bun:"key,pk"`
	Files     int    `bun:"files"`
	CountedAt int64  `bun:"counted_at"`
}

// censusChunk is how many keys one statement writes.
const censusChunk = 500

func (l *Library) ReplaceCensus(ctx context.Context, files map[string]int, due []c.FileID) error {
	at := nanos(l.clock())
	rows := make([]censusRow, 0, len(files))
	for key, n := range files {
		rows = append(rows, censusRow{Key: key, Files: n, CountedAt: at})
	}
	slices.SortFunc(rows, func(a, b censusRow) int { return cmp.Compare(a.Key, b.Key) })
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := replaceAll(ctx, tx, rows); err != nil {
			return err
		}
		return markDue(ctx, tx, due, false)
	})
}

// replaceAll writes rows in place of every row of their table, in parts of
// censusChunk, in the caller's transaction: the census and the kinds of the
// names.
func replaceAll[T any](ctx context.Context, tx bun.Tx, rows []T) error {
	if _, err := tx.NewDelete().Model((*T)(nil)).Where("1 = 1").Exec(ctx); err != nil {
		return err
	}
	for start := 0; start < len(rows); start += censusChunk {
		part := rows[start:min(start+censusChunk, len(rows))]
		if _, err := tx.NewInsert().Model(&part).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) CensusCounts(ctx context.Context, keys []string) (map[string]int, error) {
	return censusCounts(ctx, l.db, keys)
}

// censusCounts reads the counts of the keys in db.
func censusCounts(ctx context.Context, db bun.IDB, keys []string) (map[string]int, error) {
	out := map[string]int{}
	for start := 0; start < len(keys); start += censusChunk {
		var rows []censusRow
		if err := db.NewSelect().Model(&rows).
			Where("nc.key IN (?)", bun.List(keys[start:min(start+censusChunk, len(keys))])).Scan(ctx); err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.Key] = r.Files
		}
	}
	return out, nil
}

// gated leaves out of a merge's review items those waiting for the census
// (contracts.CensusGated) whose key is on fewer than CensusMin files.
func gated(ctx context.Context, db bun.IDB, items []c.ReviewItem) ([]c.ReviewItem, error) {
	var keys []string
	for _, item := range items {
		if c.CensusGated(item) {
			keys = append(keys, item.Key)
		}
	}
	if len(keys) == 0 {
		return items, nil
	}
	counts, err := censusCounts(ctx, db, keys)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(items), func(item c.ReviewItem) bool {
		return c.CensusGated(item) && counts[item.Key] < c.CensusMin
	}), nil
}

func (l *Library) EvidenceAfter(ctx context.Context, producer string, after c.FileID, limit int) ([]c.Evidence, error) {
	var files []int64
	if err := l.db.NewSelect().Model((*evidenceRow)(nil)).Distinct().Column("file_id").
		Where("producer = ?", producer).Where("file_id > ?", int64(after)).
		Order("file_id").Apply(sqlitedb.Limit(limit)).Scan(ctx, &files); err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return []c.Evidence{}, nil
	}
	var rows []evidenceRow
	if err := l.db.NewSelect().Model(&rows).Where("producer = ?", producer).
		Where("file_id IN (?)", bun.List(files)).Order("file_id", "id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, evidenceRow.evidence), nil
}

// ---- look-alike answers ----

type lookalikeRow struct {
	bun.BaseModel `bun:"table:lookalike_dismissed,alias:ld"`

	FileID   int64 `bun:"file_id,pk"`
	AnchorID int64 `bun:"anchor_id,pk"`
}

func (l *Library) DismissLookalikes(ctx context.Context, step c.StepID, anchor c.FileID, files []c.FileID) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := allExist(ctx, tx, append([]c.FileID{anchor}, files...)); err != nil {
			return err
		}
		return insertLookalikes(ctx, tx, anchor, files)
	})
}

// insertLookalikes writes the pairs of the files with the anchor, the
// anchor itself passed over and a pair kept already left as it is.
func insertLookalikes(ctx context.Context, tx bun.Tx, anchor c.FileID, files []c.FileID) error {
	var rows []lookalikeRow
	seen := map[c.FileID]bool{anchor: true}
	for _, f := range files {
		if !seen[f] {
			seen[f] = true
			rows = append(rows, lookalikeRow{FileID: int64(f), AnchorID: int64(anchor)})
		}
	}
	for start := 0; start < len(rows); start += censusChunk {
		part := rows[start:min(start+censusChunk, len(rows))]
		if _, err := tx.NewInsert().Model(&part).On("CONFLICT (file_id, anchor_id) DO NOTHING").Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) LookalikeDismissed(ctx context.Context, files []c.FileID) ([]c.LookalikePair, error) {
	var rows []lookalikeRow
	q := l.db.NewSelect().Model(&rows).Order("ld.file_id", "ld.anchor_id")
	if len(files) > 0 {
		ids := bun.List(conv.Plain(files))
		q = q.Where("ld.file_id IN (?) OR ld.anchor_id IN (?)", ids, ids)
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r lookalikeRow) c.LookalikePair {
		return c.LookalikePair{File: c.FileID(r.FileID), Anchor: c.FileID(r.AnchorID)}
	}), nil
}

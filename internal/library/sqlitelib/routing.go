package sqlitelib

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Which files a conditional role runs on (ADR 0047 §3): the folders'
// rules, the owner's confirm or reject, the classifier's condition scores.

type roleRuleRow struct {
	bun.BaseModel `bun:"table:role_rules,alias:rr"`

	DirID int64  `bun:"dir_id,pk"`
	Role  string `bun:"role,pk"`
	Mode  string `bun:"mode"`
}

type conditionScoreRow struct {
	bun.BaseModel `bun:"table:condition_scores,alias:cs"`

	FileID  int64   `bun:"file_id,pk"`
	TagID   int64   `bun:"tag_id,pk"`
	ModelID string  `bun:"model_id,pk"`
	Score   float64 `bun:"score"`
}

func (l *Library) SetRoleRule(ctx context.Context, step c.StepID, dir c.DirID, role c.ModelRole, mode c.RoleMode) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "dirs", int64(dir)); err != nil {
			return err
		}
		if mode == "" {
			_, err := tx.NewDelete().Model((*roleRuleRow)(nil)).
				Where("dir_id = ?", int64(dir)).Where("role = ?", string(role)).Exec(ctx)
			return err
		}
		row := roleRuleRow{DirID: int64(dir), Role: string(role), Mode: string(mode)}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (dir_id, role) DO UPDATE").
			Set("mode = EXCLUDED.mode").Where("rr.mode <> EXCLUDED.mode").Exec(ctx)
		return err
	})
}

func (l *Library) RoleRules(ctx context.Context) ([]c.RoleRule, error) {
	var rows []struct {
		DirID int64  `bun:"dir_id"`
		Path  string `bun:"path"`
		Role  string `bun:"role"`
		Mode  string `bun:"mode"`
	}
	err := l.db.NewSelect().Model((*roleRuleRow)(nil)).ColumnExpr("rr.dir_id, d.path, rr.role, rr.mode").
		Join("JOIN dirs AS d ON d.id = rr.dir_id").OrderExpr("d.path_key, rr.role").Scan(ctx, &rows)
	out := make([]c.RoleRule, 0, len(rows))
	for _, r := range rows {
		out = append(out, c.RoleRule{Dir: c.DirID(r.DirID), Path: r.Path, Role: c.ModelRole(r.Role), Mode: c.RoleMode(r.Mode)})
	}
	return out, err
}

// nearestRulesSQL walks up from each file's folder and gives the rules of
// the role met on the way, with how far up each is.
const nearestRulesSQL = `WITH RECURSIVE up (file_id, dir_id, depth) AS (
	SELECT f.id, f.dir_id, 0 FROM files AS f WHERE f.id IN (?)
	UNION ALL
	SELECT up.file_id, d.parent_id, up.depth + 1 FROM up JOIN dirs AS d ON d.id = up.dir_id
	WHERE d.parent_id IS NOT NULL
)
SELECT up.file_id, rr.mode, up.depth FROM up JOIN role_rules AS rr ON rr.dir_id = up.dir_id AND rr.role = ?`

func (l *Library) FilesMatching(ctx context.Context, files []c.FileID, role c.ModelRole, cond c.RoleCondition) (map[c.FileID]c.Matching, error) {
	out := map[c.FileID]c.Matching{}
	tag, err := l.conditionTag(ctx, cond)
	if err != nil {
		return nil, err
	}
	err = eachChunk(files, func(part []int64) error {
		return l.matchChunk(ctx, part, role, cond, tag, out)
	})
	return out, err
}

// conditionTag is the ID of the tag a condition names, 0 when there is
// none.
func (l *Library) conditionTag(ctx context.Context, cond c.RoleCondition) (int64, error) {
	var tag int64
	err := l.db.NewSelect().Model((*tagRow)(nil)).Column("id").
		Where("type = ?", string(cond.TagType)).Where("name_key = ?", tagkey.Fold(cond.TagName)).Scan(ctx, &tag)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	return tag, nil
}

// matchChunk answers the condition for one chunk of files.
func (l *Library) matchChunk(ctx context.Context, part []int64, role c.ModelRole, cond c.RoleCondition, tag int64, out map[c.FileID]c.Matching) error {
	known, rules, err := l.nearestRules(ctx, part, role)
	if err != nil {
		return err
	}
	decided, scores, err := l.tagAnswers(ctx, part, tag, cond.Model)
	if err != nil {
		return err
	}
	for _, id := range known {
		out[c.FileID(id)] = answer(rules[id], decided[id], scores, id, tag, cond.Min)
	}
	return nil
}

// answer is one file's answer, in the order of FilesMatching.
func answer(rule string, decided string, scores map[int64]float64, id, tag int64, minScore float64) c.Matching {
	switch {
	case tag != 0 && decided == string(c.TagConfirmed):
		return c.MatchYes
	case tag != 0 && decided == string(c.TagRejected):
		return c.MatchNo
	case rule == string(c.RoleAlways):
		return c.MatchYes
	case rule == string(c.RoleNever):
		return c.MatchNo
	case tag == 0:
		return c.MatchNo
	}
	score, ok := scores[id]
	switch {
	case !ok:
		return c.MatchUndecided
	case score >= minScore:
		return c.MatchYes
	}
	return c.MatchNo
}

// nearestRules gives the files that exist and the mode of the nearest
// folder rule of each that has one.
func (l *Library) nearestRules(ctx context.Context, part []int64, role c.ModelRole) ([]int64, map[int64]string, error) {
	var known []int64
	if err := l.db.NewSelect().Model((*fileRow)(nil)).Column("id").
		Where("id IN (?)", bun.List(part)).Order("id").Scan(ctx, &known); err != nil {
		return nil, nil, err
	}
	var rows []struct {
		FileID int64  `bun:"file_id"`
		Mode   string `bun:"mode"`
		Depth  int    `bun:"depth"`
	}
	if err := l.db.NewRaw(nearestRulesSQL, bun.List(part), string(role)).Scan(ctx, &rows); err != nil {
		return nil, nil, err
	}
	rules, depth := map[int64]string{}, map[int64]int{}
	for _, r := range rows {
		if d, ok := depth[r.FileID]; !ok || r.Depth < d {
			rules[r.FileID], depth[r.FileID] = r.Mode, r.Depth
		}
	}
	return known, rules, nil
}

// tagAnswers reads the owner's state of the tag on the files, confirmed or
// rejected, and their condition scores.
func (l *Library) tagAnswers(ctx context.Context, part []int64, tag int64, model string) (map[int64]string, map[int64]float64, error) {
	decided, scores := map[int64]string{}, map[int64]float64{}
	if tag == 0 {
		return decided, scores, nil
	}
	var states []assignmentRow
	if err := l.db.NewSelect().Model(&states).Column("file_id", "state").
		Where("a.tag_id = ?", tag).Where("a.file_id IN (?)", bun.List(part)).
		Where("a.state <> ?", string(c.TagSuggested)).Scan(ctx); err != nil {
		return nil, nil, err
	}
	for _, s := range states {
		decided[s.FileID] = s.State
	}
	var rows []conditionScoreRow
	if err := l.db.NewSelect().Model(&rows).Where("cs.tag_id = ?", tag).Where("cs.model_id = ?", model).
		Where("cs.file_id IN (?)", bun.List(part)).Scan(ctx); err != nil {
		return nil, nil, err
	}
	for _, r := range rows {
		scores[r.FileID] = r.Score
	}
	return decided, scores, nil
}

func (l *Library) PutConditionScores(ctx context.Context, tag c.TagID, model string, scores map[c.FileID]float32) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(tag)); err != nil {
			return err
		}
		files := make([]c.FileID, 0, len(scores))
		for f := range scores {
			files = append(files, f)
		}
		return eachChunk(files, func(part []int64) error {
			known, err := storedFiles(ctx, tx, conv.Typed[c.FileID](part))
			if err != nil || len(known) == 0 {
				return err
			}
			rows := conv.Map(known, func(f int64) conditionScoreRow {
				return conditionScoreRow{FileID: f, TagID: int64(tag), ModelID: model, Score: float64(scores[c.FileID(f)])}
			})
			_, err = tx.NewInsert().Model(&rows).On("CONFLICT (file_id, tag_id, model_id) DO UPDATE").
				Set("score = EXCLUDED.score").Exec(ctx)
			return err
		})
	})
}

func (l *Library) ConditionScores(ctx context.Context, tag c.TagID, model string, files []c.FileID) (map[c.FileID]float32, error) {
	out := map[c.FileID]float32{}
	err := eachChunk(files, func(part []int64) error {
		var rows []conditionScoreRow
		err := l.db.NewSelect().Model(&rows).Where("cs.tag_id = ?", int64(tag)).Where("cs.model_id = ?", model).
			Where("cs.file_id IN (?)", bun.List(part)).Scan(ctx)
		for _, r := range rows {
			out[c.FileID(r.FileID)] = float32(r.Score)
		}
		return err
	})
	return out, err
}

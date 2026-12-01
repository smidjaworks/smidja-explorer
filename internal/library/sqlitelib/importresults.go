package sqlitelib

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// importResultRow is what an import from a folder did, kept with the step
// of undo it made; the foreign key removes it with the step (ADR 0052).
type importResultRow struct {
	bun.BaseModel `bun:"table:import_results"`

	StepID    int64  `bun:"step_id,pk"`
	JSON      string `bun:"json"`
	CreatedAt int64  `bun:"created_at"`
}

func (l *Library) PutImportResult(ctx context.Context, step c.StepID, result string) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "undo_steps", int64(step)); err != nil {
			return err
		}
		row := importResultRow{StepID: int64(step), JSON: result, CreatedAt: nanos(l.clock())}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (step_id) DO UPDATE").Set("json = EXCLUDED.json").Exec(ctx)
		return err
	})
}

func (l *Library) ImportResult(ctx context.Context, step c.StepID) (string, bool, error) {
	var row importResultRow
	err := l.db.NewSelect().Model(&row).Where("step_id = ?", int64(step)).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return row.JSON, err == nil, err
}

package dbtest

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// Querier is what reads a plan: a *bun.DB, or a *sql.DB.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// PlanStep is one line of SQLite's plan of a query.
type PlanStep struct {
	ID, Parent int
	Detail     string
}

// PlanSteps is SQLite's plan of the query q, step by step.
func PlanSteps(ctx context.Context, db Querier, q string) ([]PlanStep, error) {
	rows, err := db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+q)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var steps []PlanStep
	for rows.Next() {
		var s PlanStep
		var unused int
		if err := rows.Scan(&s.ID, &s.Parent, &unused, &s.Detail); err != nil {
			return nil, err
		}
		steps = append(steps, s)
	}
	return steps, rows.Err()
}

// Plan is SQLite's plan of the query q, one step a line.
func Plan(t testing.TB, db Querier, q string) string {
	t.Helper()
	steps, err := PlanSteps(ctx, db, q)
	Must(t, err)
	lines := make([]string, len(steps))
	for i, s := range steps {
		lines[i] = s.Detail
	}
	return strings.Join(lines, "\n")
}

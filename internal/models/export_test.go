package models

import (
	"context"
	"testing"

	"reflib/internal/library/memlib"
)

// What check_served_test.go reaches of the manager. That test is an
// external one, models_test, as it runs the check through serve's runners
// and serve imports this package; these go when the manager leaves the
// package (ADR 0071 step 4).

// CheckServed is checkServed.
var CheckServed = checkServed

// FileExists is fileExists.
var FileExists = fileExists

// NewTestManager is newTestManager's manager and its store.
func NewTestManager(t *testing.T) (*Manager, *memlib.Library) {
	t.Helper()
	m, _, lib := newTestManager(t)
	return m, lib
}

// Check is m.check.
func (m *Manager) Check(ctx context.Context, id string) error { return m.check(ctx, id) }

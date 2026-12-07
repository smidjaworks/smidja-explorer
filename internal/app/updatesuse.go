package app

import (
	"context"

	"reflib/internal/app/feature/updates"
)

// UseUpdates makes the core's updates from cfg, with the Queue's board and
// the work an install waits for, and reads their settings.
func (k *Core) UseUpdates(ctx context.Context, cfg updates.UpdatesConfig) error {
	cfg.Board = k.Jobs
	cfg.Busy = func() []string { return k.Jobs.Running(updates.UpdateHoldKinds...) }
	cfg.Store = k.Lib
	cfg.Plat = k.Plat
	cfg.DataDir = k.DataDir
	cfg.Sent = k.Sent
	k.Updates = updates.NewUpdates(cfg)
	k.Runner.Add(k.Updates.Job())
	return k.Updates.Load(ctx)
}

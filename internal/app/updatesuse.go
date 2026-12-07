package app

import "context"

// UseUpdates makes the core's updates from cfg, with the Queue's board and
// the work an install waits for, and reads their settings.
func (k *Core) UseUpdates(ctx context.Context, cfg UpdatesConfig) error {
	cfg.Board = k.Jobs
	cfg.Busy = func() []string { return k.Jobs.Running(updateHoldKinds...) }
	cfg.Store = k.Lib
	cfg.Plat = k.Plat
	cfg.DataDir = k.DataDir
	cfg.Sent = k.Sent
	k.Updates = NewUpdates(cfg)
	k.Runner.Add(updatesJob{k.Updates})
	return k.Updates.Load(ctx)
}

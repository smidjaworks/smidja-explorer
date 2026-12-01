package app

import (
	"context"

	"reflib/internal/audit"

	c "reflib/internal/contracts"
)

// keyFileLog is the setting of the file log's reads (ADR 0050 §4): "off",
// "counted" or "every". It has no row in the settings yet; it waits for
// its board.
const keyFileLog = "fileLog"

// FileLogReads is how the file log records reads, as stored; off for
// anything else, as before library.db is open.
func FileLogReads(ctx context.Context, store c.SettingsStore) (audit.ReadLevel, error) {
	v, err := readSettingOr(ctx, store, keyFileLog, string(audit.ReadsOff))
	switch level := audit.ReadLevel(v); level {
	case audit.ReadsCounted, audit.ReadsEvery:
		return level, err
	}
	return audit.ReadsOff, err
}

// FileLogRoots are the library folders, for the file log's lines.
func FileLogRoots(ctx context.Context, lib c.Library) ([]audit.Root, error) {
	dirs, err := lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]audit.Root, 0, len(dirs))
	for _, d := range dirs {
		out = append(out, audit.Root{ID: int64(d.ID), Path: d.Path})
	}
	return out, nil
}

package undo

import (
	"context"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/event"
	"reflib/internal/app/setting"
	"reflib/internal/audit"

	c "reflib/internal/contracts"
)

// keyFileLog is the setting of the file log's reads (ADR 0050 §4, board
// 56): "off", "counted" or "every".
const keyFileLog = "fileLog"

// FileLogReads is how the file log records reads, as stored; off for
// anything else, as before library.db is open.
func FileLogReads(ctx context.Context, store c.SettingsStore) (audit.ReadLevel, error) {
	v, err := setting.ReadOr(ctx, store, keyFileLog, string(audit.ReadsOff))
	return readLevel(v), err
}

// readLevel is a stored or sent level; off for anything else.
func readLevel(v string) audit.ReadLevel {
	switch level := audit.ReadLevel(v); level {
	case audit.ReadsCounted, audit.ReadsEvery:
		return level
	}
	return audit.ReadsOff
}

// FileLogRoots are the library folders, for the file log's lines.
func FileLogRoots(ctx context.Context, lib c.FileLookup) ([]audit.Root, error) {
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

// fileLog is the file log as the undo uses it: where it is, the level of
// reads it is told, and the event that says it stopped or goes again.
type fileLog struct {
	log   *audit.Log
	reads func(audit.ReadLevel) // tells the gateway a new level
	revs  event.Sequence
	emit  event.Emit // filelog.reading, while the log is read back
}

// UseFileLog gives the undo the file log: its row in the settings reads
// it, a change of the level of reads is told to reads at once, and
// filelog.state is sent when the log stops being writable and when it is
// written again (board 56).
func (k *Undoing) UseFileLog(lg *audit.Log, reads func(audit.ReadLevel), emit event.Emit) {
	k.fileLog = &fileLog{log: lg, reads: reads, emit: emit}
	f := k.fileLog
	lg.OnState(func(writable bool) {
		f.revs.Send(emit, api.EvFileLog, func(rev api.Rev) (any, bool) {
			return api.FileLogState{Rev: rev, Writable: writable}, true
		})
	})
}

// PutFileLog stores the level of reads and has the gateway follow it.
func (k *Undoing) PutFileLog(ctx context.Context, v string) error {
	level := readLevel(v)
	if err := k.Put(ctx, keyFileLog, string(level)); err != nil {
		return err
	}
	if k.fileLog != nil && k.fileLog.reads != nil {
		k.fileLog.reads(level)
	}
	return nil
}

// FileLogService is api.FileLogAPI.
type FileLogService struct {
	core *Undoing
	mu   sync.Mutex
}

var _ api.FileLogAPI = (*FileLogService)(nil)

func NewFileLogService(core *Undoing) *FileLogService { return &FileLogService{core: core} }

// Info reads where the log is and how large, when the section opens.
func (s *FileLogService) Info() (api.FileLogInfo, error) {
	if s.core.fileLog == nil {
		return api.FileLogInfo{Writable: true}, apierr.NotBuilt()
	}
	in := s.core.fileLog.log.Info()
	return api.FileLogInfo{
		Path: in.Path, Exists: in.Exists, Size: in.Size, Older: in.Older,
		MaxBytes: audit.Limit * audit.Keep, Writable: in.Writable,
	}, nil
}

// Reveal shows files.jsonl selected in Explorer; before the first line,
// the logs folder, or the data folder while that is not made. The log is
// the app's own file, so this is not recorded (ADR 0050 §6).
func (s *FileLogService) Reveal() error {
	if s.core.fileLog == nil {
		return apierr.NotBuilt()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx := s.core.Owner(c.ByOpen)
	in := s.core.fileLog.log.Info()
	path := in.Path
	if !in.Exists {
		path = in.Dir
		if _, err := s.core.Files.Stat(ctx, path); err != nil {
			path = s.core.DataDir
		}
	}
	if err := s.core.Files.Reveal(ctx, path); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the file log", err)
	}
	return nil
}

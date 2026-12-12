package undo

import (
	"path/filepath"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/audit"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Entries reads the entries of the file log q picks, newest first (ADR
// 0050 §5). The log's own files are read, not the owner's: not recorded.
func (s *FileLogService) Entries(q api.FileLogQuery) (api.FileLogPage, error) {
	if s.core.fileLog == nil {
		return api.FileLogPage{}, apierr.NotBuilt()
	}
	page, err := s.core.fileLog.log.Entries(audit.Query{
		Before: q.Before, Limit: q.Limit, Kind: q.Kind, Op: q.Op, Result: q.Result, By: q.By, Job: q.Job,
		Step: q.Step, From: timeOrZero(q.From), To: timeOrZero(q.To), Path: q.Path, Progress: s.reading(),
	})
	if err != nil {
		return api.FileLogPage{}, s.unread(err)
	}
	entries := s.core.shownEntries(s.core.Browse(), page.Entries, q.Path != "")
	return api.FileLogPage{Entries: conv.Map(entries, s.entry), Next: page.Next}, nil
}

// Summary counts the entries of the local days from the one that holds
// from to the one that holds to, both included, in one pass over the log.
func (s *FileLogService) Summary(from, to int64) (api.FileLogSummary, error) {
	if s.core.fileLog == nil {
		return api.FileLogSummary{}, apierr.NotBuilt()
	}
	start, end := daysOf(from, to)
	sum, err := s.core.fileLog.log.Summary(start, end, s.reading())
	if err != nil {
		return api.FileLogSummary{}, s.unread(err)
	}
	return api.FileLogSummary{From: base.Ms(start), To: base.Ms(end), Ops: sum.Ops, Results: sum.Results, Outside: sum.Outside}, nil
}

// reading sends filelog.reading after each log file a read back reads,
// of the files the log keeps now; nil without an emit.
func (s *FileLogService) reading() func(read int) {
	emit := s.core.fileLog.emit
	if emit == nil {
		return nil
	}
	of := s.core.fileLog.log.Info().Older + 1
	return func(read int) {
		emit(api.EvFileLogReading, api.FileLogReading{Read: min(read, of), Of: of})
	}
}

// RevealEntry shows the file of the entry with this seq in Explorer
// (board 62): revealed picks which path.
func (s *FileLogService) RevealEntry(seq int64) error {
	e, err := s.entryAt(seq)
	if err != nil {
		return err
	}
	ctx := s.core.Owner(c.ByOpen)
	path := revealed(e)
	if _, err := s.core.Files.Stat(ctx, path); err != nil {
		path = filepath.Dir(path) // gone since: the folder it was in
	}
	if err := s.core.Files.Reveal(ctx, path); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the file", err)
	}
	return nil
}

// FileOf is the library's file at the path of the entry with this seq,
// where revealed says, for Show in the browser (board 155); 0 when the
// library has no file there on disk.
func (s *FileLogService) FileOf(seq int64) (int64, error) {
	e, err := s.entryAt(seq)
	if err != nil {
		return 0, err
	}
	found, err := s.core.Lib.FilesAt(s.core.Browse(), []string{revealed(e)})
	if err != nil {
		return 0, apierr.Store(err, apierr.FileUnknown())
	}
	if len(found) == 0 {
		return 0, nil
	}
	return int64(found[0].ID), nil
}

// entryAt is the entry with this seq.
func (s *FileLogService) entryAt(seq int64) (audit.Entry, error) {
	if s.core.fileLog == nil {
		return audit.Entry{}, apierr.NotBuilt()
	}
	page, err := s.core.fileLog.log.Entries(audit.Query{Before: seq + 1, Limit: 1})
	if err != nil {
		return audit.Entry{}, s.unread(err)
	}
	if len(page.Entries) == 0 || page.Entries[0].Seq != seq {
		return audit.Entry{}, errEntryGone()
	}
	shown := s.core.shownEntries(s.core.Browse(), page.Entries, true)
	if len(shown) == 0 {
		return audit.Entry{}, errEntryGone()
	}
	return shown[0], nil
}

func errEntryGone() error {
	return apierr.New(api.APINotFound, api.ReasonEntryGone, "The entry is no longer in the file log", nil)
}

// revealed is the path of e to show: where a copy, move or rename put the
// file when it was done, else where it was; the folder a file sent to the
// recycle bin was in.
func revealed(e audit.Entry) string {
	path := e.Path
	if path == "" && len(e.Paths) > 0 {
		path = e.Paths[0]
	}
	switch {
	case e.To != "" && e.Result == "ok":
		return e.To
	case e.From != "":
		return e.From
	case e.Op == "trash" && e.Result == "ok":
		return filepath.Dir(path)
	}
	return path
}

// unread is the error of a log file that could not be read.
func (s *FileLogService) unread(err error) error {
	path := s.core.fileLog.log.Info().Path
	return apierr.New(api.APIFileSystem, api.ReasonReadFailed, "Could not read the file log: "+err.Error(),
		map[string]string{api.ValuePath: path, api.ValueDetail: err.Error()})
}

// dayOf is the local midnight that begins t's day and the one after it.
func dayOf(t time.Time) (time.Time, time.Time) {
	t = t.Local()
	from := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
	return from, from.AddDate(0, 0, 1)
}

// daysOf is the local midnight that begins from's day and the one that
// ends to's day; the zero time for an end that is 0, which is open. Ends
// in the wrong order are taken the other way round.
func daysOf(from, to int64) (time.Time, time.Time) {
	if from != 0 && to != 0 && to < from {
		from, to = to, from
	}
	var start, end time.Time
	if from != 0 {
		start, _ = dayOf(time.UnixMilli(from))
	}
	if to != 0 {
		_, end = dayOf(time.UnixMilli(to))
	}
	return start, end
}

// timeOrZero is ms as a time; the zero time for 0, an open end.
func timeOrZero(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// entry is the DTO of an entry: an unfinished change still runs when its
// action is of this run of the app, and else the app stopped during it.
func (s *FileLogService) entry(e audit.Entry) api.FileLogEntry {
	ms := int64(-1)
	if e.Ms != nil {
		ms = *e.Ms
	}
	return api.FileLogEntry{
		Seq: e.Seq, Kind: e.Kind, StartMs: e.T, EndMs: e.EndT, Op: e.Op, Root: e.Root,
		Path: e.Path, Paths: e.Paths, From: e.From, To: e.To, Size: e.Size,
		By: e.By, Action: e.Action, Job: e.Job, Step: e.Step, Counts: e.Counts, Bytes: e.Bytes,
		Result: e.Result, Err: e.Err, TookMs: ms,
		Running: e.Result == audit.Unfinished && s.core.Run.ThisRun(e.Action),
		Was:     e.Was, Seen: e.Seen,
	}
}

package app

import (
	"time"

	"reflib/internal/api"
	"reflib/internal/audit"
)

// Entries reads the entries of the file log q picks, newest first (ADR
// 0050 §5). The log's own files are read, not the owner's: not recorded.
func (s *FileLogService) Entries(q api.FileLogQuery) (api.FileLogPage, error) {
	if s.core.fileLog == nil {
		return api.FileLogPage{}, errNotBuilt()
	}
	page, err := s.core.fileLog.log.Entries(audit.Query{
		Before: q.Before, Limit: q.Limit, Op: q.Op, Result: q.Result, By: q.By, Job: q.Job, Step: q.Step,
		From: timeOrZero(q.From), To: timeOrZero(q.To), Path: q.Path,
	})
	if err != nil {
		return api.FileLogPage{}, s.unread(err)
	}
	return api.FileLogPage{Entries: mapSlice(page.Entries, fileLogEntry), Next: page.Next}, nil
}

// Summary counts the entries of the local day that holds day.
func (s *FileLogService) Summary(day int64) (api.FileLogSummary, error) {
	if s.core.fileLog == nil {
		return api.FileLogSummary{}, errNotBuilt()
	}
	from, to := dayOf(time.UnixMilli(day))
	sum, err := s.core.fileLog.log.Summary(from, to)
	if err != nil {
		return api.FileLogSummary{}, s.unread(err)
	}
	return api.FileLogSummary{From: from.UnixMilli(), To: to.UnixMilli(), Ops: sum.Ops, Results: sum.Results}, nil
}

// unread is the error of a log file that could not be read.
func (s *FileLogService) unread(err error) error {
	path := s.core.fileLog.log.Info().Path
	return fail(api.APIFileSystem, api.ReasonReadFailed, "Could not read the file log: "+err.Error(),
		map[string]string{"path": path, "detail": err.Error()})
}

// dayOf is the local midnight that begins t's day and the one after it.
func dayOf(t time.Time) (time.Time, time.Time) {
	t = t.Local()
	from := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
	return from, from.AddDate(0, 0, 1)
}

// timeOrZero is ms as a time; the zero time for 0, an open end.
func timeOrZero(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// fileLogEntry is the DTO of an entry.
func fileLogEntry(e audit.Entry) api.FileLogEntry {
	ms := int64(-1)
	if e.Ms != nil {
		ms = *e.Ms
	}
	return api.FileLogEntry{
		Seq: e.Seq, Kind: e.Kind, T: e.T, EndT: e.EndT, Op: e.Op, Root: e.Root,
		Path: e.Path, Paths: e.Paths, From: e.From, To: e.To, Size: e.Size,
		By: e.By, Action: e.Action, Job: e.Job, Step: e.Step, Counts: e.Counts, Bytes: e.Bytes,
		Result: e.Result, Err: e.Err, Ms: ms,
	}
}

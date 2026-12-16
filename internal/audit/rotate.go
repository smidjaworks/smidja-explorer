package audit

// rotate closes FileName, moves every older file up a number, the one past
// Keep dropping off, and opens a new FileName; the lock is held. The log's
// files are the app's own, under names it chose (ADR 0050 §5). While
// FileName cannot be moved no older file goes, and the write fails as one to
// a log that cannot be opened does. It waits for a reader to finish the one
// file it reads (read.go).
func (l *Log) rotate() error {
	l.files.Lock()
	defer l.files.Unlock()
	if l.f != nil {
		_ = l.f.Sync()
		_ = l.f.Close()
		l.f = nil
	}
	if err := filesIn(l.dir).Turn(); err != nil {
		return err
	}
	l.rotations++
	return l.open()
}

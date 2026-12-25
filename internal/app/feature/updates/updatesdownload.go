package updates

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/job"
	"reflib/internal/models/fetch"
	"reflib/internal/update"
)

// The download of a found release's installer (board 120, 5, 6, 14, 15):
// first the release's SHA256SUMS and its signature, checked against the
// key built in; then the installer through the models' part file, resumed
// after a pause or a lost connection and checked against the SHA-256 the
// signed list gives. A file that fails is thrown away and never run.

// The causes a download ends for, besides a failure.
var (
	errUpdatePaused  = errors.New("the download of the update was paused")
	errUpdateStopped = errors.New("the download of the update was stopped")
	errAppEnds       = errors.New("the app ends")
)

// checkError is a download that did not pass its check: the SHA-256s, or
// a list not signed with the key.
type checkError struct{ expected, got string }

func (e *checkError) Error() string {
	return fmt.Sprintf("the download did not pass its check: expected %s, got %s", e.expected, e.got)
}

// roomError is a drive without room for the file.
type roomError struct {
	drive string
	need  int64
}

func (e *roomError) Error() string { return fmt.Sprintf("%s needs %d bytes more", e.drive, e.need) }

// updateProgressEvery is the least time between two events of a download's
// progress.
const updateProgressEvery = 250 * time.Millisecond

// Download is Install: it downloads and checks the found release, or goes
// on with a paused or failed download.
func (u *Updates) Download() error {
	if u == nil || u.cfg.Source == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	if u.st.Found == nil || u.st.Portable {
		u.mu.Unlock()
		return errNoUpdate()
	}
	switch u.st.Download.State {
	case api.UpdateDownloading, api.UpdateChecking, api.UpdateReady:
		u.mu.Unlock()
		return nil
	}
	if u.closed {
		u.mu.Unlock()
		return nil
	}
	rel := u.rel
	ctx, cancel := context.WithCancelCause(context.Background())
	u.cancel = cancel
	u.st.Download = api.UpdateDownload{State: api.UpdateChecking, Done: u.st.Download.Done, Total: rel.Installer.Size}
	u.mu.Unlock()
	u.line(rel).Start(0)
	u.changed()
	u.work.Go(func(context.Context) { u.fetch(ctx, rel) })
	return nil
}

// line is the Queue's line of the release's download.
func (u *Updates) line(rel update.Release) *job.JobLine {
	if u.cfg.Board == nil {
		return nil
	}
	return u.cfg.Board.Line(api.JobUpdate, rel.Version)
}

// fetch downloads and checks the installer, and says how it ended.
func (u *Updates) fetch(ctx context.Context, rel update.Release) {
	got, err := u.download(ctx, rel)
	u.downloaded(ctx, rel, got, err)
}

// fetched is what a download of the installer left: the file, its SHA-256,
// and how its requests ended, for the sent list.
type fetched struct {
	path, sum string
	end       fetch.Ended
}

// download is the check of the list, the room, and the installer itself.
func (u *Updates) download(ctx context.Context, rel update.Release) (fetched, error) {
	want, err := u.listed(ctx, rel)
	if err != nil {
		return fetched{}, err
	}
	path := updateFilePath(u.cfg.DataDir, rel.Installer.Name)
	if err := u.room(path, rel.Installer.Size); err != nil {
		return fetched{}, err
	}
	u.setDownload(func(d *api.UpdateDownload) { d.State = api.UpdateDownloading })
	f := fetch.File{Name: rel.Installer.Name, URL: rel.Installer.URL, Size: rel.Installer.Size, SHA256: want}
	end, err := fetch.FetchFile(ctx, u.cfg.Client, f, path, func(done int64) { u.progress(rel, done) })
	if want, got, ok := fetch.WrongHash(err); ok {
		return fetched{end: end}, &checkError{expected: want, got: got}
	}
	if err != nil && end.Outcome == fetch.OutcomeDisk {
		if full := u.room(path, rel.Installer.Size); full != nil {
			err = full // the drive filled meanwhile
		}
	}
	return fetched{path: path, sum: want, end: end}, err
}

// listed reads SHA256SUMS and its signature, checks the signature with the
// key built in, and gives the installer's SHA-256 from it.
func (u *Updates) listed(ctx context.Context, rel update.Release) (string, error) {
	sums, err := u.getListed(ctx, rel.Sums, update.MaxSums)
	if err != nil {
		return "", err
	}
	sig, err := u.getListed(ctx, rel.Signature, update.MaxSig)
	if err != nil {
		return "", err
	}
	if err := update.Verify(sums, sig, u.cfg.Key); err != nil {
		return "", &checkError{expected: "", got: api.UpdateNotSigned}
	}
	want, err := update.SumOf(sums, rel.Installer.Name)
	if err != nil {
		return "", &checkError{expected: "", got: api.UpdateNotSigned}
	}
	return want, nil
}

// getListed reads SHA256SUMS or its signature, at most limit bytes, and
// puts the request in the sent list (board 131).
func (u *Updates) getListed(ctx context.Context, f update.Asset, limit int64) ([]byte, error) {
	data, answered, err := u.cfg.Source.Get(ctx, f.URL, limit)
	got := f.Name
	if err != nil {
		got = sentFailCode(ctx, err)
	}
	u.recordSent(api.SentUpdateSignature, f.URL, answered, got)
	return data, err
}

// room is a roomError when the data folder's drive cannot hold what is
// left of the file (fetch.Room).
func (u *Updates) room(path string, size int64) error {
	if need, _, ok := fetch.Room(u.cfg.Plat.FreeSpace, u.cfg.DataDir, size-fetch.PartSize(path)); !ok {
		return &roomError{drive: filepath.VolumeName(u.cfg.DataDir), need: need}
	}
	return nil
}

// progress tells the line and, at most every updateProgressEvery, the UI.
func (u *Updates) progress(rel update.Release, done int64) {
	u.line(rel).Progress(int(done), int(rel.Installer.Size))
	u.mu.Lock()
	u.st.Download.Done = done
	now := u.cfg.Now()
	send := now.Sub(u.lastSent) >= updateProgressEvery
	if send {
		u.lastSent = now
	}
	u.mu.Unlock()
	if send {
		u.changed()
	}
}

// setDownload changes the download's state and tells the UI.
func (u *Updates) setDownload(change func(d *api.UpdateDownload)) {
	u.mu.Lock()
	change(&u.st.Download)
	u.mu.Unlock()
	u.changed()
}

// downloaded records how the download ended.
func (u *Updates) downloaded(ctx context.Context, rel update.Release, got fetched, err error) {
	cause := context.Cause(ctx)
	if got.end.Asked && (err == nil || cause != nil) { // failed records the others
		u.recordSent(api.SentUpdateDownload, rel.Installer.URL, got.end.Answered, apierr.SentGot(rel.Installer.Name, got.end.Outcome))
	}
	switch {
	case err == nil:
		u.mu.Lock()
		u.ready, u.sum = got.path, got.sum
		u.mu.Unlock()
		u.setDownload(func(d *api.UpdateDownload) {
			*d = api.UpdateDownload{State: api.UpdateReady, Done: d.Total, Total: d.Total}
		})
		u.line(rel).End(nil)
	case errors.Is(cause, errAppEnds):
	case errors.Is(cause, errUpdatePaused):
		u.setDownload(func(d *api.UpdateDownload) { d.State = api.UpdatePaused })
		u.waiting(rel, api.JobPaused)
	case errors.Is(cause, errUpdateStopped):
		dropUpdatePart(updateFilePath(u.cfg.DataDir, rel.Installer.Name))
		u.setDownload(func(d *api.UpdateDownload) { *d = api.UpdateDownload{} })
		u.line(rel).End(context.Canceled)
	default:
		u.failed(rel, got.end, err)
	}
}

// failed records a download that failed, with how its last request ended:
// the part of a check that failed is thrown away; another keeps its part
// for Resume.
func (u *Updates) failed(rel update.Release, end fetch.Ended, err error) {
	logger.Warn("the download failed", "version", rel.Version, "err", err)
	code := downloadFailCode(end, err)
	sent := code
	if code == api.UpdateFileError {
		sent = api.SentStopped // the server answered: the drive did not take it
	}
	u.recordSent(api.SentUpdateDownload, rel.Installer.URL, end.Answered, sent)
	var check *checkError
	var room *roomError
	u.setDownload(func(d *api.UpdateDownload) {
		*d = api.UpdateDownload{State: api.UpdateFailedState, Done: d.Done, Total: d.Total, Failed: code}
		switch {
		case errors.As(err, &check):
			d.Done, d.Expected, d.Got = 0, check.expected, check.got
		case errors.As(err, &room):
			d.Drive, d.Need = room.drive, room.need
		}
	})
	if errors.As(err, &check) {
		dropUpdatePart(updateFilePath(u.cfg.DataDir, rel.Installer.Name))
		u.line(rel).End(err)
		return
	}
	u.waiting(rel, api.JobPaused)
}

// waiting ends the line's pass and keeps the line on the Queue, to be
// resumed.
func (u *Updates) waiting(rel update.Release, state string) {
	l := u.line(rel)
	l.Stop("")
	l.Set(func(st *api.JobStatus) { st.State = state })
}

// downloadFailCode is a download's failure as the UI's code: end is how the
// installer's last request ended, its zero value when none was made.
func downloadFailCode(end fetch.Ended, err error) string {
	var check *checkError
	var room *roomError
	switch {
	case errors.As(err, &check):
		return api.UpdateCheckFailed
	case errors.As(err, &room):
		return api.UpdateNoRoom
	case end.Outcome == fetch.OutcomeDisk:
		return api.UpdateFileError
	case end.Outcome == fetch.OutcomeBadReply:
		return api.UpdateBadReply
	}
	return failCode(err)
}

// Pause pauses the download; Resume goes on from its part.
func (u *Updates) Pause() error { return u.end(errUpdatePaused) }

// Stop ends the download and throws its part away.
func (u *Updates) Stop() error {
	if u == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	state, rel := u.st.Download.State, u.rel
	u.mu.Unlock()
	if state == api.UpdatePaused || state == api.UpdateFailedState {
		dropUpdatePart(updateFilePath(u.cfg.DataDir, rel.Installer.Name))
		u.setDownload(func(d *api.UpdateDownload) { *d = api.UpdateDownload{} })
		u.line(rel).End(context.Canceled)
		return nil
	}
	return u.end(errUpdateStopped)
}

// end cancels the running download for a cause.
func (u *Updates) end(cause error) error {
	if u == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.cancel != nil && (u.st.Download.State == api.UpdateDownloading || u.st.Download.State == api.UpdateChecking) {
		u.cancel(cause)
	}
	return nil
}

// Resume goes on with a paused or failed download.
func (u *Updates) Resume() error { return u.Download() }

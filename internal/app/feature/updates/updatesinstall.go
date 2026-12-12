package updates

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
)

// The install of a ready update (board 120, 7, 8, D10, D11): the second
// agreement, Restart and install, quits as the tray's Quit does and runs
// the release's own installer silently once the app's parts have stopped;
// or the owner chooses to have it run at the next quit. The installer waits
// for the app to end, installs over it, and starts it again (ADR 0058).

// InstallerArgs are what the installer is run with: silent, as an update.
var InstallerArgs = []string{"/S", "/UPDATE"}

// UpdateHoldKinds are the kinds of work an install waits for (rule 7): an
// export, an import, a copy or move, metadata files being written, a
// copy of the library.
var UpdateHoldKinds = []string{api.JobExport, api.JobImport, api.JobTransfer, api.JobMetadata, api.JobCopy}

// errUpdateHeld refuses Restart and install while work runs it waits for.
func errUpdateHeld(kind string) error {
	return apierr.New(api.APIBusy, api.ReasonUpdateHeld, "The update waits for running work to end", map[string]string{"kind": kind})
}

// Install is Restart and install: the app quits and the installer runs.
func (u *Updates) Install() error {
	if u == nil || u.cfg.Source == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	ready := u.ready
	u.mu.Unlock()
	if ready == "" {
		return errNoUpdate()
	}
	if holds := u.Status().Holds; len(holds) > 0 {
		return errUpdateHeld(holds[0])
	}
	if u.cfg.Quit != nil {
		go u.cfg.Quit(u.installAtEnd) // not inside the call that asked: the shutdown waits for calls to end
	}
	return nil
}

// installAtEnd has the installer run as the app ends: it ends now.
func (u *Updates) installAtEnd() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.run = true
}

// InstallAtQuit has the ready file installed when the app quits, or not.
func (u *Updates) InstallAtQuit(on bool) error {
	if u == nil || u.cfg.Source == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	if u.ready == "" {
		u.mu.Unlock()
		return errNoUpdate()
	}
	u.st.AtQuit = on
	u.mu.Unlock()
	u.changed()
	return nil
}

// Ending notes the work running as the app begins to end, before its
// parts stop: an install at the end waits for it (rule 7) whether it was
// Restart and install or Install at quit.
func (u *Updates) Ending() {
	if u == nil || u.cfg.Busy == nil {
		return
	}
	held := u.cfg.Busy()
	u.mu.Lock()
	u.held = held
	u.mu.Unlock()
}

// AtEnd is the installer the shell starts as the app ends, after Restart
// and install or at a quit Install at quit was chosen for; update.json is
// written first, for the next start to say how it went. None while work
// the install waits for was running as the app began to end, nor when
// the file no longer has the SHA-256 the signed list gave it.
func (u *Updates) AtEnd() (program string, args []string, ok bool) {
	if u == nil {
		return "", nil, false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.ready == "" || (!u.run && !u.st.AtQuit) {
		return "", nil, false
	}
	if len(u.held) > 0 {
		logger.Info("not installing at this end: work was running", "held", u.held)
		return "", nil, false
	}
	if err := checkInstaller(u.ready, u.sum); err != nil {
		logger.Error("not installing", "file", u.ready, "err", err)
		return "", nil, false
	}
	p := pendingUpdate{From: u.cfg.Version, To: u.rel.Version, File: u.ready, Notes: u.rel.Notes, StartedMs: u.cfg.Now().UnixMilli()}
	if err := writePending(u.cfg.DataDir, p); err != nil {
		logger.Error("writing the pending update", "file", updatePendingName, "err", err)
	}
	logger.Info("installing", "version", p.To, "from", p.From, "file", u.ready)
	return u.ready, InstallerArgs, true
}

// Seen says the outcome of the last install was shown.
func (u *Updates) Seen() error {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	u.st.Outcome = api.UpdateOutcome{}
	u.mu.Unlock()
	u.changed()
	return nil
}

// OpenReleasePage opens the found release's page in the browser.
func (u *Updates) OpenReleasePage() error {
	if u == nil || u.cfg.Source == nil {
		return errUpdatesOff()
	}
	u.mu.Lock()
	found := u.st.Found
	u.mu.Unlock()
	if found == nil || found.PageURL == "" {
		return errNoUpdate()
	}
	return u.cfg.Plat.OpenURL(found.PageURL)
}

// UpdatesService is api.UpdatesAPI: the Updates part of About and the
// dialogs of board 120.
type UpdatesService struct{ u *Updates }

var _ api.UpdatesAPI = (*UpdatesService)(nil)

func NewUpdatesService(u *Updates) *UpdatesService { return &UpdatesService{u: u} }

func (s *UpdatesService) Status() (api.UpdateStatus, error) { return s.u.Status(), nil }

func (s *UpdatesService) Check() (api.UpdateStatus, error) {
	return s.u.Check(context.Background(), true)
}

func (s *UpdatesService) SetEvery(every string) error {
	return s.u.SetEvery(context.Background(), every)
}

func (s *UpdatesService) Download() error             { return s.u.Download() }
func (s *UpdatesService) Pause() error                { return s.u.Pause() }
func (s *UpdatesService) Resume() error               { return s.u.Resume() }
func (s *UpdatesService) Stop() error                 { return s.u.Stop() }
func (s *UpdatesService) Install() error              { return s.u.Install() }
func (s *UpdatesService) InstallAtQuit(on bool) error { return s.u.InstallAtQuit(on) }
func (s *UpdatesService) Skip() error                 { return s.u.Skip(context.Background()) }

func (s *UpdatesService) Unskip() error          { return s.u.Unskip(context.Background()) }
func (s *UpdatesService) OpenReleasePage() error { return s.u.OpenReleasePage() }
func (s *UpdatesService) Seen() error            { return s.u.Seen() }

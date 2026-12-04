package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"os"
	"strings"

	"reflib/internal/api"
)

// The install of a ready update (board 120, 7, 8, D10, D11): the second
// agreement, Restart and install, quits as the tray's Quit does and runs
// the release's own installer silently once the app's parts have stopped;
// or the owner chooses to have it run at the next quit. The installer waits
// for the app to end, installs over it, and starts it again (ADR 0058).

// InstallerArgs are what the installer is run with: silent, as an update.
var InstallerArgs = []string{"/S", "/UPDATE"}

// updateHoldKinds are the kinds of work an install waits for (rule 7): an
// export, an import, a copy or move, metadata files being written, a
// copy of the library.
var updateHoldKinds = []string{api.JobExport, api.JobImport, api.JobTransfer, api.JobMetadata, api.JobCopy}

// errUpdateHeld refuses Restart and install while work runs it waits for.
func errUpdateHeld(kind string) error {
	return fail(api.APIBusy, api.ReasonUpdateHeld, "The update waits for running work to end", map[string]string{"kind": kind})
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
	u.mu.Lock()
	u.run = true
	u.mu.Unlock()
	if u.cfg.Quit != nil {
		go u.cfg.Quit() // not inside the call that asked: the shutdown waits for calls to end
	}
	return nil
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
		log.Printf("updates: not installing at this end: %v was running", u.held)
		return "", nil, false
	}
	if err := checkInstaller(u.ready, u.sum); err != nil {
		log.Printf("updates: not installing %s: %v", u.ready, err)
		return "", nil, false
	}
	p := pendingUpdate{From: u.cfg.Version, To: u.rel.Version, File: u.ready, Notes: u.rel.Notes, StartedMs: u.cfg.Now().UnixMilli()}
	if err := writePending(u.cfg.DataDir, p); err != nil {
		log.Printf("updates: writing %s: %v", updatePendingName, err)
	}
	log.Printf("updates: installing %s over %s with %s", p.To, p.From, u.ready)
	return u.ready, InstallerArgs, true
}

// checkInstaller hashes the installer again right before it runs: the
// file sat in the data folder since its download was checked, maybe for
// hours, and is run only when it still has the SHA-256 want.
func checkInstaller(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return &checkError{expected: want, got: got}
	}
	return nil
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
type UpdatesService struct{ core *Core }

var _ api.UpdatesAPI = (*UpdatesService)(nil)

func NewUpdatesService(k *Core) *UpdatesService { return &UpdatesService{core: k} }

func (s *UpdatesService) Status() (api.UpdateStatus, error) { return s.core.Updates.Status(), nil }

func (s *UpdatesService) Check() (api.UpdateStatus, error) {
	return s.core.Updates.Check(context.Background(), true)
}

func (s *UpdatesService) SetEvery(every string) error {
	return s.core.Updates.SetEvery(context.Background(), every)
}

func (s *UpdatesService) Download() error             { return s.core.Updates.Download() }
func (s *UpdatesService) Pause() error                { return s.core.Updates.Pause() }
func (s *UpdatesService) Resume() error               { return s.core.Updates.Resume() }
func (s *UpdatesService) Stop() error                 { return s.core.Updates.Stop() }
func (s *UpdatesService) Install() error              { return s.core.Updates.Install() }
func (s *UpdatesService) InstallAtQuit(on bool) error { return s.core.Updates.InstallAtQuit(on) }
func (s *UpdatesService) Skip() error                 { return s.core.Updates.Skip(context.Background()) }

func (s *UpdatesService) Unskip() error          { return s.core.Updates.Unskip(context.Background()) }
func (s *UpdatesService) OpenReleasePage() error { return s.core.Updates.OpenReleasePage() }
func (s *UpdatesService) Seen() error            { return s.core.Updates.Seen() }

// Running are the kinds among kinds with a line at work now.
func (b *JobBoard) Running(kinds ...string) []string {
	out := []string{}
	for _, kind := range kinds {
		for _, l := range b.ofKind(kind) {
			if l.Running() {
				out = append(out, kind)
				break
			}
		}
	}
	return out
}

// UseUpdates makes the core's updates from cfg, with the Queue's board and
// the work an install waits for, and reads their settings.
func (k *Core) UseUpdates(ctx context.Context, cfg UpdatesConfig) error {
	cfg.Board = k.Jobs
	cfg.Busy = func() []string { return k.Jobs.Running(updateHoldKinds...) }
	cfg.Store = k.Lib
	cfg.Plat = k.Plat
	cfg.DataDir = k.DataDir
	k.Updates = NewUpdates(cfg)
	return k.Updates.Load(ctx)
}

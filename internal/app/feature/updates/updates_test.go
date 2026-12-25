package updates

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/job"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/models/fetch"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
	"reflib/internal/update"

	c "reflib/internal/contracts"
)

// releaseServer is a fake GitHub: the newest release, its SHA256SUMS
// signed with a test key, and its installer. Nothing reaches GitHub. The
// tests that download from it run one at a time: a dozen downloads at once
// over loopback stall behind a machine's web shield.
type releaseServer struct {
	srv       *httptest.Server
	key       ed25519.PublicKey
	priv      ed25519.PrivateKey
	version   string
	installer []byte
	sums      []byte
	sig       []byte
	hold      chan struct{} // when set, the installer's bytes wait for it
	mu        sync.Mutex
	agents    []string
	asked     []string
	// assets, when set, answers the release's files: the server redirects
	// them there, as GitHub sends its assets to another host.
	assets *httptest.Server
}

const testInstaller = "smidja-explorer-0.2.0-amd64-installer.exe"

func newReleaseServer(t *testing.T) *releaseServer {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	r := &releaseServer{key: pub, priv: priv, version: "v0.2.0", installer: []byte(strings.Repeat("installer ", 1000))}
	r.signFor(r.installer)
	r.srv = httptest.NewServer(http.HandlerFunc(r.serve))
	t.Cleanup(r.srv.Close)
	return r
}

// signFor writes SHA256SUMS for these installer bytes and signs it.
func (r *releaseServer) signFor(installer []byte) {
	sum := sha256.Sum256(installer)
	r.sums = []byte(hex.EncodeToString(sum[:]) + "  " + testInstaller + "\n")
	r.sig = ed25519.Sign(r.priv, r.sums)
}

func (r *releaseServer) serve(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.agents = append(r.agents, req.Header.Get("User-Agent"))
	r.asked = append(r.asked, req.URL.Path)
	hold := r.hold
	r.mu.Unlock()
	if r.assets != nil && strings.HasPrefix(req.URL.Path, "/files/") && req.Host != r.assets.Listener.Addr().String() {
		http.Redirect(w, req, r.assets.URL+req.URL.Path, http.StatusFound)
		return
	}
	switch req.URL.Path {
	case "/latest":
		_, _ = fmt.Fprintf(w, `{"tag_name":%q,"name":"Big one","body":"## New\n- things","html_url":"https://example.invalid/r",`+
			`"published_at":"2026-12-02T10:00:00Z","assets":[%s,%s,%s]}`, r.version,
			r.asset(update.InstallerName(update.Clean(r.version)), len(r.installer)), r.asset(update.SumsName, len(r.sums)), r.asset(update.SignatureName, len(r.sig)))
	case "/files/" + update.SumsName:
		_, _ = w.Write(r.sums)
	case "/files/" + update.SignatureName:
		_, _ = w.Write(r.sig)
	case "/files/" + update.InstallerName(update.Clean(r.version)):
		if hold != nil {
			w.Header().Set("Content-Length", fmt.Sprint(len(r.installer)))
			_, _ = w.Write(r.installer[:10])
			w.(http.Flusher).Flush()
			<-hold
			return
		}
		http.ServeContent(w, req, testInstaller, time.Time{}, strings.NewReader(string(r.installer)))
	default:
		http.NotFound(w, req)
	}
}

func (r *releaseServer) asset(name string, size int) string {
	return fmt.Sprintf(`{"name":%q,"browser_download_url":"%s/files/%s","size":%d}`, name, r.srv.URL, name, size)
}

// updatesRig is the updates from the fake server at version 0.1.0, with
// what the core would give them: a data folder, the platform, the Queue.
type updatesRig struct {
	Updates *Updates
	DataDir string
	Plat    c.Platform
	Jobs    *job.JobBoard
}

// updatesCore is the updates from the fake server at version 0.1.0, made
// as the core makes them (UseUpdates).
func updatesCore(t *testing.T, r *releaseServer, change func(cfg *UpdatesConfig)) (*updatesRig, *[]string) {
	t.Helper()
	lib, plat := memlib.New(), platformtest.NewFake()
	k := &updatesRig{DataDir: t.TempDir(), Plat: plat, Jobs: job.NewJobBoard(lib)}
	var busy []string
	cfg := UpdatesConfig{Version: "0.1.0", Quit: func(agreed func()) { agreed() }}
	if r != nil {
		cfg.Source = &update.GitHub{Client: r.srv.Client(), Address: r.srv.URL + "/latest"}
		cfg.Key, cfg.Address, cfg.Client = r.key, r.srv.URL+"/latest", update.Named(r.srv.Client())
	}
	if change != nil {
		change(&cfg)
	}
	cfg.Board, cfg.Store, cfg.Plat, cfg.DataDir, cfg.Sent = k.Jobs, lib, plat, k.DataDir, base.NewSentList(lib, nil)
	cfg.Busy = func() []string { return busy }
	k.Updates = NewUpdates(cfg)
	if err := k.Updates.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(k.Updates.Close)
	return k, &busy
}

// waitDownload waits for the download to reach a state, as long as the
// test may run: the fake server's answers on loopback come when a busy
// machine gets to them, which once took more than five seconds.
func waitDownload(t *testing.T, u *Updates, state string) api.UpdateStatus {
	t.Helper()
	var st api.UpdateStatus
	waitFor(t, func() bool { st = u.Status(); return st.Download.State == state },
		func() string { return fmt.Sprintf("the download is %+v, not %s", u.Status().Download, state) })
	return st
}

func TestWithoutAnAddressUpdatesAreOffAndNothingIsAsked(t *testing.T) {
	t.Parallel()
	k, _ := updatesCore(t, nil, nil)
	if st := k.Updates.Status(); st.On {
		t.Fatal("on without an address")
	}
	if _, err := k.Updates.Check(context.Background(), true); reason(err) != api.ReasonUpdatesOff {
		t.Fatalf("check: %v", err)
	}
	if err := k.Updates.SetEvery(context.Background(), api.UpdateDaily); reason(err) != api.ReasonUpdatesOff {
		t.Fatalf("setting: %v", err)
	}
	var none *Updates
	if st := none.Status(); st.On || st.Every != api.UpdateWhenAsked {
		t.Fatalf("nil status = %+v", st)
	}
}

func TestACheckFindsANewerReleaseAndRecordsTheRequest(t *testing.T) {
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, nil)
	st, err := k.Updates.Check(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if st.Found == nil || st.Found.Version != "0.2.0" || st.Found.Size != int64(len(r.installer)) || st.CheckedMs == 0 {
		t.Fatalf("status = %+v", st)
	}
	sent := k.Updates.Sent(time.Now().Add(-time.Hour))
	if len(sent) != 1 || sent[0].What != api.SentUpdateCheck || sent[0].Got != "0.2.0" || !strings.HasPrefix(sent[0].Host, "127.0.0.1") {
		t.Fatalf("sent = %+v", sent)
	}
	for _, a := range r.agents {
		if a != update.UserAgent {
			t.Fatalf("user agent %q", a)
		}
	}
	r.version = "v0.1.0"
	if st, _ := k.Updates.Check(context.Background(), true); st.Found != nil {
		t.Fatalf("the same version offered: %+v", st.Found)
	}
}

func TestAFailedCheckIsSaidOnlyWhenAsked(t *testing.T) {
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, nil)
	r.srv.Close()
	if st, _ := k.Updates.Check(context.Background(), false); st.Failed != "" {
		t.Fatalf("daily failure shown: %q", st.Failed)
	}
	if st, _ := k.Updates.Check(context.Background(), true); st.Failed != api.UpdateUnreachable {
		t.Fatalf("asked failure = %q", st.Failed)
	}
}

func TestTheSettingTheSkippedVersionAndTheFindAreKept(t *testing.T) {
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, nil)
	ctx := context.Background()
	if err := k.Updates.SetEvery(ctx, "hourly"); err == nil {
		t.Fatal("an unknown setting was taken")
	}
	if err := k.Updates.SetEvery(ctx, api.UpdateDaily); err != nil {
		t.Fatal(err)
	}
	if err := k.Updates.Skip(ctx); err == nil {
		t.Fatal("skipped with nothing found")
	}
	if _, err := k.Updates.Check(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := k.Updates.Skip(ctx); err != nil {
		t.Fatal(err)
	}
	again := NewUpdates(k.Updates.cfg)
	if err := again.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if st := again.Status(); st.Every != api.UpdateDaily || st.Skipped != "0.2.0" || st.Found == nil || st.Found.Version != "0.2.0" {
		t.Fatalf("after a restart: %+v", st)
	}
	if err := again.Unskip(ctx); err != nil || again.Status().Skipped != "" {
		t.Fatalf("unskip: %v", err)
	}
}

func TestADownloadIsCheckedThenInstalledOnlyAfterRestartAndInstall(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	asked := make(chan func(), 2)
	k, busy := updatesCore(t, r, func(cfg *UpdatesConfig) { cfg.Quit = func(agreed func()) { asked <- agreed } })
	u := k.Updates
	if _, err := u.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if err := u.Download(); err != nil {
		t.Fatal(err)
	}
	waitDownload(t, u, api.UpdateReady)
	if _, _, ok := u.AtEnd(); ok {
		t.Fatal("installed without the second agreement")
	}
	*busy = []string{api.JobExport}
	if err := u.Install(); reason(err) != api.ReasonUpdateHeld {
		t.Fatalf("install during an export: %v", err)
	}
	*busy = nil
	if err := u.Install(); err != nil {
		t.Fatal(err)
	}
	agreed := <-asked
	if _, _, ok := u.AtEnd(); ok {
		t.Fatal("installed at a later quit though the owner stayed for a text not saved")
	}
	agreed()
	program, args, ok := u.AtEnd()
	if !ok || filepath.Base(program) != testInstaller || strings.Join(args, " ") != "/S /UPDATE" {
		t.Fatalf("at the end: %q %q %v", program, args, ok)
	}
	if data, err := os.ReadFile(program); err != nil || string(data) != string(r.installer) {
		t.Fatalf("the installer on disk: %v", err)
	}
	sent := u.Sent(time.Now().Add(-time.Hour))
	whats := conv.Map(sent, func(r api.SentRequest) string { return r.What })
	want := []string{api.SentUpdateDownload, api.SentUpdateSignature, api.SentUpdateSignature, api.SentUpdateCheck}
	if !slices.Equal(whats, want) || sent[1].Got != "SHA256SUMS.sig" || sent[2].Got != "SHA256SUMS" {
		t.Fatalf("sent = %+v", sent) // the check, SHA256SUMS and its signature, the installer (board 131)
	}
	for _, a := range r.agents {
		if a != update.UserAgent {
			t.Fatalf("a request said it was %q", a)
		}
	}
	for version, want := range map[string]string{"0.2.0": api.UpdateInstalled, "0.1.0": api.UpdateNotInstall} {
		if _, _, ok := u.AtEnd(); !ok {
			t.Fatal("no update.json written")
		}
		if got := readOutcome(k.DataDir, version); got.State != want || got.From != "0.1.0" || got.To != "0.2.0" {
			t.Fatalf("started at %s: %+v", version, got)
		}
	}
	if got := readOutcome(k.DataDir, "0.2.0"); got.State != "" {
		t.Fatalf("told twice: %+v", got)
	}
}

func TestInstallAtQuitRunsTheInstallerAtAnyQuit(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, nil)
	u := k.Updates
	if err := u.InstallAtQuit(true); err == nil {
		t.Fatal("chosen with nothing ready")
	}
	_, _ = u.Check(context.Background(), true)
	_ = u.Download()
	waitDownload(t, u, api.UpdateReady)
	if err := u.InstallAtQuit(true); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := u.AtEnd(); !ok {
		t.Fatal("not run at the quit")
	}
}

func TestAListNotSignedWithTheKeyFailsAndNothingIsKept(t *testing.T) {
	r := newReleaseServer(t)
	_, other, _ := ed25519.GenerateKey(nil)
	r.sig = ed25519.Sign(other, r.sums)
	k, _ := updatesCore(t, r, nil)
	_, _ = k.Updates.Check(context.Background(), true)
	_ = k.Updates.Download()
	st := waitDownload(t, k.Updates, api.UpdateFailedState)
	if st.Download.Failed != api.UpdateCheckFailed || st.Download.Got != api.UpdateNotSigned {
		t.Fatalf("download = %+v", st.Download)
	}
	for _, p := range r.asked {
		if p == "/files/"+testInstaller {
			t.Fatal("the installer was fetched after the list failed")
		}
	}
}

func TestAnInstallerWithOtherBytesFailsItsCheckAndIsThrownAway(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	r.signFor([]byte("other bytes of the same length....."))
	k, _ := updatesCore(t, r, nil)
	_, _ = k.Updates.Check(context.Background(), true)
	_ = k.Updates.Download()
	st := waitDownload(t, k.Updates, api.UpdateFailedState)
	if st.Download.Failed != api.UpdateCheckFailed || st.Download.Expected == "" || st.Download.Got == "" {
		t.Fatalf("download = %+v", st.Download)
	}
	path := updateFilePath(k.DataDir, testInstaller)
	for _, p := range []string{path, fetch.PartName(path)} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("%s was kept", p)
		}
	}
}

func TestADriveWithoutRoomStopsTheDownload(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, nil)
	k.Plat.(*platformtest.Fake).FreeBytes = 100
	_, _ = k.Updates.Check(context.Background(), true)
	_ = k.Updates.Download()
	st := waitDownload(t, k.Updates, api.UpdateFailedState)
	if st.Download.Failed != api.UpdateNoRoom || st.Download.Need != int64(len(r.installer))*11/10 {
		t.Fatalf("download = %+v", st.Download)
	}
}

func TestPauseKeepsThePartAndStopThrowsItAway(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	r.hold = make(chan struct{})
	k, _ := updatesCore(t, r, nil)
	u := k.Updates
	_, _ = u.Check(context.Background(), true)
	_ = u.Download()
	waitDownload(t, u, api.UpdateDownloading)
	path := updateFilePath(k.DataDir, testInstaller)
	waitFor(t, func() bool { return fetch.PartSize(path) > 0 }, func() string { return "nothing of the installer reached its part" })
	_ = u.Pause()
	close(r.hold)
	waitDownload(t, u, api.UpdatePaused)
	if fetch.PartSize(path) == 0 {
		t.Fatal("the part was not kept")
	}
	if lines, _ := k.Jobs.Status(context.Background()); !onePausedLine(lines, api.JobUpdate) {
		t.Fatalf("the Queue's lines = %+v", lines)
	}
	if err := u.Stop(); err != nil {
		t.Fatal(err)
	}
	if fetch.PartSize(path) != 0 || u.Status().Download.State != "" {
		t.Fatal("Stop kept the part")
	}
}

// A download cut before its end is in the sent list as stopped, whoever cut
// it: the request was made (ADR 0058).
func TestADownloadCutShortIsInTheSentList(t *testing.T) {
	testkit.Windows(t)
	for name, end := range map[string]func(*testing.T, *Updates){
		"paused":       func(t *testing.T, u *Updates) { _ = u.Pause(); waitDownload(t, u, api.UpdatePaused) },
		"stopped":      func(t *testing.T, u *Updates) { _ = u.Stop(); waitDownload(t, u, "") },
		"the app ends": func(_ *testing.T, u *Updates) { u.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			r := newReleaseServer(t)
			r.hold = make(chan struct{})
			defer close(r.hold)
			k, _ := updatesCore(t, r, nil)
			u := k.Updates
			_, _ = u.Check(context.Background(), true)
			_ = u.Download()
			path := updateFilePath(k.DataDir, testInstaller)
			waitFor(t, func() bool { return fetch.PartSize(path) > 0 }, func() string { return "nothing of the installer reached its part" })
			end(t, u)
			sent := u.Sent(time.Now().Add(-time.Hour))
			if len(sent) != 4 || sent[0].What != api.SentUpdateDownload || sent[0].Got != api.SentStopped || sent[0].Host != base.RequestHost(r.srv.URL) {
				t.Fatalf("sent = %+v", sent)
			}
		})
	}
}

// heldSource is a release's source whose small files never come.
type heldSource struct {
	update.Source
	asked chan struct{}
}

func (s heldSource) Get(ctx context.Context, _ string, _ int64) ([]byte, string, error) {
	s.asked <- struct{}{}
	<-ctx.Done()
	return nil, "", ctx.Err()
}

// A pause while the signed list is read is no server out of reach, and the
// installer, never asked for, is not in the sent list.
func TestAPauseWhileTheListIsReadIsStoppedInTheSentList(t *testing.T) {
	r := newReleaseServer(t)
	asked := make(chan struct{}, 1)
	k, _ := updatesCore(t, r, func(cfg *UpdatesConfig) { cfg.Source = heldSource{Source: cfg.Source, asked: asked} })
	u := k.Updates
	if _, err := u.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if err := u.Download(); err != nil {
		t.Fatal(err)
	}
	<-asked
	_ = u.Pause()
	waitDownload(t, u, api.UpdatePaused)
	sent := u.Sent(time.Now().Add(-time.Hour))
	if len(sent) != 2 || sent[0].What != api.SentUpdateSignature || sent[0].Got != api.SentStopped {
		t.Fatalf("sent = %+v", sent)
	}
}

// The code of a failed download says whose fault it was.
func TestAFailedDownloadsCodeNamesTheDiskOrTheServer(t *testing.T) {
	t.Parallel()
	failed := errors.New("failed")
	cases := []struct {
		end  fetch.Ended
		err  error
		want string
	}{
		{fetch.Ended{Outcome: fetch.OutcomeDisk, Asked: true}, failed, api.UpdateFileError},
		{fetch.Ended{Outcome: fetch.OutcomeDisk, Asked: true}, &roomError{}, api.UpdateNoRoom},
		{fetch.Ended{Outcome: fetch.OutcomeBadReply, Asked: true}, failed, api.UpdateBadReply},
		{fetch.Ended{Outcome: fetch.OutcomeUnreachable, Asked: true}, failed, api.UpdateUnreachable},
		{fetch.Ended{Asked: true}, &checkError{}, api.UpdateCheckFailed},
		{fetch.Ended{}, update.ErrBadReply, api.UpdateBadReply}, // the list, before the installer
	}
	for _, tc := range cases {
		if got := downloadFailCode(tc.end, tc.err); got != tc.want {
			t.Errorf("%+v, %v: %q, want %q", tc.end, tc.err, got, tc.want)
		}
	}
}

func TestAPortableCopyOnlyOpensTheReleasePage(t *testing.T) {
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, func(cfg *UpdatesConfig) { cfg.Portable = true })
	_, _ = k.Updates.Check(context.Background(), true)
	if err := k.Updates.Download(); err == nil {
		t.Fatal("a portable copy downloaded")
	}
	if err := k.Updates.OpenReleasePage(); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyAnInstalledCopyHasItsUninstaller(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if InstalledCopy(dir) {
		t.Fatal("installed without an uninstaller")
	}
	if err := os.WriteFile(filepath.Join(dir, uninstallerName), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !InstalledCopy(dir) {
		t.Fatal("not installed with one")
	}
}

func TestTheInstallersResultSaysWhyAnUpdateDidNotGoIn(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pending := `{"from":"0.1.0","to":"0.2.0","notes":"n"}`
	cases := []struct {
		result, running, state, reason string
	}{
		{`{"code":0,"version":"0.2.0","atMs":1}`, "0.2.0", api.UpdateInstalled, ""},
		{`{"code":2,"version":"0.2.0","atMs":1}`, "0.1.0", api.UpdateNotInstall, api.UpdateAppOpen},
		{`{"code":4,"version":"0.2.0","atMs":1}`, "0.1.0", api.UpdateNotInstall, api.UpdateNoFiles},
		{`{"code":3,"version":"0.2.0","atMs":1}`, "0.3.0", api.UpdateNotInstall, api.UpdateNewerThere},
		{"", "0.1.0", api.UpdateNotInstall, ""},
	}
	for _, c := range cases {
		write(updatePendingName, pending)
		if c.result != "" {
			write(installerResultName, c.result)
		}
		got := readOutcome(dir, c.running)
		if got.State != c.state || got.Reason != c.reason {
			t.Errorf("%s at %s: %+v", c.result, c.running, got)
		}
		if _, err := os.Stat(filepath.Join(dir, installerResultName)); err == nil {
			t.Fatal("the installer's result was kept")
		}
	}
	write(installerResultName, `{"code":0,"version":"0.2.0","atMs":1}`)
	if got := readOutcome(dir, "0.2.0"); got.State != "" {
		t.Fatalf("an installer the owner ran was taken for an update: %+v", got)
	}
}

func TestAnInstallWaitsForACopyOfTheLibraryAndMetadataFiles(t *testing.T) {
	t.Parallel()
	k, _ := updatesCore(t, nil, nil)
	for _, kind := range []string{api.JobCopy, api.JobMetadata} {
		line := k.Jobs.Line(kind, "")
		line.Start(0)
		if got := k.Jobs.Running(UpdateHoldKinds...); len(got) != 1 || got[0] != kind {
			t.Fatalf("while a %s runs: holds %v", kind, got)
		}
		line.End(nil)
	}
}

func TestTwoRequestsRecordedTogetherAreBothInTheSentList(t *testing.T) {
	r := newReleaseServer(t)
	k, _ := updatesCore(t, r, nil)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			k.Updates.recordSent(api.SentUpdateCheck, r.srv.URL, "", fmt.Sprint(i))
		}()
	}
	wg.Wait()
	if sent := k.Updates.Sent(time.Now().Add(-time.Hour)); len(sent) != 20 {
		t.Fatalf("%d of 20 requests in the sent list", len(sent))
	}
}

func TestCloseWaitsForTheDownloadAndStartsNoOther(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	r.hold = make(chan struct{})
	defer close(r.hold)
	k, _ := updatesCore(t, r, nil)
	u := k.Updates
	_, _ = u.Check(context.Background(), true)
	_ = u.Download()
	waitDownload(t, u, api.UpdateDownloading)
	u.Close()
	if u.work.Do(func(context.Context) {}) {
		t.Fatal("the updates' work runs after Close")
	}
	_ = u.Stop()
	if err := u.Download(); err != nil || u.Status().Download.State == api.UpdateChecking {
		t.Fatalf("a download started after Close: %v %+v", err, u.Status().Download)
	}
}

// readyUpdate is updates with the release downloaded and checked.
func readyUpdate(t *testing.T) (*Updates, *[]string) {
	t.Helper()
	r := newReleaseServer(t)
	k, busy := updatesCore(t, r, nil)
	u := k.Updates
	_, _ = u.Check(context.Background(), true)
	_ = u.Download()
	waitDownload(t, u, api.UpdateReady)
	return u, busy
}

func TestInstallAtQuitWaitsForWorkRunningAsTheAppEnds(t *testing.T) {
	testkit.Windows(t)
	u, busy := readyUpdate(t)
	if err := u.InstallAtQuit(true); err != nil {
		t.Fatal(err)
	}
	*busy = []string{api.JobMetadata}
	u.Ending()
	*busy = nil // the parts stopped: the work no longer runs
	if _, _, ok := u.AtEnd(); ok {
		t.Fatal("installed at a quit that cut metadata files short")
	}
	u.Ending()
	if _, _, ok := u.AtEnd(); !ok {
		t.Fatal("not installed at a quit with nothing running")
	}
}

func TestAnInstallerChangedAfterItsCheckIsNotRun(t *testing.T) {
	testkit.Windows(t)
	u, _ := readyUpdate(t)
	if err := u.InstallAtQuit(true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.ready, []byte("another program"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := u.AtEnd(); ok {
		t.Fatal("ran an installer that no longer has its signed SHA-256")
	}
}

// A request answered by another host after a redirect names it in the sent
// list (board 131, D5): SHA256SUMS, its signature and the installer from
// the assets' host; the check, not redirected, names none.
func TestTheSentListNamesTheHostThatAnswered(t *testing.T) {
	testkit.Windows(t)
	r := newReleaseServer(t)
	r.assets = httptest.NewServer(http.HandlerFunc(r.serve))
	t.Cleanup(r.assets.Close)
	k, _ := updatesCore(t, r, nil)
	u := k.Updates
	if _, err := u.Check(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if err := u.Download(); err != nil {
		t.Fatal(err)
	}
	waitDownload(t, u, api.UpdateReady)
	assets := base.RequestHost(r.assets.URL)
	sent := u.Sent(time.Now().Add(-time.Hour))
	vias := conv.Map(sent, func(r api.SentRequest) string { return r.Via })
	if want := []string{assets, assets, assets, ""}; !slices.Equal(vias, want) {
		t.Fatalf("answered by %q, want %q: %+v", vias, want, sent)
	}
	if sent[0].Host != base.RequestHost(r.srv.URL) {
		t.Errorf("the installer's request names %q, not the host asked", sent[0].Host)
	}
}

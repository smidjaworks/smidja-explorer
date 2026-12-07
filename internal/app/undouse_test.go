package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/undo"
	"reflib/internal/audit"

	c "reflib/internal/contracts"
)

// newUndo is the undo's service over the core's undo, as the shell makes it.
func newUndo(core *Core) *undo.UndoService { return undo.NewUndoService(core.Undoing) }

func TestTheFileLogsLevelIsStoredAndToldAtOnce(t *testing.T) {
	core, _, _ := newCore(t)
	var told []audit.ReadLevel
	core.UseFileLog(audit.NewLog(t.TempDir()), func(l audit.ReadLevel) { told = append(told, l) }, nil)
	s := NewSettingsService(core)
	got, err := s.get()
	if err != nil || got.FileLog != api.FileLogOff {
		t.Fatalf("a new library: %q, %v", got.FileLog, err)
	}
	got.FileLog = api.FileLogEvery
	must(t, s.Set(got))
	if got, _ = s.get(); got.FileLog != api.FileLogEvery {
		t.Errorf("stored: %q", got.FileLog)
	}
	got.FileLog = "loud"
	must(t, s.Set(got))
	if got, _ = s.get(); got.FileLog != api.FileLogOff {
		t.Errorf("a level the settings do not offer: %q", got.FileLog)
	}
	if len(told) != 2 || told[0] != audit.ReadsEvery || told[1] != audit.ReadsOff {
		t.Errorf("the gateway was told %v", told)
	}
}

func TestShowTheFileLogSelectsTheNewestFile(t *testing.T) {
	core, plat, _ := newCore(t)
	core.DataDir = t.TempDir()
	logs := datafolder.LogDir(core.DataDir)
	core.UseFileLog(audit.NewLog(logs), nil, nil)
	svc := undo.NewFileLogService(core.Undoing)
	must(t, svc.Reveal())
	must(t, os.MkdirAll(logs, 0o755))
	must(t, svc.Reveal())
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte("{}\n"), 0o644))
	must(t, svc.Reveal())
	want := []string{core.DataDir, logs, filepath.Join(logs, audit.FileName)}
	if len(plat.Revealed) != 3 || plat.Revealed[0] != want[0] || plat.Revealed[1] != want[1] || plat.Revealed[2] != want[2] {
		t.Errorf("revealed %v, want %v", plat.Revealed, want)
	}
	info, err := svc.Info()
	if err != nil || !info.Exists || info.Size != 3 || info.Older != 0 || info.MaxBytes != 100<<20 || !info.Writable {
		t.Errorf("info: %+v, %v", info, err)
	}
}

func TestAChangeTheFileLogRefusedSaysSo(t *testing.T) {
	err := renameError(c.ErrAuditUnwritten, "a.png")
	if reason(err) != api.ReasonAuditUnwritten {
		t.Errorf("rename: %v", err)
	}
	if reason(trashError(c.ErrAuditUnwritten)) != api.ReasonAuditUnwritten {
		t.Error("trash")
	}
	if reason(withDetail(api.APIFileSystem, api.ReasonCopyFailed, "x", c.ErrAuditUnwritten)) != api.ReasonAuditUnwritten {
		t.Error("with detail")
	}
}

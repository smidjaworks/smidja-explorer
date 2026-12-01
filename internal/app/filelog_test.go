package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/audit"

	c "reflib/internal/contracts"
)

func TestTheFileLogsLevelIsStoredAndToldAtOnce(t *testing.T) {
	core, _, _ := newCore(t)
	var told []audit.ReadLevel
	core.UseFileLog(audit.NewLog(t.TempDir()), func(l audit.ReadLevel) { told = append(told, l) }, nil)
	s := NewSettingsService(core)
	got, err := s.Get()
	if err != nil || got.FileLog != api.FileLogOff {
		t.Fatalf("a new library: %q, %v", got.FileLog, err)
	}
	got.FileLog = api.FileLogEvery
	must(t, s.Set(got))
	if got, _ = s.Get(); got.FileLog != api.FileLogEvery {
		t.Errorf("stored: %q", got.FileLog)
	}
	got.FileLog = "loud"
	must(t, s.Set(got))
	if got, _ = s.Get(); got.FileLog != api.FileLogOff {
		t.Errorf("a level the settings do not offer: %q", got.FileLog)
	}
	if len(told) != 2 || told[0] != audit.ReadsEvery || told[1] != audit.ReadsOff {
		t.Errorf("the gateway was told %v", told)
	}
}

func TestShowTheFileLogSelectsTheNewestFile(t *testing.T) {
	core, plat, _ := newCore(t)
	core.DataDir = t.TempDir()
	logs := LogDir(core.DataDir)
	core.UseFileLog(audit.NewLog(logs), nil, nil)
	svc := NewFileLogService(core)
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

func TestTheFileLogsEntriesAndADaysSummary(t *testing.T) {
	core, _, _ := newCore(t)
	logs := t.TempDir()
	lg := audit.NewLog(logs)
	core.UseFileLog(lg, nil, nil)
	svc := NewFileLogService(core)
	if page, err := svc.Entries(api.FileLogQuery{}); err != nil || len(page.Entries) != 0 || page.Next != 0 {
		t.Fatalf("no log yet: %+v, %v", page, err)
	}
	now := time.Now()
	text := fmt.Sprintf(`{"t":%d,"seq":1,"phase":"begin","op":"mkdir","path":"C:\\x","by":"ui.new-folder","action":"a1"}
{"t":%d,"seq":2,"phase":"end","op":"mkdir","path":"C:\\x","by":"ui.new-folder","action":"a1","result":"ok","ms":3,"begin":1}
{"t":%d,"seq":3,"op":"step","by":"ui.new-folder","action":"a1","step":9}
{"t":%d,"seq":4,"phase":"begin","op":"trash","paths":["C:\\y"],"by":"ui.delete","action":"a2"}
`, now.UnixMilli(), now.UnixMilli()+3, now.UnixMilli()+4, now.UnixMilli()+5)
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(text), 0o644))
	page, err := svc.Entries(api.FileLogQuery{Limit: 1})
	must(t, err)
	if len(page.Entries) != 1 || page.Next != 4 {
		t.Fatalf("the first page: %+v", page)
	}
	if e := page.Entries[0]; e.Kind != api.FileLogChange || e.Result != api.FileLogUnfinished || e.Ms != -1 || e.Paths[0] != `C:\y` {
		t.Errorf("the trash: %+v", e)
	}
	page, err = svc.Entries(api.FileLogQuery{Before: page.Next, Step: 9})
	must(t, err)
	if len(page.Entries) != 1 || page.Entries[0].Ms != 3 || page.Entries[0].EndT != now.UnixMilli()+3 || page.Next != 0 {
		t.Errorf("the step's change: %+v", page)
	}
	sum, err := svc.Summary(now.UnixMilli())
	must(t, err)
	if sum.Ops["mkdir"] != 1 || sum.Ops["trash"] != 1 || sum.Results["ok"] != 1 || sum.Results[api.FileLogUnfinished] != 1 {
		t.Errorf("the day: %+v", sum)
	}
	if sum.From > now.UnixMilli() || sum.To <= now.UnixMilli() {
		t.Errorf("the day's bounds: %d to %d", sum.From, sum.To)
	}
}

// The codes the file log's reader makes are the ones the API names.
func TestTheFileLogsCodesMatch(t *testing.T) {
	if audit.KindChange != api.FileLogChange || audit.KindRead != api.FileLogRead || audit.Unfinished != api.FileLogUnfinished {
		t.Error("the kinds or results differ")
	}
}

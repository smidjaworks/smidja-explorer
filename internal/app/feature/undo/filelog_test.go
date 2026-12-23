package undo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/audit"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func TestTheFileLogsEntriesAndADaysSummary(t *testing.T) {
	t.Parallel()
	u, _, _ := newUndoing(t)
	logs := t.TempDir()
	lg := audit.NewLog(logs)
	u.UseFileLog(lg, nil, nil)
	svc := NewFileLogService(u)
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
	if e := page.Entries[0]; e.Kind != api.FileLogChange || e.Result != api.FileLogUnfinished || e.TookMs != -1 || e.Paths[0] != `C:\y` {
		t.Errorf("the trash: %+v", e)
	}
	page, err = svc.Entries(api.FileLogQuery{Before: page.Next, Step: 9})
	must(t, err)
	if len(page.Entries) != 1 || page.Entries[0].TookMs != 3 || page.Entries[0].EndMs != now.UnixMilli()+3 || page.Next != 0 {
		t.Errorf("the step's change: %+v", page)
	}
	sum, err := svc.Summary(now.UnixMilli(), now.UnixMilli())
	must(t, err)
	if sum.Ops["mkdir"] != 1 || sum.Ops["trash"] != 1 || sum.Results["ok"] != 1 || sum.Results[api.FileLogUnfinished] != 1 {
		t.Errorf("the day: %+v", sum)
	}
	if sum.From > now.UnixMilli() || sum.To <= now.UnixMilli() {
		t.Errorf("the day's bounds: %d to %d", sum.From, sum.To)
	}
}

// mkdirLines are n changes that made a folder, done, the first at t and
// one an hour after the other, numbered from seq.
func mkdirLines(t time.Time, seq, n int) string {
	var b strings.Builder
	for i := range n {
		ms := t.Add(time.Duration(i) * time.Hour).UnixMilli()
		fmt.Fprintf(&b, `{"t":%d,"seq":%d,"phase":"begin","op":"mkdir","path":"d%d","by":"ui.new-folder","action":"a%d"}
{"t":%d,"seq":%d,"phase":"end","op":"mkdir","path":"d%d","by":"ui.new-folder","action":"a%d","result":"ok","ms":1,"begin":%d}
`, ms, seq+2*i, i, seq+i, ms+1, seq+2*i+1, i, seq+i, seq+2*i)
	}
	return b.String()
}

func TestTheFileLogsSummaryOfARangeOfDaysReadsTheOlderFiles(t *testing.T) {
	t.Parallel()
	u, _, _ := newUndoing(t)
	logs := t.TempDir()
	u.UseFileLog(audit.NewLog(logs), nil, nil)
	svc := NewFileLogService(u)
	today, _ := dayOf(time.Now())
	twoAgo, threeAgo := today.AddDate(0, 0, -2), today.AddDate(0, 0, -3)
	older := mkdirLines(threeAgo.Add(20*time.Hour), 1, 3) + mkdirLines(twoAgo.Add(time.Hour), 7, 2)
	must(t, os.WriteFile(filepath.Join(logs, "files.1.jsonl"), []byte(older), 0o644))
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(mkdirLines(today.Add(time.Hour), 11, 4)), 0o644))
	noon := func(day time.Time) int64 { return day.Add(12 * time.Hour).UnixMilli() }

	for _, tc := range []struct {
		name     string
		from, to int64
		want     int
		start    time.Time
	}{
		{"today", noon(today), noon(today), 4, today},
		{"two days ago to today", noon(twoAgo), noon(today), 6, twoAgo},
		{"the other way round", noon(today), noon(twoAgo), 6, twoAgo},
		{"three days ago alone", noon(threeAgo), noon(threeAgo), 3, threeAgo},
		{"all the log keeps", 0, 0, 9, time.Time{}},
	} {
		sum, err := svc.Summary(tc.from, tc.to)
		must(t, err)
		if sum.Ops["mkdir"] != tc.want || sum.Results["ok"] != tc.want {
			t.Errorf("%s: %+v, want %d", tc.name, sum, tc.want)
		}
		if sum.From != base.Ms(tc.start) {
			t.Errorf("%s: from %d, want %d", tc.name, sum.From, base.Ms(tc.start))
		}
	}
	if sum, _ := svc.Summary(noon(twoAgo), noon(today)); sum.To != today.AddDate(0, 0, 1).UnixMilli() {
		t.Errorf("the range ends at %d, want the midnight after today", sum.To)
	}
}

// The codes the file log's reader makes are the ones the API names.
func TestTheFileLogsCodesMatch(t *testing.T) {
	t.Parallel()
	if audit.KindChange != api.FileLogChange || audit.KindRead != api.FileLogRead || audit.Unfinished != api.FileLogUnfinished {
		t.Error("the kinds or results differ")
	}
}

// Show the file in Explorer (board 62): where a done move put the file,
// the source of one that failed, the folder of a file sent to the recycle
// bin, the folder of a file gone since; an entry not in the log is not found.
func TestShowTheFileOfAnEntry(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	u, plat, root := newUndoing(t)
	logs := t.TempDir()
	u.UseFileLog(audit.NewLog(logs), nil, nil)
	svc := NewFileLogService(u)
	at := func(name string) string { return filepath.Join(root, name) }
	line := func(seq int, phase, op, fields, result string) string {
		s := fmt.Sprintf(`{"t":1,"seq":%d,"phase":%q,"op":%q,%s,"by":"ui.rename","action":"a%d"`, seq, phase, op, fields, seq)
		if phase == "end" {
			s += fmt.Sprintf(`,"result":%q,"begin":%d`, result, seq-1)
		}
		return s + "}\n"
	}
	jsonPath := func(p string) string { return strings.ReplaceAll(p, "\\", "\\\\") }
	moved := fmt.Sprintf(`"from":"%s","to":"%s"`, jsonPath(at("gone.png")), jsonPath(at("a.png")))
	failed := fmt.Sprintf(`"from":"%s","to":"%s"`, jsonPath(at("b.tif")), jsonPath(at("x.tif")))
	trashed := fmt.Sprintf(`"paths":["%s"]`, jsonPath(at(`sub\gone.jpg`)))
	text := line(1, "begin", "move", moved, "") + line(2, "end", "move", moved, "ok") +
		line(3, "begin", "move", failed, "") + line(4, "end", "move", failed, "failed") +
		line(5, "begin", "trash", trashed, "") + line(6, "end", "trash", trashed, "ok") +
		line(7, "begin", "rename", fmt.Sprintf(`"from":"%s","to":"%s"`, jsonPath(at("old.png")), jsonPath(at("new.png"))), "")
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(text), 0o644))
	for _, seq := range []int64{1, 3, 5, 7} {
		must(t, svc.RevealEntry(seq))
	}
	want := []string{at("a.png"), at("b.tif"), at("sub"), root}
	if fmt.Sprint(plat.Revealed) != fmt.Sprint(want) {
		t.Errorf("revealed %v, want %v", plat.Revealed, want)
	}
	if err := svc.RevealEntry(2); code(err) != api.APINotFound {
		t.Errorf("an end line's seq: %v", err)
	}
}

// An unfinished change of this run still runs; one of a run before, the
// app stopped during it. The reading is told file by file.
func TestAnUnfinishedChangeOfThisRunStillRuns(t *testing.T) {
	t.Parallel()
	u, _, _ := newUndoing(t)
	logs := t.TempDir()
	var told []api.FileLogReading
	u.UseFileLog(audit.NewLog(logs), nil, func(name string, data any) {
		if r, ok := data.(api.FileLogReading); ok && name == api.EvFileLogReading {
			told = append(told, r)
		}
	})
	svc := NewFileLogService(u)
	now := u.Run.NewAction()
	text := fmt.Sprintf(`{"t":1,"seq":1,"phase":"begin","op":"mkdir","path":"x","by":"ui.new-folder","action":"a1-1"}
{"t":2,"seq":2,"phase":"begin","op":"mkdir","path":"y","by":"ui.new-folder","action":%q}
`, now)
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(text), 0o644))
	page, err := svc.Entries(api.FileLogQuery{Kind: api.FileLogChange, Result: []string{api.FileLogUnfinished}})
	must(t, err)
	if len(page.Entries) != 2 || !page.Entries[0].Running || page.Entries[1].Running {
		t.Errorf("the unfinished changes: %+v", page.Entries)
	}
	if len(told) == 0 || told[0] != (api.FileLogReading{Read: 1, Of: 1}) || told[len(told)-1].Read > 1 {
		t.Errorf("the reading told %v", told)
	}
}

// Two runs of the app wrote the log: the change the earlier one left
// unfinished is one the app stopped during, the same change of this run
// still runs. Each run knows only its own actions.
func TestAnUnfinishedChangeOfAnEarlierRunIsNotRunning(t *testing.T) {
	t.Parallel()
	u, _, _ := newUndoing(t)
	logs := t.TempDir()
	u.UseFileLog(audit.NewLog(logs), nil, nil)
	earlier := c.NewRun(time.Now().Add(-time.Hour))
	before, now := earlier.NewAction(), u.Run.NewAction()
	text := fmt.Sprintf(`{"t":1,"seq":1,"phase":"begin","op":"mkdir","path":"x","by":"ui.new-folder","action":%q}
{"t":2,"seq":2,"phase":"begin","op":"mkdir","path":"y","by":"ui.new-folder","action":%q}
`, before, now)
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(text), 0o644))
	page, err := NewFileLogService(u).Entries(api.FileLogQuery{Kind: api.FileLogChange, Result: []string{api.FileLogUnfinished}})
	must(t, err)
	if len(page.Entries) != 2 {
		t.Fatalf("the unfinished changes: %+v", page.Entries)
	}
	for _, e := range page.Entries {
		if want := e.Action == now; e.Running != want {
			t.Errorf("the change of action %s: running %v, want %v", e.Action, e.Running, want)
		}
	}
	if !earlier.ThisRun(before) || earlier.ThisRun(now) {
		t.Error("the earlier run does not know its own action from this run's")
	}
}

// A change seen outside the app reads as its own kind, with how it was
// seen and the size before, counted apart in the summary; FileOf finds
// the library's file at its path.
func TestTheFileLogsChangesSeenOutside(t *testing.T) {
	t.Parallel()
	u, _, root := newUndoing(t)
	lg := audit.NewLog(t.TempDir())
	t.Cleanup(func() { _ = lg.Close() })
	u.UseFileLog(lg, nil, nil)
	svc := NewFileLogService(u)
	_, err := u.Scan.ScanDir(tctx, root)
	must(t, err)
	watch := c.WithActor(tctx, c.Actor{By: c.ByWatch, Action: "w1"})
	lg.Outside(watch, []c.Seen{{Op: c.SeenChanged, Path: filepath.Join(root, "a.png"), Size: 9, Was: 4}})
	lg.Outside(watch, []c.Seen{{Op: c.SeenGone, Path: filepath.Join(root, "gone.png")}})
	page, err := svc.Entries(api.FileLogQuery{Kind: api.FileLogOutside})
	must(t, err)
	if len(page.Entries) != 2 {
		t.Fatalf("entries %+v", page.Entries)
	}
	changed := page.Entries[1]
	if changed.Kind != api.FileLogOutside || changed.By != c.ByOutside || changed.Seen != c.SeenByWatch || changed.Was != 4 || changed.TookMs != -1 {
		t.Errorf("the change: %+v", changed)
	}
	if page, _ := svc.Entries(api.FileLogQuery{Kind: api.FileLogChange}); len(page.Entries) != 0 {
		t.Errorf("every change of the app's has the outside ones: %+v", page.Entries)
	}
	now := time.Now().UnixMilli()
	sum, err := svc.Summary(now, now)
	must(t, err)
	if sum.Outside[c.SeenChanged] != 1 || sum.Outside[c.SeenGone] != 1 || len(sum.Results) != 0 {
		t.Errorf("the summary: %+v", sum)
	}
	if id, err := svc.FileOf(changed.Seq); err != nil || id == 0 {
		t.Errorf("the file of a change: %d, %v", id, err)
	}
	if id, err := svc.FileOf(page.Entries[0].Seq); err != nil || id != 0 {
		t.Errorf("the file of a gone one: %d, %v", id, err)
	}
}

// hideSub marks the folder sub NSFW and hides it, with the rows of the
// folder's files.
func hideSub(t *testing.T, u *Undoing, root string) c.Dir {
	t.Helper()
	sub := filepath.Join(root, "sub")
	d, err := u.Lib.EnsureDir(tctx, sub)
	must(t, err)
	must(t, u.Lib.UpsertScan(tctx, sub, []c.ScanEntry{{Name: "c.jpg", Kind: c.KindImage, Size: 1}}))
	must(t, u.Lib.SetDirsNsfw(tctx, 0, []c.DirID{d.ID}, true))
	u.ShowNsfw(false)
	return d
}

// The log keeps the line of what is hidden, so that something was done is
// told, and leaves every path out of it; found by a path, it is not there.
func TestTheLogNamesNothingHidden(t *testing.T) {
	t.Parallel()
	u, _, root := newUndoing(t)
	logs := t.TempDir()
	u.UseFileLog(audit.NewLog(logs), nil, nil)
	hideSub(t, u, root)
	at := time.Now().UnixMilli()
	line := func(seq int, from, to string) string {
		return fmt.Sprintf(`{"t":%d,"seq":%d,"phase":"begin","op":"rename","from":%q,"to":%q,"by":"ui.rename","action":"a%d"}`+"\n", at, seq, from, to, seq)
	}
	text := line(1, filepath.Join(root, "x.png"), filepath.Join(root, "a.png")) +
		line(2, filepath.Join(root, "sub", "old.jpg"), filepath.Join(root, "sub", "c.jpg"))
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(text), 0o644))
	svc := NewFileLogService(u)
	page, err := svc.Entries(api.FileLogQuery{})
	must(t, err)
	if len(page.Entries) != 2 {
		t.Fatalf("%d lines, want both", len(page.Entries))
	}
	for _, e := range page.Entries {
		named := e.From != "" || e.To != ""
		if named != (e.Seq == 1) {
			t.Errorf("line %d: from %q to %q", e.Seq, e.From, e.To)
		}
	}
}

func TestTheHistoryNamesNothingHidden(t *testing.T) {
	t.Parallel()
	u, _, root := newUndoing(t)
	d := hideSub(t, u, root)
	for _, st := range []c.Step{
		{Action: "files.rename", Args: map[string]string{"name": "c.jpg", "newName": "d.jpg", "path": filepath.Join(d.Path, "c.jpg")}},
		{Action: "files.rename", Args: map[string]string{"name": "a.png", "newName": "b.png", "path": filepath.Join(root, "a.png")}},
	} {
		out := u.StepOut(tctx, st)
		hidden := st.Args["name"] == "c.jpg"
		if (out.Args["name"] == "") != hidden || (out.Args["newName"] == "") != hidden || (out.Args["path"] == "") != hidden {
			t.Errorf("the step of %s: %v", st.Args["name"], out.Args)
		}
	}
}

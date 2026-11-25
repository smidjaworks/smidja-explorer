package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSummarise(t *testing.T) {
	var ds []time.Duration
	for i := 100; i >= 1; i-- {
		ds = append(ds, time.Duration(i)*time.Millisecond)
	}
	got := summarise(ds)
	if got.N != 100 || got.P50 != 51*time.Millisecond || got.P95 != 96*time.Millisecond || got.Max != 100*time.Millisecond {
		t.Errorf("summarise = %+v", got)
	}
	if summarise(nil) != (Times{}) {
		t.Error("no durations should summarise to nothing")
	}
}

func TestVerdicts(t *testing.T) {
	r := newReport()
	r.within("fast", "1 s", 0.5, 1, "0.5 s", "")
	r.atLeast("many", "100/s", 120, 100, "120/s", "")
	r.add(Row{Measure: "window", Verdict: NotMeasured})
	if !r.Passed() {
		t.Fatal("a report with no failed row did not pass")
	}
	r.within("slow", "1 s", 1.5, 1, "1.5 s", "a note")
	if r.Passed() || r.Rows[3].Verdict != Fail {
		t.Fatal("a row over its limit did not fail the report")
	}
	var out bytes.Buffer
	r.Print(&out)
	if !strings.Contains(out.String(), "FAIL") || !strings.Contains(out.String(), "- slow: a note") {
		t.Errorf("the table is missing its verdict or note:\n%s", out.String())
	}
	path := filepath.Join(t.TempDir(), "r.json")
	if err := r.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var back Report
	if err := json.Unmarshal(data, &back); err != nil || len(back.Rows) != 4 {
		t.Errorf("the JSON did not read back: %v, %d rows", err, len(back.Rows))
	}
}

func TestParseNeedsBothFolders(t *testing.T) {
	if _, err := parse([]string{"-lib", "x"}); err == nil {
		t.Error("a run without -data was accepted")
	}
	o, err := parse([]string{"-lib", "x", "-data", "y"})
	if err != nil || !filepath.IsAbs(o.lib) || o.kills != 2 {
		t.Errorf("parse = %+v, %v", o, err)
	}
}

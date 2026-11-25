package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
)

// Verdicts of a row.
const (
	Pass        = "pass"
	Fail        = "fail"
	Info        = "info"         // no target: a number to keep
	NotMeasured = "not measured" // needs what a headless run does not have
)

// Row is one line of the table: a target of the plan and what was measured.
type Row struct {
	Measure  string `json:"measure"`
	Target   string `json:"target"`
	Measured string `json:"measured"`
	Verdict  string `json:"verdict"`
	Note     string `json:"note,omitempty"`
}

// Report is what a run writes to its JSON file.
type Report struct {
	Date      string         `json:"date"`
	Library   string         `json:"library"`
	DataDir   string         `json:"dataDir"`
	Files     int            `json:"files"`
	Images    int            `json:"images"`
	Folders   int            `json:"folders"`
	CPUs      int            `json:"cpus"`
	Seconds   float64        `json:"seconds"`
	Rows      []Row          `json:"rows"`
	Kills     []Kill         `json:"kills"`
	Numbers   map[string]any `json:"numbers"`
	startedAt time.Time
}

func newReport() *Report {
	return &Report{Numbers: map[string]any{}, startedAt: time.Now(), Date: time.Now().Format(time.RFC3339)}
}

// add appends a row.
func (r *Report) add(row Row) { r.Rows = append(r.Rows, row) }

// within adds a row whose verdict is whether got is at most limit.
func (r *Report) within(measure, target string, got, limit float64, measured, note string) {
	verdict := Pass
	if got > limit {
		verdict = Fail
	}
	r.add(Row{Measure: measure, Target: target, Measured: measured, Verdict: verdict, Note: note})
}

// atLeast adds a row whose verdict is whether got is at least floor.
func (r *Report) atLeast(measure, target string, got, floor float64, measured, note string) {
	verdict := Pass
	if got < floor {
		verdict = Fail
	}
	r.add(Row{Measure: measure, Target: target, Measured: measured, Verdict: verdict, Note: note})
}

// keep records a number for the JSON file.
func (r *Report) keep(name string, v any) { r.Numbers[name] = v }

// Passed says whether no row failed.
func (r *Report) Passed() bool {
	return !slices.ContainsFunc(r.Rows, func(row Row) bool { return row.Verdict == Fail })
}

// Print writes the table.
func (r *Report) Print(w io.Writer) {
	fmt.Fprintf(w, "\nMeasured targets: %d files (%d images) in %d folders, %d processors, %s\n\n",
		r.Files, r.Images, r.Folders, r.CPUs, r.Date)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Measure\tTarget\tMeasured\tVerdict")
	fmt.Fprintln(tw, "-------\t------\t--------\t-------")
	for _, row := range r.Rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", row.Measure, row.Target, row.Measured, strings.ToUpper(row.Verdict))
	}
	_ = tw.Flush()
	for _, row := range r.Rows {
		if row.Note != "" {
			fmt.Fprintf(w, "- %s: %s\n", row.Measure, row.Note)
		}
	}
}

// Save writes the JSON file.
func (r *Report) Save(path string) error {
	r.Seconds = time.Since(r.startedAt).Seconds()
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// Times summarises a set of durations.
type Times struct {
	N             int
	P50, P95, Max time.Duration
}

func summarise(ds []time.Duration) Times {
	if len(ds) == 0 {
		return Times{}
	}
	s := slices.Clone(ds)
	slices.Sort(s)
	at := func(q float64) time.Duration { return s[min(int(q*float64(len(s))), len(s)-1)] }
	return Times{N: len(s), P50: at(0.5), P95: at(0.95), Max: s[len(s)-1]}
}

func (t Times) String() string {
	return fmt.Sprintf("p50 %s, p95 %s, max %s (n=%d)", ms(t.P50), ms(t.P95), ms(t.Max), t.N)
}

// ms writes a duration in milliseconds, or seconds above ten of them.
func ms(d time.Duration) string {
	if d >= 10*time.Second {
		return fmt.Sprintf("%.1f s", d.Seconds())
	}
	return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
}

// mb writes bytes in megabytes.
func mb(n int64) string { return fmt.Sprintf("%.0f MB", float64(n)/(1<<20)) }

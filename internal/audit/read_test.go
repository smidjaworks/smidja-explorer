package audit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// history writes n folders made by two actors, each action closed by its
// step, over a log small enough to rotate several times.
func history(t *testing.T, r *rig, n int) {
	t.Helper()
	r.log.limit = 4000
	for i := range n {
		a := c.Actor{By: "ui.newfolder", Action: fmt.Sprintf("a%d", i)}
		if i%3 == 0 {
			a = c.Actor{By: "job.transfer", Action: fmt.Sprintf("a%d", i), Job: "transfer"}
		}
		ac := c.WithActor(context.Background(), a)
		testkit.Must(t, r.files.MakeDir(ac, r.at(fmt.Sprintf("d%03d", i))))
		testkit.Must(t, r.log.Step(ac, int64(100+i)))
		r.clock.add(time.Minute)
	}
}

// all reads every page of q.
func all(t *testing.T, lg *Log, q Query) []Entry {
	t.Helper()
	var out []Entry
	for {
		page, err := lg.Entries(q)
		testkit.Must(t, err)
		out = append(out, page.Entries...)
		if page.Next == 0 {
			return out
		}
		q.Before = page.Next
	}
}

func TestEntriesJoinBeginAndEndAcrossRotations(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	history(t, r, 40)
	if _, err := os.Stat(filepath.Join(r.dir, nameOf(3))); err != nil {
		t.Fatalf("the log did not rotate enough: %v", err)
	}
	got := all(t, r.log, Query{Limit: 7})
	if len(got) != 40 {
		t.Fatalf("%d entries, want 40", len(got))
	}
	for i, e := range got {
		want := 39 - i
		if e.Kind != KindChange || e.Op != "mkdir" || e.Result != "ok" || e.EndT < e.T || e.Ms == nil {
			t.Errorf("entry %d: %+v", i, e)
		}
		if e.Path != r.at(fmt.Sprintf("d%03d", want)) || e.Step != int64(100+want) || e.Root != 3 {
			t.Errorf("entry %d names %q, step %d", i, e.Path, e.Step)
		}
		if i > 0 && e.Seq >= got[i-1].Seq {
			t.Errorf("not newest first at %d", i)
		}
	}
}

func TestEntriesFilter(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	start := r.clock.now()
	history(t, r, 30)
	r.put(t, "a.png", "a")
	r.put(t, "b.png", "b")
	_ = r.files.Rename(ctx, r.at("a.png"), r.at("b.png"))
	cases := []struct {
		name string
		q    Query
		want int
	}{
		{"by", Query{By: []string{"job.transfer"}}, 10},
		{"job", Query{Job: "transfer"}, 10},
		{"step", Query{Step: 107}, 1},
		{"op", Query{Op: []string{"rename"}}, 1},
		{"result", Query{Result: []string{"refused"}}, 1},
		{"any of the results", Query{Result: []string{"refused", "ok"}}, 35},
		{"any of the ops", Query{Op: []string{"rename", "mkdir"}}, 31},
		{"any of the callers", Query{By: []string{"job.transfer", "ui.newfolder"}}, 30},
		{"changes", Query{Kind: KindChange}, 35},
		{"reads", Query{Kind: KindRead}, 0},
		{"path, any case", Query{Path: "D01"}, 10},
		{"days", Query{From: start.Add(10 * time.Minute), To: start.Add(20 * time.Minute)}, 10},
		{"before", Query{Before: 5}, 1},
	}
	for _, tc := range cases {
		if got := all(t, r.log, tc.q); len(got) != tc.want {
			t.Errorf("%s: %d entries, want %d", tc.name, len(got), tc.want)
		}
	}
	if e := all(t, r.log, Query{Op: []string{"rename"}})[0]; e.Err != "name_taken" || e.From != r.at("a.png") {
		t.Errorf("the refused rename: %+v", e)
	}
}

func TestAPartialLastLineAndAnUnfinishedChange(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	testkit.Must(t, r.files.MakeDir(ctx, r.at("x")))
	f, err := os.OpenFile(filepath.Join(r.dir, FileName), os.O_WRONLY|os.O_APPEND, 0)
	testkit.Must(t, err)
	_, err = f.WriteString(`{"t":1764583399000,"seq":4,"phase":"begin","op":"trash","root":3,"path":"x"}` + "\n" + `{"t":1764583399001,"seq":5,"pha`)
	testkit.Must(t, err)
	testkit.Must(t, f.Close())
	got := all(t, r.log, Query{})
	if len(got) != 2 || got[0].Op != "trash" || got[0].Result != Unfinished || got[0].Path != r.at("x") {
		t.Fatalf("entries: %+v", got)
	}
	if got[1].Op != "mkdir" || got[1].Result != "ok" {
		t.Errorf("the change before: %+v", got[1])
	}
}

// Lines written before an end line named its begin line are joined by
// what they name.
func TestEndsWithoutTheirBeginsSeqAreJoined(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	text := strings.Join([]string{
		`{"t":1,"seq":1,"phase":"begin","op":"mkdir","path":"C:\\a","by":"x"}`,
		`{"t":2,"seq":2,"phase":"begin","op":"mkdir","path":"C:\\b","by":"x"}`,
		`{"t":3,"seq":3,"phase":"end","op":"mkdir","path":"C:\\a","by":"x","result":"ok"}`,
		`{"t":4,"seq":4,"phase":"end","op":"mkdir","path":"C:\\b","by":"x","result":"failed","err":"exists"}`,
	}, "\n") + "\n"
	testkit.Must(t, os.WriteFile(filepath.Join(dir, FileName), []byte(text), 0o644))
	got := all(t, NewLog(dir), Query{})
	if len(got) != 2 || got[0].Seq != 2 || got[0].EndT != 4 || got[0].Err != "exists" || got[1].EndT != 3 || got[1].Result != "ok" {
		t.Errorf("entries: %+v", got)
	}
}

func TestSummaryCountsADay(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	start := r.clock.now()
	r.levels = Levels{Reads: ReadsCounted}
	history(t, r, 12)
	_, _ = r.files.List(ctx, r.root)
	r.put(t, "a.png", "a")
	r.put(t, "b.png", "b")
	_ = r.files.Rename(ctx, r.at("a.png"), r.at("b.png"))
	testkit.Must(t, r.log.Close())
	s, err := r.log.Summary(start, start.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	if s.Ops["mkdir"] != 12 || s.Ops["create"] != 2 || s.Ops["commit"] != 2 || s.Ops["rename"] != 1 || s.Ops["list"] != 1 {
		t.Errorf("ops: %v", s.Ops)
	}
	if s.Results["ok"] != 16 || s.Results["refused"] != 1 {
		t.Errorf("results: %v", s.Results)
	}
	if s, _ = r.log.Summary(start.Add(-24*time.Hour), start, nil); len(s.Ops) != 0 {
		t.Errorf("the day before: %v", s.Ops)
	}
}

// A summary of several days counts each entry of them once, read across
// the files the log rotated into, and none outside them.
func TestSummaryCountsARangeOfDaysAcrossRotations(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.log.limit = 2000
	start := r.clock.now()
	for i := range 40 {
		testkit.Must(t, r.files.MakeDir(ctx, r.at(fmt.Sprintf("d%03d", i))))
		r.clock.add(3 * time.Hour) // 8 a day, 5 days
	}
	testkit.Must(t, r.log.Close())
	if _, err := os.Stat(filepath.Join(r.dir, nameOf(3))); err != nil {
		t.Fatalf("the log did not rotate enough: %v", err)
	}
	from, to := start.Add(24*time.Hour), start.Add(4*24*time.Hour)
	s, err := r.log.Summary(from, to, nil)
	testkit.Must(t, err)
	if s.Ops["mkdir"] != 24 || s.Results["ok"] != 24 {
		t.Errorf("three days: %v %v, want 24 of each", s.Ops, s.Results)
	}
	var read []int
	if s, _ = r.log.Summary(time.Time{}, time.Time{}, func(n int) { read = append(read, n) }); s.Ops["mkdir"] != 40 {
		t.Errorf("all the log keeps: %v", s.Ops)
	}
	if len(read) < 4 || read[0] != 1 || read[len(read)-1] != len(read) {
		t.Errorf("the files read, as told: %v", read)
	}
	read = nil
	all(t, r.log, Query{Progress: func(n int) { read = append(read, n) }})
	if len(read) < 4 || read[0] != 1 {
		t.Errorf("the files the entries were read from, as told: %v", read)
	}
}

// A reader that reads while the log rotates neither fails nor holds a
// change back, and never sees an entry twice.
func TestReadingWhileTheLogRotates(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.log.limit = 1000
	var wg sync.WaitGroup
	stop := make(chan struct{})
	var readErr error
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			page, err := r.log.Entries(Query{Limit: MaxLimit})
			if err != nil {
				readErr = err
				return
			}
			seen := map[int64]bool{}
			for _, e := range page.Entries {
				if seen[e.Seq] {
					readErr = errors.New("an entry twice")
					return
				}
				seen[e.Seq] = true
			}
		}
	})
	for i := range 100 {
		testkit.Must(t, r.files.MakeDir(ctx, r.at(fmt.Sprintf("d%03d", i))))
	}
	close(stop)
	wg.Wait()
	testkit.Must(t, readErr)
}

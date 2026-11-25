package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	c "reflib/internal/contracts"
)

// Kill is one time the worker was killed during the backlog.
type Kill struct {
	PID       int     `json:"pid"`
	AtSeconds float64 `json:"atSeconds"` // since the backlog started
	JobsDone  int     `json:"jobsDone"`  // by then
	Restart   float64 `json:"restartSeconds"`
}

// backlogRun is the state of the backlog while it is watched.
type backlogRun struct {
	start    time.Time
	done     int // jobs ended, made or failed
	peak     c.MemoryUse
	loaded   bool // the singles under load were timed
	nextKill int
}

// runBacklog lets the backlog go, kills the worker at even steps of it,
// times single thumbnails while it runs, and waits for the queue to empty.
func (m *measurer) runBacklog(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, m.o.timeout)
	defer cancel()
	b := &backlogRun{start: time.Now()}
	m.h.backlog.Pause(false)
	for tick := 0; ; tick++ {
		counts, err := m.h.lib.CountJobs(ctx, c.JobThumbnail)
		if err != nil {
			return err
		}
		if counts.Pending+counts.Running == 0 {
			break
		}
		b.done = m.jobs - counts.Pending - counts.Running
		if tick%10 == 0 {
			m.sample(b, tick)
		}
		if err := m.during(ctx, b); err != nil {
			return err
		}
		if err := pause(ctx, 100*time.Millisecond); err != nil {
			return fmt.Errorf("the backlog did not end: %w", err)
		}
	}
	m.backlogDone(b, time.Since(b.start))
	return nil
}

// sample notes the peak memory, and the progress every ten seconds.
func (m *measurer) sample(b *backlogRun, tick int) {
	if use, err := m.h.memory(); err == nil {
		b.peak.Now = max(b.peak.Now, use.Now)
		b.peak.Peak = max(b.peak.Peak, use.Peak)
	}
	if tick%100 == 0 {
		fmt.Printf("measure: backlog %d of %d after %s\n", b.done, m.jobs, time.Since(b.start).Round(time.Second))
	}
}

// during does what is due at this point of the backlog: the singles under
// load at a tenth of it, and the kills at even steps.
func (m *measurer) during(ctx context.Context, b *backlogRun) error {
	if !b.loaded && b.done >= m.jobs/10 {
		b.loaded = true
		m.loadedThumbs(ctx)
	}
	if b.nextKill < m.o.kills && b.done >= m.jobs*(b.nextKill+1)/(m.o.kills+1) {
		b.nextKill++
		return m.kill(ctx, b)
	}
	return nil
}

// loadedThumbs times single thumbnails not yet stored while the backlog
// runs.
func (m *measurer) loadedThumbs(ctx context.Context) {
	rows, err := m.h.files.Rows(plain(m.unstored(ctx, m.o.samples)))
	if err != nil {
		log.Printf("rows for the singles under load: %v", err)
		return
	}
	t := summarise(m.singles(ctx, rows))
	m.rep.keep("singleUnderBacklog", t)
	m.rep.within("Thumbnail for an on-screen file, backlog running", "300 ms", t.P95.Seconds(), 0.3,
		t.String(), "as above, while the backlog keeps the worker busy")
}

// unstored finds up to n images whose thumbnail is not stored yet, from
// both ends of the library's order.
func (m *measurer) unstored(ctx context.Context, n int) []c.FileID {
	var out []c.FileID
	for i := 0; i < len(m.files) && len(out) < n; i++ {
		f := m.files[i/2]
		if i%2 == 1 {
			f = m.files[len(m.files)-1-i/2]
		}
		if _, ok, err := m.h.thumbs.StoredVersion(ctx, f.ID, c.ThumbNormal); err == nil && !ok {
			out = append(out, f.ID)
		}
	}
	return out
}

// kill ends the worker's process from outside, as a crash would, and waits
// for the supervisor to start another.
func (m *measurer) kill(ctx context.Context, b *backlogRun) error {
	pid := m.h.host.PID()
	if pid == 0 {
		return nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	at := time.Now()
	if err := p.Kill(); err != nil {
		return fmt.Errorf("kill the worker %d: %w", pid, err)
	}
	for now := m.h.host.PID(); now == 0 || now == pid || !m.h.host.Ready(); now = m.h.host.PID() {
		if err := pause(ctx, 10*time.Millisecond); err != nil {
			return fmt.Errorf("no worker after the kill: %w", err)
		}
	}
	k := Kill{PID: pid, AtSeconds: at.Sub(b.start).Seconds(), JobsDone: b.done, Restart: time.Since(at).Seconds()}
	m.rep.Kills = append(m.rep.Kills, k)
	fmt.Printf("measure: killed the worker %d at %d jobs; another answered after %.1f s\n", pid, b.done, k.Restart)
	return nil
}

// backlogDone reports the throughput and the peak memory of the backlog.
func (m *measurer) backlogDone(b *backlogRun, took time.Duration) {
	rate := float64(m.jobs) / took.Seconds()
	m.rep.keep("backlogSeconds", took.Seconds())
	m.rep.keep("backlogPerSecond", rate)
	m.rep.keep("backlogPeakMemory", b.peak)
	m.rep.atLeast("Thumbnail backlog", "100 files/s on 8 cores", rate, 100,
		fmt.Sprintf("%.0f files/s (%d in %s, %d kills)", rate, m.jobs, ms(took), len(m.rep.Kills)),
		"each job makes the normal thumbnail and reads the probe, through the real worker; the restarts after the kills are in the time")
	m.rep.add(Row{
		Measure: "Memory during the backlog", Target: "(no target)", Verdict: Info,
		Measured: fmt.Sprintf("%s app and worker at most (sum of their peaks %s)", mb(b.peak.Now), mb(b.peak.Peak)),
	})
}

// plain is IDs as the services take them.
func plain[T ~int64](ids []T) []int64 {
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}
	return out
}

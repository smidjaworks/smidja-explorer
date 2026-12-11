package shell

import (
	"time"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/datafiles"
	"reflib/internal/metrics"
)

// metricsLog writes a snapshot of what the app measured to
// logs/metrics.jsonl every five minutes and at quit (ADR 0075), rotated as
// mcp.jsonl is. Nothing leaves the computer.
type metricsLog struct {
	file *datafolder.CallLog[metrics.Line] // nil when it could not be opened
	stop chan struct{}
	done chan struct{}
}

// startMetrics opens the file and takes a snapshot every metrics.Every.
// Without the file the figures are still kept in memory for the page.
func (sh *shell) startMetrics() {
	m := &sh.metrics
	file, err := datafolder.OpenCallLog(datafolder.LogDir(sh.dataDir), datafiles.MetricsLogName, 1, metrics.Line.Whole)
	if err != nil {
		logger.Error("open the metrics log", "err", err)
	}
	m.file, m.stop, m.done = file, make(chan struct{}), make(chan struct{})
	go m.every(metrics.Every)
}

// every takes a snapshot each interval until stop.
func (m *metricsLog) every(interval time.Duration) {
	defer close(m.done)
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-m.stop:
			return
		case at := <-tick.C:
			m.take(at)
		}
	}
}

// take takes a snapshot and writes it.
func (m *metricsLog) take(at time.Time) {
	line := metrics.Default.Take(at)
	if m.file == nil {
		return
	}
	if err := m.file.Write(line); err != nil {
		logger.Warn("write the metrics log", "err", err)
	}
}

// stopMetrics takes the last snapshot, at quit, and closes the file.
func (sh *shell) stopMetrics() {
	m := &sh.metrics
	if m.stop == nil {
		return
	}
	close(m.stop)
	<-m.done
	m.take(time.Now())
	if m.file != nil {
		_ = m.file.Close()
	}
}

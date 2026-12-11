package shell

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/datafiles"
)

// At quit the last snapshot goes into logs/metrics.jsonl, one JSON line
// (ADR 0075).
func TestTheLastSnapshotIsWrittenAtQuit(t *testing.T) {
	sh := &shell{dataDir: t.TempDir()}
	sh.startMetrics()
	sh.stopMetrics()
	f, err := os.Open(filepath.Join(datafolder.LogDir(sh.dataDir), datafiles.MetricsLogName))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var lines []map[string]any
	for sc := bufio.NewScanner(f); sc.Scan(); {
		var l map[string]any
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, l)
	}
	if len(lines) != 1 || lines[0]["at"] == nil || lines[0]["go_goroutines"] == nil {
		t.Errorf("lines: %v", lines)
	}
}

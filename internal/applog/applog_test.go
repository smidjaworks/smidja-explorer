package applog

import (
	"bytes"
	"encoding/json"
	"log"
	"log/slog"
	"os"
	"strings"
	"testing"
)

// setup opens the log over two buffers for one test and puts slog's
// default back after it.
func setup(t *testing.T, level slog.Level) (file, stderr *bytes.Buffer) {
	t.Helper()
	was := slog.Default()
	t.Cleanup(func() {
		root.Store(nil)
		leveled.Store(nil)
		slog.SetDefault(was)
	})
	file, stderr = &bytes.Buffer{}, &bytes.Buffer{}
	Setup(file, stderr, level)
	return file, stderr
}

func records(t *testing.T, b *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(b.String()), "\n") {
		if line == "" {
			continue
		}
		var r map[string]any
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("not a JSON line: %q", line)
		}
		out = append(out, r)
	}
	return out
}

func TestALoggerTakenBeforeSetupWritesWithItsArea(t *testing.T) {
	logger := For("thumbs").With("kind", "grid")
	file, stderr := setup(t, slog.LevelInfo)
	logger.Info("made", "n", 3)
	logger.Debug("below the level")
	rs := records(t, file)
	if len(rs) != 1 {
		t.Fatalf("records %v", rs)
	}
	r := rs[0]
	if r[AreaKey] != "thumbs" || r["kind"] != "grid" || r["msg"] != "made" || r["n"] != float64(3) || r["level"] != "INFO" {
		t.Errorf("record %v", r)
	}
	if !strings.Contains(stderr.String(), "area=thumbs") {
		t.Errorf("stderr %q", stderr.String())
	}
}

func TestGroupsFollowTheArea(t *testing.T) {
	file, _ := setup(t, slog.LevelDebug)
	For("db").WithGroup("q").Debug("slow", "ms", 5)
	r := records(t, file)[0]
	if q, _ := r["q"].(map[string]any); q["ms"] != float64(5) || r[AreaKey] != "db" {
		t.Errorf("record %v", r)
	}
}

func TestTheStandardLogGoesToTheFile(t *testing.T) {
	file, _ := setup(t, slog.LevelInfo)
	log.Print("plain")
	if rs := records(t, file); len(rs) != 1 || rs[0]["msg"] != "plain" || rs[0][AreaKey] != ThirdParty {
		t.Errorf("records %v", rs)
	}
}

func TestResetKeepsTheLevel(t *testing.T) {
	setup(t, slog.LevelWarn)
	var stderr bytes.Buffer
	Reset(&stderr)
	For("shell").Info("below the level")
	For("shell").Warn("shown")
	if got := stderr.String(); strings.Contains(got, "below") || !strings.Contains(got, "shown") {
		t.Errorf("stderr %q", got)
	}
}

func TestOver(t *testing.T) {
	file, _ := setup(t, slog.LevelInfo)
	Over(Sink, "worker").Info("line", "pid", 7)
	if rs := records(t, file); len(rs) != 1 || rs[0][AreaKey] != "worker" {
		t.Errorf("records %v", rs)
	}
	var own bytes.Buffer
	Over(&own, "worker").Info("line")
	if !strings.Contains(own.String(), "area=worker") || strings.Count(file.String(), "\n") != 1 {
		t.Errorf("own %q, file %q", own.String(), file.String())
	}
	Over(nil, "worker").Info("dropped")
}

func TestLevelFromEnv(t *testing.T) {
	for env, want := range map[string]slog.Level{"": slog.LevelInfo, "debug": slog.LevelDebug, "WARN": slog.LevelWarn, "loud": slog.LevelInfo} {
		t.Setenv(LevelEnv, env)
		if got := LevelFromEnv(); got != want {
			t.Errorf("%q: %v, want %v", env, got, want)
		}
	}
	_ = os.Unsetenv(LevelEnv)
}

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/livecheck"
)

const root = "../.."

// Every check in build/livecheck/checks is valid.
func TestEveryCheckParses(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, "build", "livecheck", "checks", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no checks: %v", err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		c, err := livecheck.ParseCheck(data)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if want := strings.TrimSuffix(filepath.Base(f), ".json"); c.Name != want {
			t.Errorf("%s is named %q", f, c.Name)
		}
	}
}

// Every sandbox has its driver's folder, and the driver takes every kind of
// step: a driver is held to the shared steps, not the other way round.
func TestEveryDriverTakesEveryStep(t *testing.T) {
	kinds := []string{livecheck.DoWait, livecheck.DoInvoke, livecheck.DoMenu, livecheck.DoType, livecheck.DoKeys, livecheck.DoShot, livecheck.DoPause, livecheck.DoServe, livecheck.DoStart, livecheck.DoRun}
	for name, sb := range sandboxes {
		dir := filepath.Join(root, "build", "livecheck", sb.driver)
		text := driverText(t, dir)
		for _, k := range kinds {
			if !strings.Contains(text, "'"+k+"'") {
				t.Errorf("the driver of %s (%s) does not take the step %q", name, dir, k)
			}
		}
		for _, f := range []string{livecheck.PlanFile, livecheck.DoneFile, livecheck.StepsFile} {
			if !strings.Contains(text, f) {
				t.Errorf("the driver of %s never names %s", name, f)
			}
		}
	}
}

func driverText(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("no driver: %v", err)
	}
	var b strings.Builder
	for _, e := range entries {
		if e.IsDir() { // the checks' own scripts
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		b.Write(data)
	}
	return b.String()
}

func TestParseRefusesAnUnknownSandbox(t *testing.T) {
	if _, err := parse([]string{"-check", "smoke", "-sandbox", "firecracker"}); err == nil {
		t.Fatal("an unknown sandbox was accepted")
	}
	if _, err := parse(nil); err == nil {
		t.Fatal("a run without a check was accepted")
	}
	o, err := parse([]string{"-check", "smoke"})
	if err != nil || !strings.HasPrefix(filepath.Base(o.out), "smoke-") {
		t.Fatalf("got %+v, %v", o, err)
	}
}

func TestACheckThatServesNeedsAFixture(t *testing.T) {
	c, err := livecheck.ParseCheck([]byte(`{"name":"x","steps":[{"do":"serve","dir":"first"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var s livecheck.Setup
	if _, err := withFixture(c, options{}, &s); err == nil {
		t.Fatal("a check that serves ran without a fixture")
	}
	dir := t.TempDir()
	if _, err := withFixture(c, options{fixture: dir}, &s); err != nil || s.Fixture.Host == "" || s.Fixture.Write {
		t.Fatalf("got %+v, %v", s.Fixture, err)
	}
}

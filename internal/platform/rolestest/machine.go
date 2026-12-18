package rolestest

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/platform/program"
	"reflib/internal/suite"
)

// RunMachine runs the tests every Machine passes.
func RunMachine(t *testing.T, m c.Machine) {
	run(t, m, suite.Tests[c.Machine]{
		"ActivityIsInRange":           testActivityIsInRange,
		"GPUUsageIsAReadingOrNone":    testGPUUsageIsAReadingOrNone,
		"GPUInfoNamesADriverForACard": testGPUInfoNamesADriverForACard,
		"RunningProgramsHoldThisOne":  testRunningProgramsHoldThisOne,
	})
}

func testActivityIsInRange(t *testing.T, m c.Machine) {
	a, err := m.Activity([]int{os.Getpid()})
	if !supported(t, err) || err != nil {
		t.Fatalf("Activity: %v", err)
	}
	if a.CPUUtil < 0 || a.CPUUtil > 100 || a.IdleFor < 0 {
		t.Errorf("Activity = %+v", a)
	}
}

func testGPUUsageIsAReadingOrNone(t *testing.T, m c.Machine) {
	u, err := m.GPUUsage([]int{os.Getpid()})
	if errors.Is(err, c.ErrNoGPUReading) {
		return
	}
	if err != nil {
		t.Fatalf("GPUUsage: %v", err)
	}
	if !slices.Contains([]string{c.GPUFromNVML, c.GPUFromCounters, c.GPUFromWhole}, u.Source) {
		t.Errorf("GPUUsage's source %q", u.Source)
	}
	for _, pct := range []int{u.OthersPct, u.OthersEncPct, u.WholePct} {
		if pct < -1 || pct > 100 {
			t.Errorf("GPUUsage = %+v: a percent out of range", u)
		}
	}
}

func testGPUInfoNamesADriverForACard(t *testing.T, m c.Machine) {
	info, err := m.GPUInfo()
	if err != nil {
		t.Fatalf("GPUInfo: %v", err)
	}
	if info.NVIDIA && (info.Driver == "" || info.Name == "") {
		t.Errorf("GPUInfo = %+v: a card without its name or driver", info)
	}
	for _, part := range info.RuntimeMissing {
		if part == "" {
			t.Errorf("GPUInfo = %+v: a missing part without a name", info)
		}
	}
}

func testRunningProgramsHoldThisOne(t *testing.T, m c.Machine) {
	names, err := m.RunningPrograms()
	if !supported(t, err) || err != nil {
		t.Fatalf("RunningPrograms: %v", err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	this := program.Key(filepath.Base(exe))
	if !slices.ContainsFunc(names, func(n string) bool { return program.Key(n) == this }) {
		t.Errorf("RunningPrograms lacks this test's program %q among %d", this, len(names))
	}
	if len(slices.Compact(slices.Sorted(slices.Values(names)))) != len(names) {
		t.Errorf("RunningPrograms names a program twice")
	}
}

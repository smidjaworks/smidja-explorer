package program

import (
	"go/build"
	"runtime"
	"slices"
	"testing"
)

func TestWindowsNamesItsProgramsWithExe(t *testing.T) {
	w := For("windows")
	if got := w.File("rlworker"); got != "rlworker.exe" {
		t.Errorf("the worker's file: %q", got)
	}
	for name, want := range map[string]bool{"game.exe": true, " Game.EXE ": true, "[System Process]": false, "Registry": false, "exe": false} {
		if w.Is(name) != want {
			t.Errorf("Is(%q) = %v, want %v", name, !want, want)
		}
	}
	if w.Key(" Game.EXE ") != "game" || w.Key("game") != "game" || w.Key("game.exe") != w.Key("GAME") {
		t.Errorf("the keys of one program differ: %q, %q", w.Key(" Game.EXE "), w.Key("game"))
	}
}

func TestWindowsNamesItsInstaller(t *testing.T) {
	w := For("windows")
	if got := w.InstallerFile("smidja-explorer-1.1.0"); got != "smidja-explorer-1.1.0-amd64-installer.exe" {
		t.Errorf("the installer's name: %q", got)
	}
	if stem, ok := w.InstallerStem("smidja-explorer-1.1.0-amd64-installer.exe"); !ok || stem != "smidja-explorer-1.1.0" {
		t.Errorf("the installer's stem: %q, %v", stem, ok)
	}
	for _, name := range []string{"-amd64-installer.exe", "smidja-explorer-1.1.0.exe", "notes.txt", ""} {
		if stem, ok := w.InstallerStem(name); ok {
			t.Errorf("%q is taken for an installer of %q", name, stem)
		}
	}
}

// A system without a row names programs as written and has no installer:
// no name is taken for one, so nothing is removed or offered as one.
func TestASystemWithoutARowHasNoEndingAndNoInstaller(t *testing.T) {
	n := For("plan9")
	if n.File("rlworker") != "rlworker" || !n.Is("rlworker") || n.Key(" Worker ") != "worker" {
		t.Errorf("names without a row: %q, %v, %q", n.File("rlworker"), n.Is("rlworker"), n.Key(" Worker "))
	}
	if n.InstallerFile("smidja-explorer-1.1.0") != "" {
		t.Errorf("an installer is named: %q", n.InstallerFile("smidja-explorer-1.1.0"))
	}
	if stem, ok := n.InstallerStem("anything"); ok {
		t.Errorf("a name is taken for an installer of %q", stem)
	}
}

func TestTheRunningSystemUsesItsRow(t *testing.T) {
	if File("rl") != For(runtime.GOOS).File("rl") || Key("A") != "a" {
		t.Errorf("this system's names are not its row's: %q", File("rl"))
	}
}

// The package is for the packages that import only the standard library:
// it must stay one of them.
func TestThePackageImportsOnlyTheStandardLibrary(t *testing.T) {
	pkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.IndexFunc(pkg.Imports, func(p string) bool { return p != "runtime" && p != "strings" }); i >= 0 {
		t.Errorf("program imports %s", pkg.Imports[i])
	}
}

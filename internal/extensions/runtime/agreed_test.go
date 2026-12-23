package runtime

import (
	"path/filepath"
	"strings"
	"testing"
)

// The line shown has a path as the owner knows it, quotes only where they
// are needed, and names what would not show.
func TestAnArgumentIsShownAsItIs(t *testing.T) {
	for arg, want := range map[string]string{
		`C:\bin\node.exe`:           `C:\bin\node.exe`,
		`C:\Program Files\node.exe`: `"C:\Program Files\node.exe"`,
		`C:\my tools\`:              `"C:\my tools\\"`,
		`say "hi"`:                  `"say \"hi\""`,
		`a \"b`:                     `"a \\\"b"`,
		"":                          `""`,
		"a\nb":                      "a{U+000A}b",
		"a \u202eb":                 `"a {U+202E}b"`,
	} {
		if got := quoted(arg); got != want {
			t.Errorf("%q shown %s, want %s", arg, got, want)
		}
	}
}

// inVersion is an exe's run checked in the folder of version, below a
// folder with a space.
func inVersion(version, entry string) (Result, Where) {
	dir := filepath.Join("C:", "my data", "extensions", "lookup", version)
	return Result{Runtime: Exe, Status: Ready, Program: filepath.Join(dir, entry)}, Where{Dir: dir}
}

// The command agreed to stays agreed in another folder of the versions and
// when it was written with doubled backslashes; another program, folder or
// argument is another command.
func TestACommandAgreedToStaysAgreed(t *testing.T) {
	isVersion := func(name string) bool { return name == "0.1.0" || name == "0.2.0" }
	run := Run{Runtime: Exe, Entry: "lookup.exe", Args: []string{"-listen", "127.0.0.1:{port}", `a\b c`}}
	was, at := inVersion("0.1.0", "lookup.exe")
	shown, err := Shown(run, was, at, "lookup")
	if err != nil {
		t.Fatal(err)
	}
	launch, _ := build(run, was, at, PortMark, "")
	before := line(launch.Program, launch.Args, quotedBefore)
	if filepath.Separator == '\\' && !strings.Contains(before, `my data\\extensions`) {
		t.Fatalf("the line of before %s", before)
	}
	now, in := inVersion("0.2.0", "lookup.exe")
	for name, agreed := range map[string]string{"shown": shown, "before": before} {
		if !Agreed(agreed, run, was, at, "lookup", isVersion) || !Agreed(agreed, run, was, at, "lookup", nil) {
			t.Errorf("%s: not agreed in its own folder", name)
		}
		if !Agreed(agreed, run, now, in, "lookup", isVersion) {
			t.Errorf("%s: not agreed after an update", name)
		}
		if Agreed(agreed, run, now, in, "lookup", nil) {
			t.Errorf("%s: agreed in another folder without versions", name)
		}
		other, _ := inVersion("0.2.0", "other.exe")
		if Agreed(agreed, run, other, in, "lookup", isVersion) {
			t.Errorf("%s: another program agreed", name)
		}
		args := run
		args.Args = append([]string{"-x"}, run.Args...)
		if Agreed(agreed, args, now, in, "lookup", isVersion) {
			t.Errorf("%s: another argument agreed", name)
		}
		elsewhere := Result{Runtime: Exe, Status: Ready, Program: filepath.Join("C:", "bin", "lookup.exe")}
		if Agreed(agreed, run, elsewhere, in, "lookup", isVersion) {
			t.Errorf("%s: a program outside the folder agreed", name)
		}
	}
	if Agreed(strings.Replace(shown, "0.1.0", "evil", 1), run, now, in, "lookup", isVersion) {
		t.Error("a folder that is no version agreed")
	}
	if Agreed(shown, run, Result{Status: Missing}, at, "lookup", isVersion) {
		t.Error("agreed with a runtime not ready")
	}
}

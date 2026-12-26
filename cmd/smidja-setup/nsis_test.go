package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The installer's script, the helper's caller (build/windows/nsis), is
// checked here: makensis is not part of the tests.
const nsisDir = "../../build/windows/nsis"

func readNSIS(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(nsisDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var (
	langString = regexp.MustCompile(`(?m)^LangString (\w+) \$\{LANG_(\w+)\} `)
	langUse    = regexp.MustCompile(`\$\((\w+)\)`)
)

// Every text of the installer is in English and in Czech, and every text
// the script uses is defined (NSIS's and MUI's own aside).
func TestInstallerScriptTexts(t *testing.T) {
	langs := map[string]map[string]bool{}
	for _, m := range langString.FindAllStringSubmatch(readNSIS(t, "languages.nsh"), -1) {
		if langs[m[1]] == nil {
			langs[m[1]] = map[string]bool{}
		}
		langs[m[1]][m[2]] = true
	}
	for name, in := range langs {
		if !in["ENGLISH"] || !in["CZECH"] || len(in) != 2 {
			t.Errorf("%s is in %v, want ENGLISH and CZECH", name, in)
		}
	}
	for _, m := range langUse.FindAllStringSubmatch(readNSIS(t, "project.nsi"), -1) {
		if strings.HasPrefix(m[1], "MUI_") {
			continue
		}
		if langs[m[1]] == nil {
			t.Errorf("$(%s) is used but not defined in languages.nsh", m[1])
		}
	}
}

// The uninstaller deletes by name: the one recursive removal is WebView2's
// folder named after the program, the program of today or of a version
// before the app's name (ADR 0064), never the program folder or any other
// (board 121, rule 4). Signing stays off until there is a certificate.
func TestInstallerScriptRemovesByName(t *testing.T) {
	for line := range strings.SplitSeq(readNSIS(t, "project.nsi"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "RMDir /r") && line != `RMDir /r "$APPDATA\${PRODUCT_EXECUTABLE}"` &&
			line != `RMDir /r "$APPDATA\${OLD_EXECUTABLE}"` {
			t.Errorf("a recursive removal: %s", line)
		}
		if strings.HasPrefix(line, "!finalize") || strings.HasPrefix(line, "!uninstfinalize") {
			t.Errorf("signing is on: %s", line)
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "cudnn") || strings.Contains(lower, "cublas") || strings.Contains(lower, "cudart") {
			t.Errorf("an NVIDIA file in the installer: %s", line)
		}
	}
}

// Every program the installer writes over is waited for, and a silent run
// stops before writing when one is still held (the live check
// installer-silent holds one and looks at every file).
func TestInstallerWaitsForEveryProgram(t *testing.T) {
	script := readNSIS(t, "project.nsi")
	for _, f := range []string{"${PRODUCT_EXECUTABLE}", "smidja-worker.exe", "smidja.exe", "libvips-42.dll"} {
		if !strings.Contains(script, `!insertmacro busyFile "$INSTDIR\`+f+`"`) {
			t.Errorf("the installer does not wait for %s", f)
		}
	}
	if !strings.Contains(script, "    ${If} $2 != 0\n    ${AndIf} ${Silent}\n        Abort\n") {
		t.Error("a silent run goes on over a held file")
	}
}

// An update over a version before the app's name (ADR 0064) finds it by
// its old uninstall entry, quits it over the same pipe, waits for its
// program too, and takes its program, shortcuts, start with Windows and
// entry over to the new name.
func TestInstallerMovesAVersionBeforeTheName(t *testing.T) {
	script := readNSIS(t, "project.nsi")
	for _, want := range []string{
		`!define PRODUCT_EXECUTABLE "smidja-explorer.exe"`,
		`!define OLD_EXECUTABLE "reflib.exe"`,
		`!define RUN_VALUE "smidja-explorer"`,
		`!define OLD_RUN_VALUE "reference-library"`,
		`        Call findOld`,
		`    Call moveFromOld`,
		`        !insertmacro busyFile "$INSTDIR\${OLD_EXECUTABLE}"`,
		`    Delete "$INSTDIR\${OLD_EXECUTABLE}"`,
		`        WriteRegStr HKCU "${RUN_KEY}" "${RUN_VALUE}" '"$INSTDIR\${PRODUCT_EXECUTABLE}" --tray'`,
		`    DeleteRegKey HKCU "${OLD_UNINST_KEY}"`,
	} {
		if !strings.Contains(script, want+"\n") {
			t.Errorf("project.nsi lacks %q", want)
		}
	}
}

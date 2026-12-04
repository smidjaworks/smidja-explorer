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
// folder named after the program, never the program folder or any other
// (board 121, rule 4). Signing stays off until there is a certificate.
func TestInstallerScriptRemovesByName(t *testing.T) {
	for _, line := range strings.Split(readNSIS(t, "project.nsi"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "RMDir /r") && line != `RMDir /r "$APPDATA\${PRODUCT_EXECUTABLE}"` {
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

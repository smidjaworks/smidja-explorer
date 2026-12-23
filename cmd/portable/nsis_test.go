package main

import (
	"strings"
	"testing"

	"reflib/internal/testkit"
)

func TestNSISFilesPutsAndTakesTheSameNames(t *testing.T) {
	testkit.Windows(t)
	got := nsisFiles(`C:\b\smidja-explorer`, []string{"smidja.exe", `licenses\app-Wails.txt`, "smidja-explorer.exe"})
	for _, want := range []string{
		`    SetOutPath "$INSTDIR"` + "\n" + `    File "/oname=smidja-explorer.exe" "C:\b\smidja-explorer\smidja-explorer.exe"` + "\n" +
			`    File "/oname=smidja.exe" "C:\b\smidja-explorer\smidja.exe"` + "\n",
		`    SetOutPath "$INSTDIR\licenses"` + "\n" + `    File "/oname=app-Wails.txt" "C:\b\smidja-explorer\licenses\app-Wails.txt"` + "\n",
		`    Delete "$INSTDIR\licenses\app-Wails.txt"` + "\n",
		`    Delete "$INSTDIR\smidja.exe"` + "\n",
		`    RMDir "$INSTDIR\licenses"` + "\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "/r") {
		t.Errorf("a recursive line in\n%s", got)
	}
}

// No NVIDIA file is shipped: the GPU pack comes only from NVIDIA's own
// addresses, after the owner accepts their licence (ADR 0058).
func TestNoNVIDIAFileShipped(t *testing.T) {
	for _, f := range shipped {
		lower := strings.ToLower(f)
		for _, nv := range []string{"cuda", "cudnn", "cublas", "nvidia"} {
			if strings.Contains(lower, nv) {
				t.Errorf("%s is shipped", f)
			}
		}
	}
}

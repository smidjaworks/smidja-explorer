package models

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every detail the Models screen reads is spelled in modelrows.ts as here:
// a code renamed on one side alone would show the plain "failed" or
// "paused" (review MW-12).
func TestTheScreenReadsEveryDetailAsItIsWritten(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join("..", "..", "frontend", "src", "modelrows.ts"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	for _, d := range []string{
		DetailDiskFull, DetailNetwork, DetailFolder, DetailInPlace, DetailInTheWay, DetailHash, DetailLoad,
		DetailPackFile, DetailOrtVersion, DetailWaitingWorker, DetailWaitingRuntime, DetailWaitingServer, DetailWaiting,
	} {
		code, _, _ := strings.Cut(d, ":")
		// a string, or a key of one of its tables
		if !strings.Contains(text, `"`+code+`"`) && !strings.Contains(text, " "+code+": ") {
			t.Errorf("modelrows.ts does not read %q", code)
		}
	}
}

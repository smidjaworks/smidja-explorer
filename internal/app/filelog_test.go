package app

import (
	"context"
	"testing"

	"reflib/internal/audit"
	"reflib/internal/library/memlib"
)

func TestTheFileLogsReadsAreOffUntilSet(t *testing.T) {
	ctx := context.Background()
	lib := memlib.New()
	if got, err := FileLogReads(ctx, lib); err != nil || got != audit.ReadsOff {
		t.Errorf("never set: %q %v", got, err)
	}
	for stored, want := range map[string]audit.ReadLevel{`"counted"`: audit.ReadsCounted, `"every"`: audit.ReadsEvery, `"loud"`: audit.ReadsOff} {
		if err := lib.PutSetting(ctx, keyFileLog, stored); err != nil {
			t.Fatal(err)
		}
		if got, err := FileLogReads(ctx, lib); err != nil || got != want {
			t.Errorf("%s: %q %v", stored, got, err)
		}
	}
}

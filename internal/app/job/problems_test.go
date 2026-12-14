package job

import (
	"testing"

	"reflib/internal/api"
)

func TestProblemsKeepTheLatestFew(t *testing.T) {
	t.Parallel()
	p := NewProblems()
	for i := range problemsKept + 5 {
		p.Add(api.ProblemScan, api.ScanFailed, string(rune('a'+i)))
	}
	got := p.List()
	if len(got) != problemsKept || got[0].Subject != string(rune('a'+problemsKept+4)) || got[problemsKept-1].Subject != "f" {
		t.Errorf("kept %d, newest %q, oldest %q", len(got), got[0].Subject, got[len(got)-1].Subject)
	}
	var none *Problems
	none.Add(api.ProblemScan, api.ScanFailed, "x")
	if len(none.List()) != 0 {
		t.Error("a nil list kept a problem")
	}
}

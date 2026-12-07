package base

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
)

func TestTheSentListNamesTheHostThatAnsweredWhenARedirectWentElsewhere(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000)
	l := NewSentList(memlib.New(), func() time.Time { return now })
	l.Record(api.SentModelDownload, "https://huggingface.co/x/model.onnx", "https://cdn-lfs.hf.co/abc", "model.onnx")
	l.Record(api.SentCatalogue, "https://example.org/models.json", "https://example.org/models.json", "")
	got := l.Since(now.Add(-time.Minute))
	want := []api.SentRequest{
		{AtMs: now.UnixMilli(), What: api.SentCatalogue, Host: "example.org"},
		{AtMs: now.UnixMilli(), What: api.SentModelDownload, Host: "huggingface.co", Via: "cdn-lfs.hf.co", Got: "model.onnx"},
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v", got)
	}
	if old := l.Since(now.Add(time.Minute)); len(old) != 0 {
		t.Fatalf("a request before since: %+v", old)
	}
}

func TestTheSentListKeepsTheNewestOnly(t *testing.T) {
	l := NewSentList(memlib.New(), nil)
	for range keptSent + 5 {
		l.Record(api.SentUpdateCheck, "https://api.github.com/x", "", "")
	}
	if n := len(l.Since(time.Time{})); n != keptSent {
		t.Fatalf("%d kept", n)
	}
	var none *SentList
	none.Record(api.SentUpdateCheck, "https://a", "", "")
	if got := none.Since(time.Time{}); len(got) != 0 {
		t.Fatalf("a nil list lists %v", got)
	}
}

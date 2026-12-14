package base

import (
	"context"
	"errors"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

func TestTheSentListNamesTheHostThatAnsweredWhenARedirectWentElsewhere(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// flakySettings fails its reads while fail is set.
type flakySettings struct {
	c.SettingsStore
	fail bool
}

func (f *flakySettings) Setting(ctx context.Context, key string) (string, bool, error) {
	if f.fail {
		return "", false, errors.New("database is locked")
	}
	return f.SettingsStore.Setting(ctx, key)
}

// A request recorded while the list cannot be read does not write over
// the requests listed before.
func TestAnUnreadSentListIsNotWrittenOver(t *testing.T) {
	t.Parallel()
	store := &flakySettings{SettingsStore: memlib.New()}
	l := NewSentList(store, nil)
	l.Record("model", "https://a.example/x", "", "200")
	store.fail = true
	l.Record("model", "https://b.example/x", "", "200")
	store.fail = false
	if got := l.Since(time.Time{}); len(got) != 1 || got[0].Host != "a.example" {
		t.Errorf("the list after a read that failed: %+v", got)
	}
}

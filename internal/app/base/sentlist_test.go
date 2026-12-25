package base

import (
	"context"
	"errors"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/setting"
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

// The list keeps the requests of api.SentDays, not only the last few; those
// older go as another is recorded, and api.SentRequestsMost are kept at most.
func TestTheSentListKeepsTheDaysItPromises(t *testing.T) {
	t.Parallel()
	store := memlib.New()
	now := time.UnixMilli(1_800_000_000_000)
	l := NewSentList(store, func() time.Time { return now })
	l.Record(api.SentUpdateCheck, "https://old.example/x", "", "")
	now = now.AddDate(0, 0, 10)
	for range 300 {
		l.Record(api.SentUpdateCheck, "https://api.github.com/x", "", "")
	}
	if n := len(l.Since(time.Time{})); n != 301 {
		t.Fatalf("%d kept of the 301 of the last days", n)
	}
	now = now.AddDate(0, 0, api.SentDays-1)
	l.Record(api.SentUpdateCheck, "https://new.example/x", "", "")
	got := l.Since(time.Time{})
	if len(got) != 301 || got[0].Host != "new.example" || got[300].Host == "old.example" {
		t.Fatalf("%d kept once the first is older than %d days", len(got), api.SentDays)
	}
	full := make([]api.SentRequest, api.SentRequestsMost)
	for i := range full {
		full[i] = api.SentRequest{AtMs: now.UnixMilli(), Host: "full.example"}
	}
	if err := setting.Write(context.Background(), store, keySent, full); err != nil {
		t.Fatal(err)
	}
	l.Record(api.SentUpdateCheck, "https://last.example/x", "", "")
	if got := l.Since(time.Time{}); len(got) != api.SentRequestsMost || got[0].Host != "last.example" {
		t.Fatalf("%d kept, the first of %s", len(got), got[0].Host)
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

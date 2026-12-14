package modelmanager

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// slowFirstRead holds its first read of a row until told, or a while.
type slowFirstRead struct {
	Store
	reads   atomic.Int64
	go1     chan struct{}
	reading chan struct{}
}

func (s *slowFirstRead) Model(ctx context.Context, id string) (c.InstalledModel, error) {
	row, err := s.Store.Model(ctx, id)
	if s.reads.Add(1) == 1 {
		close(s.reading)
		select {
		case <-s.go1:
		case <-time.After(200 * time.Millisecond):
		}
	}
	return row, err
}

// The event with the highest revision carries the row as it is now: a
// slow read of an older row is never numbered after a newer one.
func TestTheNewestRevisionCarriesTheNewestRow(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	if err := lib.PutModel(ctx, c.InstalledModel{ID: "a", Manifest: []byte("{}"), State: c.ModelDownloading}); err != nil {
		t.Fatal(err)
	}
	slow := &slowFirstRead{Store: m.store, go1: make(chan struct{}), reading: make(chan struct{})}
	m.store = slow
	var mu sync.Mutex
	var got []api.ModelsChanged
	m.Emit = func(_ string, data any) {
		if ev, ok := data.(api.ModelsChanged); ok {
			mu.Lock()
			got = append(got, ev)
			mu.Unlock()
		}
	}
	done := make(chan struct{})
	go func() { m.changed("a"); close(done) }()
	<-slow.reading // the first read has the old row
	if err := lib.SetModelState(ctx, "a", c.ModelReady, ""); err != nil {
		t.Fatal(err)
	}
	second := make(chan struct{})
	go func() { m.changed("a"); close(second) }()
	time.Sleep(20 * time.Millisecond)
	close(slow.go1)
	<-done
	<-second
	last := got[0]
	for _, ev := range got {
		if ev.Rev.Rev > last.Rev.Rev {
			last = ev
		}
	}
	if len(got) != 2 || last.State != string(c.ModelReady) {
		t.Errorf("the newest revision says %q of %d events", last.State, len(got))
	}
}

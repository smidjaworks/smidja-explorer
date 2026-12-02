package app

import (
	"context"
	"testing"
	"time"

	"reflib/internal/api"
)

// A run begins once: a second begin is refused until the first ends, and
// the end ends its context.
func TestAOneRunRefusesASecondStart(t *testing.T) {
	var r oneRun
	ctx, ok := r.begin(context.Background())
	if !ok || !r.running() {
		t.Fatal("the first run did not begin")
	}
	if _, again := r.begin(context.Background()); again {
		t.Fatal("a second run began while the first ran")
	}
	r.end()
	if r.running() || ctx.Err() == nil {
		t.Errorf("after the end: running %v, its context %v", r.running(), ctx.Err())
	}
	if _, ok := r.begin(context.Background()); !ok {
		t.Error("a run after the end was refused")
	}
}

// A run on a group ends when the group stops, and nothing runs on a
// stopped group.
func TestAOneRunEndsWithItsGroup(t *testing.T) {
	var life group
	var r oneRun
	ctx, _ := r.begin(context.Background())
	ended := make(chan struct{})
	if !r.in(ctx, &life, func(ctx context.Context) {
		<-ctx.Done()
		r.end()
		close(ended)
	}) {
		t.Fatal("the run did not start")
	}
	life.Stop()
	<-ended
	ctx, _ = r.begin(context.Background())
	if r.in(ctx, &life, func(context.Context) { t.Error("a run started on a stopped group") }) {
		t.Error("in said a run started on a stopped group")
	}
}

// Each change sent carries the next revision; one held back by the
// throttle uses none, and a read carries the revision of the last sent.
func TestAPublishedStatesRevisionsIncrease(t *testing.T) {
	var p published[api.Exchange, *api.Exchange]
	var sent []api.Exchange
	p.use(api.EvExchange, func(name string, data any) {
		if x, ok := data.(api.Exchange); ok && name == api.EvExchange {
			sent = append(sent, x)
		}
	}, time.Hour)
	p.change(true, func(x *api.Exchange) { x.Done = 1 })
	p.change(false, func(x *api.Exchange) { x.Done = 2 }) // held back
	p.change(true, func(x *api.Exchange) { x.Done = 3 })
	if len(sent) != 2 || sent[0].Rev.Rev != 1 || sent[1].Rev.Rev != 2 || sent[1].Done != 3 {
		t.Fatalf("sent %+v", sent)
	}
	if now := p.snapshot(); now.Rev.Rev != 2 || now.Done != 3 {
		t.Errorf("read %+v", now)
	}
}

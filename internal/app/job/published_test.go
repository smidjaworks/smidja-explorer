package job

import (
	"context"
	"testing"
)

// A run begins once: a second begin is refused until the first ends, and
// the end ends its context.
func TestAOneRunRefusesASecondStart(t *testing.T) {
	t.Parallel()
	var r OneRun
	ctx, ok := r.begin(context.Background())
	if !ok || !r.Running() {
		t.Fatal("the first run did not begin")
	}
	if _, again := r.begin(context.Background()); again {
		t.Fatal("a second run began while the first ran")
	}
	r.End()
	if r.Running() || ctx.Err() == nil {
		t.Errorf("after the end: running %v, its context %v", r.Running(), ctx.Err())
	}
	if _, ok := r.begin(context.Background()); !ok {
		t.Error("a run after the end was refused")
	}
}

// A run on a group ends when the group stops, and nothing runs on a
// stopped group.
func TestAOneRunEndsWithItsGroup(t *testing.T) {
	t.Parallel()
	var life Group
	var r OneRun
	ctx, _ := r.begin(context.Background())
	ended := make(chan struct{})
	if !r.in(ctx, &life, func(ctx context.Context) {
		<-ctx.Done()
		r.End()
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

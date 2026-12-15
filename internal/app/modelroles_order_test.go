package app

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/library/memlib"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// slowFirstModels holds its first read of the models until released.
type slowFirstModels struct {
	c.ModelStore
	reads   atomic.Int64
	reading chan struct{}
	release chan struct{}
}

func (s *slowFirstModels) Models(ctx context.Context) ([]c.InstalledModel, error) {
	got, err := s.ModelStore.Models(ctx)
	if s.reads.Add(1) == 1 {
		close(s.reading)
		<-s.release
	}
	return got, err
}

// A build that read the store first but finished last does not replace
// the registry of the build after it.
func TestAnOlderBuildFinishingLastIsNotShown(t *testing.T) {
	t.Parallel()
	lib := &slowFirstModels{ModelStore: memlib.New(), reading: make(chan struct{}), release: make(chan struct{})}
	roles := NewModelRoles(lib, nil, models.Runners{})
	first := make(chan error, 1)
	go func() { first <- roles.Rebuild(tctx) }()
	<-lib.reading
	must(t, roles.Rebuild(tctx))
	newer := roles.Registry()
	close(lib.release)
	select {
	case err := <-first:
		must(t, err)
	case <-time.After(testkit.Patience):
		t.Fatal("the first build did not end")
	}
	if roles.Registry() != newer {
		t.Error("the older build's registry replaced the newer one")
	}
}

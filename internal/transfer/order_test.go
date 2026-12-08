package transfer

import (
	"sync"
	"testing"
	"time"
)

// The UI keeps the newest state of a transfer. A state made later must not
// reach it before one made earlier, whichever goroutine made it.
func TestChangesAreSentInTheOrderTheyWereMade(t *testing.T) {
	t.Parallel()
	first := make(chan struct{})
	release := make(chan struct{})
	var mu sync.Mutex
	var got []int
	e := &Engine{changed: func(s State) {
		if s.FilesDone == 1 {
			close(first)
			<-release // the first is slow to send
		}
		mu.Lock()
		got = append(got, s.FilesDone)
		mu.Unlock()
	}}
	j := &job{State: State{Phase: Waiting}}
	var wg sync.WaitGroup
	wg.Go(func() { e.update(j, func(s *State) { s.Phase, s.FilesDone = Running, 1 }) })
	<-first
	wg.Go(func() { e.update(j, func(s *State) { s.Phase, s.FilesDone = Asking, 2 }) })
	time.Sleep(50 * time.Millisecond) // the second goes first, if it can
	close(release)
	wg.Wait()
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("sent %v, want [1 2]", got)
	}
}

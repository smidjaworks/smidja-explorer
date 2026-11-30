package worker

import "time"

// serve waits while cl answers requests. It returns why the worker went
// away, or nil when it was closed for having had nothing to do for
// IdleAfter.
func (s *Supervisor) serve(cl *Client) error {
	for {
		timer, tick := s.idleTimer()
		select {
		case <-cl.Done():
			stopTimer(timer)
			if cl.Hung() {
				return ErrHung
			}
			return ErrExited
		case <-tick:
			if s.retireIdle(cl) {
				_ = cl.Close()
				<-cl.Done()
				return nil
			}
		}
	}
}

// idleTimer fires when the worker may have been idle for IdleAfter; it is
// nil, and its channel never fires, when the worker never rests.
func (s *Supervisor) idleTimer() (*time.Timer, <-chan time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.IdleAfter <= 0 {
		return nil, nil
	}
	left := s.IdleAfter - time.Since(s.lastUse)
	if s.busy > 0 {
		left = s.IdleAfter
	}
	t := time.NewTimer(max(left, 0))
	return t, t.C
}

func stopTimer(t *time.Timer) {
	if t != nil {
		t.Stop()
	}
}

// retireIdle stops handing out cl when it has had nothing to do for
// IdleAfter and holds no model (ADR 0047 §13: the governor unloads them
// first), and reports StateResting. It reports whether it did.
func (s *Supervisor) retireIdle(cl *Client) bool {
	s.mu.Lock()
	if s.stopped || s.client != cl || s.busy > 0 || len(s.models.loaded) > 0 || time.Since(s.lastUse) < s.IdleAfter {
		s.mu.Unlock()
		return false
	}
	s.client, s.resting = nil, true
	s.models.runtimeOn = false // the next LoadModel loads it; a thumbnail does not need it
	s.shutGates()
	s.mu.Unlock()
	s.report(StateResting, "")
	return true
}

// rest waits for a request, then reports a new start. It returns false
// after Stop.
func (s *Supervisor) rest() bool {
	select {
	case <-s.wake:
	case <-s.quit:
		return false
	}
	s.mu.Lock()
	s.resting = false
	s.mu.Unlock()
	s.report(StateStarting, "")
	return true
}

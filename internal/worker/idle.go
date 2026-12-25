package worker

import "time"

// serve waits while cl answers requests. It returns why the worker went
// away, or nil when it was closed for having had nothing to do for
// IdleAfter. Models with no work for ModelsIdleAfter are let go meanwhile.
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
			s.freeIdleModels(cl)
		}
	}
}

// idleTimer fires when the worker, or the models it holds, may have been
// idle for long enough; it is nil, and its channel never fires, when
// neither ever is.
func (s *Supervisor) idleTimer() (*time.Timer, <-chan time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	left := idleIn(s.IdleAfter, s.busy, s.lastUse)
	if models := idleIn(s.ModelsIdleAfter, s.models.busy, s.models.lastUse); left == 0 || models > 0 && models < left {
		left = models
	}
	if left == 0 {
		return nil, nil
	}
	t := s.newTimer(left)
	return t, t.C
}

// idleIn is when to look again whether something last used at lastUse has
// been idle for after; 0 for never. One that is busy, or whose time is over
// and that was not let go (it holds models, or a control call runs), is
// looked at after the whole time again: never at once, which would turn
// serve's loop without pause.
func idleIn(after time.Duration, busy int, lastUse time.Time) time.Duration {
	if after <= 0 {
		return 0
	}
	left := after - time.Since(lastUse)
	if busy > 0 || left <= 0 {
		return after
	}
	return left
}

func stopTimer(t *time.Timer) {
	if t != nil {
		t.Stop()
	}
}

// retireIdle stops handing out cl when it has had nothing to do for
// IdleAfter and holds no model that had work within ModelsIdleAfter (ADR
// 0047 §13), and reports StateResting. It reports whether it did.
func (s *Supervisor) retireIdle(cl *Client) bool {
	unlock, ok := s.tryCtrl()
	if !ok {
		return false
	}
	defer unlock()
	s.mu.Lock()
	if s.stopped || s.client != cl || s.busy > 0 || s.IdleAfter <= 0 || time.Since(s.lastUse) < s.IdleAfter ||
		len(s.models.loaded) > 0 && !s.modelsIdle() {
		s.mu.Unlock()
		return false
	}
	s.client, s.resting = nil, true
	s.models.drop() // the next LoadModel loads the runtime; a thumbnail does not need it
	s.shutGates()
	s.mu.Unlock()
	s.report(StateResting, "")
	return true
}

// freeIdleModels frees the card of models with no work for ModelsIdleAfter
// while the worker has other work: it is started again without the runtime,
// as RestartWithoutRuntime does.
func (s *Supervisor) freeIdleModels(cl *Client) {
	unlock, ok := s.tryCtrl()
	if !ok {
		return
	}
	defer unlock()
	s.mu.Lock()
	free := !s.stopped && s.client == cl && s.modelsIdle()
	if free {
		s.dropWorker()
	}
	s.mu.Unlock()
	if free {
		_ = cl.Close()
	}
}

// modelsIdle says whether the runtime is loaded, with models or alone, and
// no model had work for ModelsIdleAfter. Called with mu held.
func (s *Supervisor) modelsIdle() bool {
	return s.ModelsIdleAfter > 0 && s.models.runtimeOn && s.models.busy == 0 &&
		time.Since(s.models.lastUse) >= s.ModelsIdleAfter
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

package job

import (
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
)

// problemsKept is how many recent problems the diagnostics page lists.
const problemsKept = 20

// Problems keeps the last few problems of this run for the diagnostics page
// (board UiAbout): codes and the path they concern, never sentences. The
// log has the detail. A nil *Problems keeps nothing.
type Problems struct {
	mu   sync.Mutex
	list []api.Problem // oldest first
	now  func() time.Time
}

func NewProblems() *Problems { return &Problems{now: time.Now} }

// Add records a problem, forgetting the oldest past problemsKept.
func (p *Problems) Add(kind, code, subject string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.list = append(p.list, api.Problem{AtMs: p.now().UnixMilli(), Kind: kind, Code: code, Subject: subject})
	if over := len(p.list) - problemsKept; over > 0 {
		p.list = slices.Delete(p.list, 0, over)
	}
}

// List returns the problems, newest first.
func (p *Problems) List() []api.Problem {
	if p == nil {
		return []api.Problem{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	out := slices.Clone(p.list)
	slices.Reverse(out)
	if out == nil {
		out = []api.Problem{}
	}
	return out
}

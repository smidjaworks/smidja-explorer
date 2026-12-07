package audit

import (
	"context"
	"log"
	"path/filepath"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// The changes made outside the app that it saw (ADR 0050 §12): the scanner
// tells them when a listing of a library folder finds a file appeared,
// changed, gone or back, and the file identity when a new file is known by
// its content as one that went. Each is one line of the kind outside. A
// change the app made itself is in the log already, by its begin line: a
// listing that finds it is not recorded again.

// ownFor is how long a path the app changed stays its own: a listing that
// finds it changed within that time found the app's change. The watches
// list a folder seconds after a change; a file read for its content, as
// the identity match does, may wait longer in the backlog.
const ownFor = 10 * time.Minute

// ownPaths are the paths the app changed lately, by path key, with when.
type ownPaths struct {
	mu   sync.Mutex
	when map[string]time.Time
}

// touch notes that the app is changing these paths now.
func (o *ownPaths) touch(paths []string, now time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.when == nil {
		o.when = map[string]time.Time{}
	}
	for _, p := range paths {
		o.when[c.PathKey(p)] = now
	}
	if len(o.when) > 4096 { // forget the old ones now and then
		for k, t := range o.when {
			if now.Sub(t) >= ownFor {
				delete(o.when, k)
			}
		}
	}
}

// changed says whether the app changed path, or a folder that holds it,
// within ownFor before now.
func (o *ownPaths) changed(path string, now time.Time) bool {
	if path == "" {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		if t, ok := o.when[c.PathKey(p)]; ok && now.Sub(t) < ownFor {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
	}
}

// Outside writes a line for each change seen made outside the app, how
// it was seen as ctx says (contracts.SeenHow), leaving out those the app
// made itself. A line that cannot be written is said in reflib.log: what
// was seen is not the owner's change, so nothing waits for it.
func (l *Log) Outside(ctx context.Context, seen []c.Seen) {
	a, _ := c.ActorOf(ctx)
	how := c.SeenHow(ctx)
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, s := range seen {
		if l.own.changed(s.Path, now) || l.own.changed(s.From, now) {
			continue
		}
		if err := l.write(outsideRecord(s, a.Action, how), false); err != nil {
			log.Print("file log: a change seen outside the app: ", err)
			return
		}
	}
}

// outsideRecord is the line of one change seen: a move names where the
// file was and where it is, the rest the file.
func outsideRecord(s c.Seen, action, how string) *record {
	r := &record{
		Phase: phaseSeen, Op: s.Op, Area: AreaOwner, Size: s.Size, Was: s.Was,
		By: c.ByOutside, Action: action, Seen: how, Result: resultOK,
	}
	if s.From != "" {
		r.From, r.To = s.From, s.Path
	} else {
		r.Path = s.Path
	}
	if len(s.Kept) > 0 {
		r.Counts = s.Kept
	}
	return r
}

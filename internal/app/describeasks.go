package app

import (
	"context"
	"math"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The asks of the description model (board 97, ADR 0047 §17, 0059 §3):
// the pictures the owner picks, a folder, a tag. The picked pictures go
// first, at the selection's priority, all at once; a folder's and a tag's
// go at PriorityAsked, one ask at a time in the order asked, so the first
// asked is described first. An ask keeps the pictures it has left, and is
// kept in the settings across a restart; one that is done stays in the
// list until the app closes. A folder asked with Follow stays open: its
// new pictures join it as they arrive.

// settingAsks keeps the open asks.
const settingAsks = "describe.asks"

// askSeconds is the time of a description before one was seen.
const askSeconds = 1.0

// ask is one ask. Left are its pictures not described yet, in the line or
// waiting their turn.
type ask struct {
	ID      int64             `json:"id"`
	Scope   api.DescribeScope `json:"scope"`
	Name    string            `json:"name"`
	AskedMs int64             `json:"askedMs"`
	Total   int               `json:"total"`
	Done    int               `json:"done"`
	Failed  int               `json:"failed"`
	Left    []c.FileID        `json:"left"`
	Ended   bool              `json:"-"` // done; kept until the app closes
	fed     bool              // its jobs are in the line
}

// open says the ask is not over: pictures left, or a folder followed.
func (a *ask) open() bool { return !a.Ended }

// picked says the ask is of pictures picked: they go first, at once.
func (a *ask) picked() bool { return a.Scope.Kind == api.ScopeFiles }

// askList is the asks, the first asked first.
type askList struct {
	mu   sync.Mutex
	next int64
	all  []*ask
}

// loadAsks reads the asks kept from the last run.
func (d *Describe) loadAsks(ctx context.Context) error {
	kept, err := readSetting[[]*ask](ctx, d.lib, settingAsks)
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	d.asks.all = slices.DeleteFunc(kept, func(a *ask) bool { return a == nil })
	for _, a := range d.asks.all {
		d.asks.next = max(d.asks.next, a.ID)
	}
	return err
}

// saveAsks keeps the open asks.
func (d *Describe) saveAsks(ctx context.Context) {
	d.asks.mu.Lock()
	var open []ask
	for _, a := range d.asks.all {
		if a.open() {
			open = append(open, *a)
		}
	}
	d.asks.mu.Unlock()
	if open == nil {
		open = []ask{}
	}
	if err := writeSetting(ctx, d.lib, settingAsks, open); err != nil {
		describeLog.Error("keeping the asks", "err", err)
	}
}

// AskOf asks for files to be described, of the scope named name: the
// images the worker decodes, those the model in use described left out
// unless Again. Nothing left and no folder to follow asks nothing.
func (d *Describe) AskOf(ctx context.Context, scope api.DescribeScope, name string, files []c.FileID) (api.DescribeAsked, error) {
	role, ok := d.roles().Captioner()
	if !ok {
		return api.DescribeAsked{}, errNoCaptioner
	}
	todo, already, err := d.toDescribe(ctx, role.Info().ID, files, scope.Again)
	out := api.DescribeAsked{Queued: len(todo), Already: already, Name: name}
	if err != nil || (len(todo) == 0 && !scope.Follow) {
		return out, err
	}
	scope.Files = nil
	a := &ask{Scope: scope, Name: name, AskedMs: time.Now().UnixMilli(), Total: len(todo), Left: todo}
	if a.picked() {
		if err := d.putFirst(ctx, todo); err != nil {
			return out, err
		}
		a.fed = true
	}
	d.asks.mu.Lock()
	d.asks.next++
	a.ID = d.asks.next
	d.asks.all = append(d.asks.all, a)
	d.asks.mu.Unlock()
	out.ID = a.ID
	d.asksChanged(ctx)
	return out, nil
}

// toDescribe are the files an ask takes, the images the worker decodes,
// and how many of those the model described already, left out unless
// again.
func (d *Describe) toDescribe(ctx context.Context, model string, files []c.FileID, again bool) ([]c.FileID, int, error) {
	files, err := d.decodable(ctx, files)
	if err != nil || len(files) == 0 {
		return []c.FileID{}, 0, err
	}
	have, err := d.lib.FilesWithEvidence(ctx, c.ProducerCaptioner, model, files)
	if err != nil || again {
		return files, len(have), err
	}
	done := map[c.FileID]bool{}
	for _, f := range have {
		done[f] = true
	}
	return slices.DeleteFunc(files, func(f c.FileID) bool { return done[f] }), len(have), nil
}

// putFirst puts picked files first in the description model's line.
func (d *Describe) putFirst(ctx context.Context, files []c.FileID) error {
	if err := d.ensureCaptions(ctx, files, c.PrioritySelection); err != nil {
		return err
	}
	d.pick(files)
	return nil
}

// ensureCaptions makes the description model's jobs of the files, a
// failed one again.
func (d *Describe) ensureCaptions(ctx context.Context, files []c.FileID, priority c.Priority) error {
	role, ok := d.roles().Captioner()
	if !ok || len(files) == 0 {
		return nil
	}
	info := role.Info()
	jobs := conv.Map(files, func(f c.FileID) c.Job {
		return c.Job{File: f, Kind: c.JobDescribe, Producer: info.Producer, Model: info.ID, Priority: priority, Rank: role.Rank}
	})
	return d.lib.Ensure(ctx, jobs, true)
}

// asksChanged keeps the asks, feeds the next, and tells the Queue.
func (d *Describe) asksChanged(ctx context.Context) {
	d.saveAsks(ctx)
	d.feedAsks(ctx)
	d.Jobs.Changed()
	d.Kick()
}

// feedAsks puts the jobs of the first ask of a folder or a tag with
// pictures left in the line, once; the others wait their turn. The
// picked ones are fed when asked.
func (d *Describe) feedAsks(ctx context.Context) {
	d.asks.mu.Lock()
	var head *ask
	for _, a := range d.asks.all {
		if a.open() && !a.picked() && len(a.Left) > 0 {
			head = a
			break
		}
	}
	if head == nil || head.fed {
		d.asks.mu.Unlock()
		return
	}
	head.fed = true
	files := slices.Clone(head.Left)
	d.asks.mu.Unlock()
	if err := d.ensureCaptions(ctx, files, c.PriorityAsked); err != nil {
		describeLog.Error("the pictures asked for", "err", err)
		d.asks.mu.Lock()
		head.fed = false
		d.asks.mu.Unlock()
	}
}

// asksDescribed takes described (or failed for good) files off the asks:
// each counts as done, a failed one with its failure. An ask with none
// left ends, unless it follows a folder.
func (d *Describe) asksDescribed(files []c.FileID, failed bool) {
	gone := map[c.FileID]bool{}
	for _, f := range files {
		gone[f] = true
	}
	changed := false
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		if a.open() && takeOff(a, gone, failed) {
			changed = true
		}
	}
	d.asks.mu.Unlock()
	if changed {
		d.asksChanged(context.Background())
	}
}

// takeOff takes the files off an ask's left ones, and ends it once none
// is left; it says whether any was on it. The lock is held.
func takeOff(a *ask, gone map[c.FileID]bool, failed bool) bool {
	n := len(a.Left)
	a.Left = slices.DeleteFunc(a.Left, func(f c.FileID) bool { return gone[f] })
	took := n - len(a.Left)
	a.Done += took
	if failed {
		a.Failed += took
	}
	if len(a.Left) == 0 && !a.Scope.Follow {
		a.Ended = true
	}
	return took > 0
}

// settleAsks takes off the asks in the line the files that have no
// pending or running job of the model left: described, failed for good,
// or gone. Called when the jobs ran out.
func (d *Describe) settleAsks(ctx context.Context) {
	role, ok := d.roles().Captioner()
	if !ok {
		return
	}
	left := d.fedLeft()
	if len(left) == 0 {
		return
	}
	jobs, err := d.lib.JobsFor(ctx, c.JobDescribe, left)
	if err != nil {
		describeLog.Error("the asks' jobs", "err", err)
		return
	}
	waiting, failed := map[c.FileID]bool{}, []c.FileID{}
	for _, j := range jobs {
		if j.Producer != c.ProducerCaptioner || j.Model != role.Info().ID {
			continue
		}
		if j.State == c.JobFailed {
			failed = append(failed, j.File)
		} else {
			waiting[j.File] = true
		}
	}
	d.asksDescribed(failed, true)
	failedSet := conv.Set(failed)
	d.asksDescribed(slices.DeleteFunc(left, func(f c.FileID) bool { return waiting[f] || failedSet[f] }), false)
}

// fedLeft are the files left of the asks in the line.
func (d *Describe) fedLeft() []c.FileID {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	var out []c.FileID
	for _, a := range d.asks.all {
		if a.open() && a.fed {
			out = append(out, a.Left...)
		}
	}
	return out
}

// CancelAsk takes an ask's pictures not described yet out of the line,
// those no other ask has; what is described stays. ok is false for an ask
// that is not open.
func (d *Describe) CancelAsk(ctx context.Context, id int64) (bool, error) {
	d.asks.mu.Lock()
	i := slices.IndexFunc(d.asks.all, func(a *ask) bool { return a.ID == id && a.open() })
	if i < 0 {
		d.asks.mu.Unlock()
		return false, nil
	}
	left := d.asks.all[i].Left
	d.asks.all = slices.Delete(d.asks.all, i, i+1)
	others := map[c.FileID]bool{}
	for _, a := range d.asks.all {
		for _, f := range a.Left {
			others[f] = a.open()
		}
	}
	d.asks.mu.Unlock()
	drop := slices.DeleteFunc(slices.Clone(left), func(f c.FileID) bool { return others[f] })
	defer d.asksChanged(ctx)
	if role, ok := d.roles().Captioner(); ok && len(drop) > 0 {
		info := role.Info()
		if _, err := d.lib.CancelJobs(ctx, c.JobDescribe, info.Producer, info.ID, drop); err != nil {
			return true, err
		}
	}
	d.unpick(drop...)
	return true, nil
}

// followNew adds the files that just arrived in a followed folder to its
// ask: its new pictures are described as they arrive.
func (d *Describe) followNew(ctx context.Context, files []c.FileID) error {
	follows := d.followed()
	if len(follows) == 0 || len(files) == 0 {
		return nil
	}
	rows, err := d.lib.Files(ctx, files)
	if err != nil {
		return err
	}
	paths := dirPaths{lib: d.lib, seen: map[c.DirID]string{}}
	added := map[int64][]c.FileID{}
	for _, f := range rows {
		dir, err := paths.of(ctx, f.Dir)
		if err != nil {
			return err
		}
		for _, a := range follows {
			if inAsk(a, f.Dir, dir) {
				added[a.ID] = append(added[a.ID], f.ID)
			}
		}
	}
	return d.addToAsks(ctx, added)
}

// followed are the open asks that follow a folder, as they are now.
func (d *Describe) followed() []ask {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	var out []ask
	for _, a := range d.asks.all {
		if a.open() && a.Scope.Follow && a.Scope.Kind == api.ScopeDir {
			out = append(out, *a)
		}
	}
	return out
}

// inAsk says a file's folder is the ask's folder, or below it when the
// ask takes the subfolders.
func inAsk(a ask, dir c.DirID, path string) bool {
	if dir == c.DirID(a.Scope.Dir) {
		return true
	}
	return a.Scope.Below && c.Within(path, a.Name)
}

// addToAsks adds the decodable files to the asks, by ID, and has the
// first in the line fed again.
func (d *Describe) addToAsks(ctx context.Context, added map[int64][]c.FileID) error {
	if len(added) == 0 {
		return nil
	}
	for id, files := range added {
		files, err := d.decodable(ctx, files)
		if err != nil {
			return err
		}
		d.asks.mu.Lock()
		if i := slices.IndexFunc(d.asks.all, func(a *ask) bool { return a.ID == id }); i >= 0 {
			a := d.asks.all[i]
			a.Left, a.Total, a.fed = append(a.Left, files...), a.Total+len(files), false
		}
		d.asks.mu.Unlock()
	}
	d.asksChanged(ctx)
	return nil
}

// unnamed is an ask's or a line's name left out while its folder is hidden.
func (d *Describe) unnamed(name string) string {
	if d.Hides != nil && d.Hides(name) {
		return ""
	}
	return name
}

// AsksNow are the asks as the Queue lists them, the first asked first.
func (d *Describe) AsksNow() []api.DescribeAsk {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	out := make([]api.DescribeAsk, 0, len(d.asks.all))
	for _, a := range d.asks.all {
		scope := a.Scope
		scope.Files = []int64{}
		out = append(out, api.DescribeAsk{
			ID: a.ID, Scope: scope, Name: d.unnamed(a.Name), AskedMs: a.AskedMs, Total: a.Total,
			Done: a.Done, Failed: a.Failed, Seconds: d.seconds(len(a.Left)), State: askState(a),
		})
	}
	return out
}

// askState is an ask's state in the Queue's words.
func askState(a *ask) string {
	switch {
	case a.Ended:
		return api.AskDone
	case len(a.Left) == 0:
		return api.AskFollowing
	case a.fed:
		return api.AskWorking
	}
	return api.AskWaiting
}

// seconds is about how long n descriptions take at the pace seen.
func (d *Describe) seconds(n int) int {
	if n == 0 {
		return 0
	}
	per, ok := d.pace.of(c.JobDescribe)
	if !ok {
		per = askSeconds
	}
	return max(1, int(math.Ceil(per*float64(n))))
}

// askedNow is the describe line's Now while asks are open: how many, the
// first's name, and the done and total of their pictures.
func (d *Describe) askedNow() (now api.JobNow, done, total int, ok bool) {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, a := range d.asks.all {
		if !a.open() || len(a.Left) == 0 {
			continue
		}
		if now.Count == 0 {
			now = api.JobNow{Code: api.NowAsked, Path: d.unnamed(a.Name)}
		}
		now.Count++
		done, total = done+a.Done, total+a.Total
	}
	now.Done = done
	return now, done, total, now.Count > 0
}

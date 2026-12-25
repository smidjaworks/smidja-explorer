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
// new pictures join it as they arrive. An ask's jobs are of the model in
// use: another model's are made when it takes the role. A picture whose
// new-file claim has not settled gets no job yet (ADR 0043): it stays in
// its ask, which stands aside (stalled) once it has no other, and gets its
// job when the claim settles.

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
	fedFor  string            // the model its jobs in the line are of; "" for none
	stalled bool              // every picture left waits for its new-file claim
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

// waits says the ask has pictures left the line can take.
func (a *ask) waits() bool { return a.open() && !a.stalled && len(a.Left) > 0 }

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
		a.fedFor = role.Info().ID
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

// feedAsks puts in the line, once for the model in use, the jobs of the
// picked asks (made when asked, and again after a restart or for another
// model) and of the first ask of a folder or a tag with pictures left; the
// others wait their turn.
func (d *Describe) feedAsks(ctx context.Context) {
	role, ok := d.roles().Captioner()
	if !ok {
		return
	}
	model := role.Info().ID
	for _, a := range d.toFeed(model) {
		d.asks.mu.Lock()
		a.fedFor = model
		files, priority := slices.Clone(a.Left), a.priority()
		d.asks.mu.Unlock()
		if err := d.ensureCaptions(ctx, files, priority); err != nil {
			describeLog.Error("the pictures asked for", "err", err)
			d.asks.mu.Lock()
			a.fedFor = ""
			d.asks.mu.Unlock()
		}
	}
}

// toFeed are the asks whose turn it is and whose jobs are not of the
// model.
func (d *Describe) toFeed(model string) []*ask {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	var out []*ask
	head := false
	for _, a := range d.asks.all {
		if !a.waits() || (!a.picked() && head) {
			continue
		}
		head = head || !a.picked()
		if a.fedFor != model {
			out = append(out, a)
		}
	}
	return out
}

// priority is the priority of the ask's jobs.
func (a *ask) priority() c.Priority {
	if a.picked() {
		return c.PrioritySelection
	}
	return c.PriorityAsked
}

// RolesChanged says the models in their roles changed: the jobs of a
// description model that left its role are gone, so the asks they were of
// are fed again.
func (d *Describe) RolesChanged() {
	model := ""
	if role, ok := d.roles().Captioner(); ok {
		model = role.Info().ID
	}
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		if a.fedFor != model {
			a.fedFor = ""
		}
	}
	d.asks.mu.Unlock()
	d.Kick()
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
// or gone. Those without one because their new-file claim has not settled
// stay. None of them is waited for as picked any more. Called when the
// jobs ran out.
func (d *Describe) settleAsks(ctx context.Context) {
	role, ok := d.roles().Captioner()
	if !ok {
		return
	}
	model := role.Info().ID
	left := d.fedLeft(model)
	if len(left) == 0 {
		return
	}
	unsettled, err := d.lib.Unsettled(ctx, left) // before the jobs: one settled since has its job made
	if err != nil {
		describeLog.Error("the asks' new files", "err", err)
		return
	}
	waiting, failed, err := d.captionJobs(ctx, model, left)
	if err != nil {
		describeLog.Error("the asks' jobs", "err", err)
		return
	}
	if held, err := d.holdsRole(ctx, role.Name, model); err != nil || !held {
		return // its jobs went with the role: RolesChanged has the asks fed again
	}
	d.asksDescribed(failed, true)
	stay, failedSet := conv.Set(unsettled), conv.Set(failed)
	d.asksDescribed(slices.DeleteFunc(slices.Clone(left), func(f c.FileID) bool {
		return waiting[f] || failedSet[f] || stay[f]
	}), false)
	d.unpick(slices.DeleteFunc(left, func(f c.FileID) bool { return waiting[f] })...)
	d.stallAsks(ctx, model, stay)
}

// captionJobs are which of the files have a job of the description model
// waiting or running, and those whose job failed for good.
func (d *Describe) captionJobs(ctx context.Context, model string, files []c.FileID) (waiting map[c.FileID]bool, failed []c.FileID, err error) {
	jobs, err := d.lib.JobsFor(ctx, c.JobDescribe, files)
	waiting = map[c.FileID]bool{}
	for _, j := range jobs {
		switch {
		case j.Producer != c.ProducerCaptioner || j.Model != model:
		case j.State == c.JobFailed:
			failed = append(failed, j.File)
		default:
			waiting[j.File] = true
		}
	}
	return waiting, failed, err
}

// holdsRole says whether the model is still the one the library has in the
// role: the registry follows a change only after the store made it.
func (d *Describe) holdsRole(ctx context.Context, name c.ModelRole, model string) (bool, error) {
	slots, err := d.lib.Roles(ctx)
	return c.ActiveIn(slots, name) == model, err
}

// stallAsks has the asks in the line with only pictures left whose claim
// has not settled stand aside, and feeds the next.
func (d *Describe) stallAsks(ctx context.Context, model string, unsettled map[c.FileID]bool) {
	if len(unsettled) == 0 {
		return
	}
	stalled := false
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		if a.waits() && a.fedFor == model && !slices.ContainsFunc(a.Left, func(f c.FileID) bool { return !unsettled[f] }) {
			a.stalled, stalled = true, true
		}
	}
	d.asks.mu.Unlock()
	if stalled {
		d.feedAsks(ctx)
		d.Jobs.Changed()
		d.jobLoop.Kick()
	}
}

// claimedInAsks gives files whose new-file claim just settled the jobs the
// asks they are in could not make.
func (d *Describe) claimedInAsks(ctx context.Context, files []c.FileID) error {
	role, inUse := d.roles().Captioner()
	settled := conv.Set(files)
	jobs := map[c.Priority][]c.FileID{}
	found := false
	d.asks.mu.Lock()
	for _, a := range d.asks.all {
		i := slices.IndexFunc(a.Left, func(f c.FileID) bool { return settled[f] })
		if !a.open() || i < 0 {
			continue
		}
		a.stalled, found = false, true
		if inUse && a.fedFor == role.Info().ID {
			for _, f := range a.Left[i:] {
				if settled[f] {
					jobs[a.priority()] = append(jobs[a.priority()], f)
				}
			}
		}
	}
	d.asks.mu.Unlock()
	if !found {
		return nil
	}
	defer d.jobLoop.Kick()
	d.Jobs.Changed()
	for priority, fs := range jobs {
		if err := d.ensureCaptions(ctx, fs, priority); err != nil {
			d.unfeed(settled)
			return err
		}
	}
	return nil
}

// unfeed has the asks with any of the files fed again.
func (d *Describe) unfeed(files map[c.FileID]bool) {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, a := range d.asks.all {
		if slices.ContainsFunc(a.Left, func(f c.FileID) bool { return files[f] }) {
			a.fedFor = ""
		}
	}
}

// fedLeft are the files left of the asks in the line with the model's jobs.
func (d *Describe) fedLeft(model string) []c.FileID {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	var out []c.FileID
	for _, a := range d.asks.all {
		if a.waits() && a.fedFor == model {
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
			has := conv.Set(a.Left) // asked for before its claim settled
			files = slices.DeleteFunc(files, func(f c.FileID) bool { return has[f] })
			if len(files) > 0 {
				a.Left, a.Total = append(a.Left, files...), a.Total+len(files)
				a.fedFor, a.stalled = "", false
			}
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
	case a.fedFor != "" && !a.stalled:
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
		if !a.waits() {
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

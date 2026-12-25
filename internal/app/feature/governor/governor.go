package governor

import (
	"context"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"

	c "reflib/internal/contracts"
)

// The governor's timing: how often it looks, and by default how long a
// full-screen program must be gone before the work resumes, so a game's
// loading screens do not start it again. All but Every are the
// defaults of limits the owner may change (DefaultLimits).
const (
	Every = 2 * time.Second
	Quiet = 2 * time.Minute
	// RunNowAtMost is the longest "Run now" lasts (ADR 0047 §12).
	RunNowAtMost = 2 * time.Hour
	// modelHeadroomMB is the card's memory a model leaves free when it loads.
	modelHeadroomMB = 1024
)

// The reasons heavy work is held for in phase 4, as
// api.BackgroundState.Reason names them; a listed program is
// ReasonProgram followed by its name.
const (
	ReasonGPU         = api.ReasonGPUBusy   // other programs use the card
	ReasonHours       = api.ReasonSchedule  // outside the set hours
	ReasonManual      = api.ReasonManual    // "Only when I say", and the owner has not said
	ReasonProgram     = api.ReasonProgram   // a program of the list runs
	ReasonGPUCheck    = api.ReasonGPUCheck  // a short hold to read the whole card while the worker is idle
	ReasonModelMemory = api.ReasonGPUMemory // the card has too little memory free for the model
)

// Governor decides, per class of work, whether background work may run
// (ADR 0021, ADR 0047 §12). Light work (thumbnails, listing, origins) is
// held for a full-screen program, on battery and by "Pause for an hour";
// heavy work (the models) also for other programs' use of the card, a
// listed program, the set hours and "Only when I say", unless "Run now".
// What is on screen always runs. The zero value is not usable; call
// NewGovernor.
type Governor struct {
	plat c.Machine
	own  func() []int        // the app's processes, left out of what is measured
	hold func(reason string) // Backlog.Hold: the light work's hold

	// FreeCard frees the card when heavy work becomes held: every model
	// unloaded and the worker restarted without the runtime, which ends its
	// CUDA context (ADR 0047 §12). It is the worker host's; nil until that
	// is wired. It may wait a long time for the batch in flight, so it runs
	// on a goroutine of its own (cardFreeing), one at a time, after the
	// hold was told; ctx ends when the work resumes and at Stop, and with
	// it the wait.
	FreeCard func(ctx context.Context)
	// ModelBusy says the worker is doing model work now. Only a card read
	// as a whole needs it, to tell the app's use from the others'; nil
	// counts as idle.
	ModelBusy func() bool

	// Clock is the governor's time, time.Now; a test sets its own.
	Clock func() time.Time

	// The full-screen and battery holds of phase 1a: step's.
	reason string    // the hold now, or empty
	clear  time.Time // when its signal ended, while waiting to resume

	mu     sync.Mutex
	pauses Pauses          // the switches of the settings
	rules  BackgroundRules // the heavy work's mode, hours and programs
	limits limits          // the numbers of the settings

	state sync.Mutex
	// telling keeps one decision and its announcement together, so two
	// changes are told in the order they were decided; what is told must
	// not change the overrides again on its goroutine.
	telling  sync.Mutex
	sig      signals
	gpu      gpuWatch
	card     c.GPUUsage // the last reading, MemFreeMB -1 when none
	readable bool       // the last look read the card
	runUntil time.Time  // "Run now": heavy work past its own holds
	// holdsUntil is when all work stops running past a full-screen program
	// and the battery, as the owner chose after the question of "Resume
	// now" or "Run now" (ADR 0021). It lifts no hold of heavy work's own.
	holdsUntil time.Time
	pauseTill  time.Time // "Pause for an hour"
	light      string    // why light work is held now, or empty
	heavy      string    // why heavy work is held now, or empty
	listeners  []func(c.WorkClass, c.Allowance, string)
	inForce    inForce  // the owner's override in force at the last decision
	overrides  []func() // told when the override in force changes

	freeing cardFreeing // FreeCard running beside the looks

	// Periodic is the looking: at the machine at once, then every
	// governorEvery until Stop.
	job.Periodic
}

var _ c.Governor = (*Governor)(nil)

// signals are what the last look found.
type signals struct {
	base     string // a full-screen program or the battery, from step
	program  string // a listed program running, as the owner named it
	gpuBusy  bool
	checking bool // the whole card is being read while the worker idles
}

func NewGovernor(plat c.Machine, own func() []int, hold func(reason string)) *Governor {
	g := &Governor{
		plat: plat, own: own, hold: hold, Clock: time.Now,
		pauses: DefaultPauses, rules: DefaultBackgroundRules, limits: limits(DefaultLimits),
		card: c.GPUUsage{MemFreeMB: -1},
	}
	g.Periodic = job.NewPeriodic(job.KindGovernor, 0, Every, func(context.Context) { g.Look(g.Clock()) })
	return g
}

// SetPauses changes which signals hold the work; the next look follows
// them. It reports whether they changed.
func (g *Governor) SetPauses(p Pauses) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	changed := g.pauses != p
	g.pauses = p
	return changed
}

// SetRules changes the heavy work's mode, hours and programs; the next
// look follows them. It reports whether they changed.
func (g *Governor) SetRules(r BackgroundRules) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	changed := !r.Equal(g.rules)
	g.rules = r
	return changed
}

// SetLimits changes the governor's numbers; the next look follows them,
// and a "Run now" in force is held to the new limit at once. It reports
// whether they changed.
func (g *Governor) SetLimits(l api.BackgroundLimits) bool {
	g.mu.Lock()
	changed := g.limits != limits(l)
	g.limits = limits(l)
	g.mu.Unlock()
	if changed {
		g.override(func(now time.Time) {
			end := now.Add(limits(l).runNow())
			if g.runUntil.After(end) {
				g.runUntil = end
			}
			if g.holdsUntil.After(end) {
				g.holdsUntil = end
			}
		})
	}
	return changed
}

// limitsNow are the numbers now.
func (g *Governor) limitsNow() limits {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.limits
}

// Limits are the limits the governor holds the work to now.
func (g *Governor) Limits() api.BackgroundLimits { return api.BackgroundLimits(g.limitsNow()) }

// Switches are the switches now.
func (g *Governor) Switches() Pauses {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.pauses
}

// Rules are the heavy work's rules now.
func (g *Governor) Rules() BackgroundRules {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.rules
}

// Allow says whether work of a class may run now, and if not, why.
func (g *Governor) Allow(class c.WorkClass) (c.Allowance, string) {
	g.state.Lock()
	defer g.state.Unlock()
	return allowance(g.reasonOf(class))
}

// reasonOf is why a class is held now, or empty. The caller holds state.
func (g *Governor) reasonOf(class c.WorkClass) string {
	switch class {
	case c.WorkLight:
		return g.light
	case c.WorkHeavy:
		return g.heavy
	}
	return ""
}

// allowance is the allowance of a hold's reason.
func allowance(reason string) (c.Allowance, string) {
	if reason == "" {
		return c.AllowRun, ""
	}
	return c.AllowPaused, reason
}

// OnChange adds fn to what is told when a class's allowance changes.
func (g *Governor) OnChange(fn func(c.WorkClass, c.Allowance, string)) {
	g.state.Lock()
	defer g.state.Unlock()
	g.listeners = append(g.listeners, fn)
}

// OnOverride adds fn to what is told when the owner's override in force
// changes: set, ended, or run out.
func (g *Governor) OnOverride(fn func()) {
	g.state.Lock()
	defer g.state.Unlock()
	g.overrides = append(g.overrides, fn)
}

// RunNow lets heavy work run for d, at most the run-now limit, whatever
// the card, the program list, the hours and the mode say; not for a
// full-screen program or on battery. It ends a pause.
func (g *Governor) RunNow(d time.Duration) {
	most := g.limitsNow().runNow()
	g.override(func(now time.Time) {
		g.runUntil = now.Add(min(d, most))
		g.pauseTill = time.Time{}
	})
}

// RunNowPastHolds is "Run now" for the run-now limit that also lets all
// work run past a full-screen program and the battery until the limit,
// after the owner said yes to the question (ADR 0021). It ends a pause.
func (g *Governor) RunNowPastHolds() {
	most := g.limitsNow().runNow()
	g.override(func(now time.Time) {
		g.runUntil, g.holdsUntil = now.Add(most), now.Add(most)
		g.pauseTill = time.Time{}
	})
}

// ResumeNow is the governor's part of "Resume now" on a paused kind: it
// ends a pause, and with pastHolds lets all work run past a full-screen
// program and the battery until the run-now limit (ADR 0021). It lifts
// none of heavy work's own holds: that is "Run now".
func (g *Governor) ResumeNow(pastHolds bool) {
	most := g.limitsNow().runNow()
	g.override(func(now time.Time) {
		g.pauseTill = time.Time{}
		if pastHolds {
			g.holdsUntil = now.Add(most)
		}
	})
}

// PauseFor holds all background work for d ("Pause for an hour"); it ends
// "Run now" and the run past the holds. d of 0 ends the pause.
func (g *Governor) PauseFor(d time.Duration) {
	g.override(func(now time.Time) {
		g.pauseTill = now.Add(d)
		g.runUntil, g.holdsUntil = time.Time{}, time.Time{}
	})
}

// EndRunNow ends "Run now" and the run past the holds (Stop), leaving a
// pause as it is.
func (g *Governor) EndRunNow() {
	g.override(func(time.Time) { g.runUntil, g.holdsUntil = time.Time{}, time.Time{} })
}

// ModelsDrained ends "Run now" once the model work ran out: the
// scheduler's call. A run past the holds goes on until its limit, for
// the light work it was asked for.
func (g *Governor) ModelsDrained() {
	g.override(func(time.Time) { g.runUntil = time.Time{} })
}

// EndPause ends "Pause for an hour" early (Resume), leaving "Run now" as
// it is.
func (g *Governor) EndPause() {
	g.override(func(time.Time) { g.pauseTill = time.Time{} })
}

// override changes the owner's overrides and decides again at once.
func (g *Governor) override(set func(now time.Time)) {
	g.telling.Lock()
	defer g.telling.Unlock()
	now := g.Clock()
	g.state.Lock()
	set(now)
	changes := g.decide(now)
	g.state.Unlock()
	g.announce(changes)
}

// inForce is the owner's override in force: "Pause for an hour" or "Run
// now" (an Override constant, or empty), whether all work runs past a
// full-screen program and the battery, when the first of them ends, and
// the hold it runs the work past now (a reason, or empty).
type inForce struct {
	override string
	holds    bool
	until    time.Time
	past     string
}

// overrideAt is the owner's override in force at now. The caller holds
// state.
func (g *Governor) overrideAt(now time.Time) inForce {
	holds := now.Before(g.holdsUntil)
	var in inForce
	switch {
	case now.Before(g.pauseTill):
		return inForce{override: api.OverridePause, until: g.pauseTill}
	case now.Before(g.runUntil):
		in = inForce{override: api.OverrideRunNow, holds: holds, until: g.runUntil}
	case holds:
		in = inForce{holds: true, until: g.holdsUntil}
	}
	in.past = g.pastAt(now, in)
	return in
}

// pastAt is the hold an override runs the work past now: a full-screen
// program or the battery while it runs past them, else with "Run now"
// heavy work's own hold, not the short check of the card; empty for none.
// The caller holds state.
func (g *Governor) pastAt(now time.Time, in inForce) string {
	if in.holds && g.sig.base != "" {
		return g.sig.base
	}
	if in.override != api.OverrideRunNow {
		return ""
	}
	if own := g.ownHeavyReason(now); own != ReasonGPUCheck {
		return own
	}
	return ""
}

// Fill adds the heavy work's hold and mode and the owner's override to a
// state of the background work (board 6).
func (g *Governor) Fill(st *api.BackgroundState) {
	now := g.Clock()
	g.state.Lock()
	defer g.state.Unlock()
	if g.heavy != "" {
		st.Heavy, st.HeavyReason = api.BackgroundPaused, g.heavy
	} else if st.Heavy == api.BackgroundPaused {
		st.HeavyReason = st.Reason
	}
	st.Mode = g.Rules().Mode
	if st.Mode == ModeManual && !slices.Contains(st.PausedKinds, api.JobDescribe) {
		st.PausedKinds = slices.Sorted(slices.Values(append(slices.Clone(st.PausedKinds), api.JobDescribe)))
	}
	in := g.overrideAt(now)
	st.Override, st.OverrideHolds, st.OverriddenReason, st.UntilMs = in.override, in.holds, in.past, 0
	if !in.until.IsZero() {
		st.UntilMs = in.until.UnixMilli()
	}
}

// Reading is the last reading of the card, for the settings.
func (g *Governor) Reading() api.GPUReading {
	g.state.Lock()
	defer g.state.Unlock()
	if !g.readable {
		return api.GPUReading{OthersPct: -1, OthersEncPct: -1, MemFreeMB: -1, MemTotalMB: -1}
	}
	u := g.card
	return api.GPUReading{
		Readable: true, Source: u.Source, OthersPct: u.OthersPct, OthersEncPct: u.OthersEncPct,
		MemFreeMB: u.MemFreeMB, MemTotalMB: u.MemTotalMB,
	}
}

// MemoryOf is a process's dedicated memory on the card at the last
// reading, in MB: a model server's (board 84); -1 when not known.
func (g *Governor) MemoryOf(pid int) int {
	g.state.Lock()
	defer g.state.Unlock()
	if mb, ok := g.card.ProcMemMB[pid]; ok && g.readable && pid != 0 {
		return mb
	}
	return -1
}

// CanLoad says whether a model needing needMB of the card's memory may
// load: only with the headroom limit more free. Memory not known lets it
// load.
func (g *Governor) CanLoad(needMB int) (bool, string) {
	headroom := g.limitsNow().ModelHeadroomMB
	g.state.Lock()
	defer g.state.Unlock()
	if g.card.MemFreeMB < 0 || g.card.MemFreeMB >= needMB+headroom {
		return true, ""
	}
	return false, ReasonModelMemory
}

// reading is one look at the machine.
type reading struct {
	act      c.Activity
	card     c.GPUUsage
	cardErr  error
	programs []string
	busy     bool
}

// Stop ends the looks and the freeing of the card, and waits for both.
func (g *Governor) Stop() {
	g.Periodic.Stop() // first: a look under way may still free the card
	g.freeing.life.Stop()
}

// Halt ends both without waiting; Stop waits.
func (g *Governor) Halt() {
	g.Periodic.Halt()
	g.freeing.life.Halt()
}

// Look reads the machine once and holds or releases the work.
func (g *Governor) Look(now time.Time) {
	r, err := g.read()
	if err != nil {
		logger.Error("read the machine", "err", err)
		return
	}
	g.telling.Lock()
	defer g.telling.Unlock()
	g.state.Lock()
	g.observe(r, now)
	changes := g.decide(now)
	g.state.Unlock()
	g.announce(changes)
}

// read asks the platform for everything a look needs. The card and the
// programs are optional: without them, only their holds are missing.
func (g *Governor) read() (reading, error) {
	var r reading
	var err error
	if r.act, err = g.plat.Activity(g.own()); err != nil {
		return r, err
	}
	r.card, r.cardErr = g.plat.GPUUsage(g.own())
	if len(g.Rules().Programs) > 0 {
		r.programs, _ = g.plat.RunningPrograms()
	}
	r.busy = g.ModelBusy != nil && g.ModelBusy()
	return r, nil
}

// observe turns a reading into the signals. The caller holds state.
func (g *Governor) observe(r reading, now time.Time) {
	g.sig.base, _ = g.step(r.act, now)
	g.sig.gpuBusy, g.sig.checking = g.gpu.step(r.card, r.cardErr, r.busy, now, g.limitsNow())
	g.sig.program = g.Rules().listed(r.programs)
	g.card, g.readable = c.GPUUsage{MemFreeMB: -1}, r.cardErr == nil
	if r.cardErr == nil {
		g.card = r.card
	}
}

// step decides the hold from what the machine does now. A battery hold ends
// as soon as the power is back; a full-screen one the quiet limit after
// the program left. A signal whose switch is off holds nothing, and
// turning the switch off ends its hold at once.
func (g *Governor) step(a c.Activity, now time.Time) (string, bool) {
	p, quiet := g.Switches(), g.limitsNow().quiet()
	a.OnBattery = a.OnBattery && p.Battery
	a.FullScreenBusy = a.FullScreenBusy && p.FullScreen
	next := ""
	switch {
	case a.OnBattery:
		next = api.ReasonBattery
	case a.FullScreenBusy:
		next = api.ReasonGame
	case g.reason == api.ReasonGame && p.FullScreen:
		if g.clear.IsZero() {
			g.clear = now
		}
		if now.Sub(g.clear) < quiet {
			next = api.ReasonGame
		}
	}
	if next != api.ReasonGame || a.FullScreenBusy {
		g.clear = time.Time{}
	}
	changed := next != g.reason
	g.reason = next
	return next, changed
}

// change is a class whose hold changed, and from what; or, with no
// class, the override in force, with its listeners.
type change struct {
	class      c.WorkClass
	from, to   string
	listeners  []func(c.WorkClass, c.Allowance, string)
	overrides  []func()
	isOverride bool
}

// decide holds or releases each class from the signals and the owner's
// overrides, and returns what changed. The caller holds state.
func (g *Governor) decide(now time.Time) []change {
	base := g.baseAt(now)
	light, heavy := base, g.heavyReason(now, base)
	if now.Before(g.pauseTill) {
		light, heavy = api.ReasonUserPause, api.ReasonUserPause
	}
	var out []change
	if light != g.light {
		out = append(out, change{class: c.WorkLight, from: g.light, to: light, listeners: g.listeners})
		g.light = light
	}
	if heavy != g.heavy {
		out = append(out, change{class: c.WorkHeavy, from: g.heavy, to: heavy, listeners: g.listeners})
		g.heavy = heavy
	}
	if in := g.overrideAt(now); in != g.inForce {
		out = append(out, change{overrides: g.overrides, isOverride: true})
		g.inForce = in
	}
	return out
}

// baseAt is the full-screen or battery hold at now: none while the owner
// runs the work past them. The caller holds state.
func (g *Governor) baseAt(now time.Time) string {
	if now.Before(g.holdsUntil) {
		return ""
	}
	return g.sig.base
}

// heavyReason is why heavy work is held, apart from a pause: the light
// work's holds (base) first, then, unless "Run now", the heavy work's own.
func (g *Governor) heavyReason(now time.Time, base string) string {
	if base != "" {
		return base
	}
	if now.Before(g.runUntil) {
		return ""
	}
	return g.ownHeavyReason(now)
}

// ownHeavyReason is heavy work's own hold, as if no "Run now" were in
// force: the mode, a listed program, a busy card, the hours, the short
// check of the card; empty for none. The caller holds state.
func (g *Governor) ownHeavyReason(now time.Time) string {
	rules := g.Rules()
	switch {
	case rules.Mode == ModeManual:
		return ReasonManual
	case g.sig.program != "":
		return ReasonProgram + g.sig.program
	case g.sig.gpuBusy && g.Switches().GPU:
		return ReasonGPU
	case rules.Mode == ModeScheduled && !rules.inHours(now):
		return ReasonHours
	case g.sig.checking:
		return ReasonGPUCheck
	}
	return ""
}

// announce tells the backlog and the listeners what changed, then has the
// card freed when heavy work became held, but not for the short check of
// the whole card, between batches; work that resumes ends a freeing that
// still waits. The caller holds telling, so the freeing is begun and ended
// in the order of the decisions, and nothing here waits for it.
func (g *Governor) announce(changes []change) {
	for _, ch := range changes {
		if ch.isOverride {
			for _, fn := range ch.overrides {
				fn()
			}
			continue
		}
		logger.Info("background work", "class", className(ch.class), "state", describe(ch.to))
		if ch.class == c.WorkLight && g.hold != nil {
			g.hold(ch.to)
		}
		a, reason := allowance(ch.to)
		for _, fn := range ch.listeners {
			fn(ch.class, a, reason)
		}
		switch {
		case ch.class != c.WorkHeavy || g.FreeCard == nil:
		case freesCard(ch.from, ch.to):
			g.freeing.begin(g.FreeCard)
		case ch.to == "":
			g.freeing.end()
		}
	}
}

// freesCard says whether a change of the heavy work's hold frees the card:
// from running, or from the short check, to a real hold.
func freesCard(from, to string) bool {
	return to != "" && to != ReasonGPUCheck && (from == "" || from == ReasonGPUCheck)
}

func className(class c.WorkClass) string {
	if class == c.WorkHeavy {
		return "heavy background"
	}
	return "background"
}

func describe(reason string) string {
	if reason == "" {
		return "resumed"
	}
	return "held: " + reason
}

package app

import (
	"context"
	"log"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The settings of "Background work" (ADR 0021): which of the governor's
// signals hold the work, from phase 1a; and the heavy work's mode, set
// hours and program list, from phase 4 (ADR 0047 §12).

// Pauses says which signals hold the background work.
type Pauses struct {
	FullScreen bool `json:"fullScreen"` // a full-screen program is in front
	Battery    bool `json:"battery"`    // the machine runs on battery
}

// DefaultPauses are the switches until the owner changes them: both on.
var DefaultPauses = Pauses{FullScreen: true, Battery: true}

// keyPauses is the key of the switches.
const keyPauses = "backgroundPauses"

// storedPauses are the stored switches, or the defaults when none are
// stored or what is stored does not parse.
func storedPauses(ctx context.Context, store c.SettingsStore) (Pauses, error) {
	return readSettingOr(ctx, store, keyPauses, DefaultPauses)
}

// pausesIn is what the UI asks for.
func pausesIn(next api.SettingsDTO) Pauses {
	return Pauses{FullScreen: next.PauseFullScreen, Battery: next.PauseOnBattery}
}

// pausesOut adds the switches to what the UI gets.
func pausesOut(s *api.SettingsDTO, p Pauses) {
	s.PauseFullScreen, s.PauseOnBattery = p.FullScreen, p.Battery
}

// LoadPauses hands the stored switches and rules to the governor. Call it
// at start, once Governor is set.
func (k *Core) LoadPauses(ctx context.Context) error {
	p, err := storedPauses(ctx, k.Lib)
	r, rerr := storedBackgroundRules(ctx, k.Lib)
	if k.Governor != nil {
		k.Governor.SetPauses(p)
		k.Governor.SetRules(r)
	}
	if err != nil {
		return err
	}
	return rerr
}

// putPauses stores the switches and hands them to the governor, which
// follows them at its next look.
func (k *Core) putPauses(ctx context.Context, next api.SettingsDTO) error {
	p := pausesIn(next)
	if err := k.put(ctx, keyPauses, p); err != nil {
		return err
	}
	if k.Governor != nil && k.Governor.SetPauses(p) {
		log.Printf("governor: pause for a full-screen program %v, on battery %v", p.FullScreen, p.Battery)
	}
	return nil
}

// The modes of the heavy work, the values of contracts.Settings.BackgroundMode.
const (
	ModeAuto      = "auto"      // whenever the card and the programs allow
	ModeScheduled = "scheduled" // set hours: only inside them
	ModeManual    = "manual"    // "Only when I say": only after "Run now"
)

// BackgroundRules are the heavy work's settings of phase 4: its mode, the
// set hours and the program list.
type BackgroundRules struct {
	Mode string `json:"mode"`
	// Hours are the start and end hour, local time, of ModeScheduled; the
	// end is not inside them, and an end before the start runs across
	// midnight. The same hour twice is the whole day.
	Hours [2]int `json:"hours"`
	// Programs hold heavy work while one of them runs: file names, with or
	// without ".exe", in any case.
	Programs []string `json:"programs"`
}

// DefaultBackgroundRules are the rules until the owner changes them: no
// set hours (01:00 to 07:00 once turned on) and no programs.
var DefaultBackgroundRules = BackgroundRules{Mode: ModeAuto, Hours: [2]int{1, 7}}

// keyBackgroundRules is the key of the rules.
const keyBackgroundRules = "backgroundRules"

// storedBackgroundRules are the stored rules made sound, or the defaults
// when none are stored or what is stored does not parse.
func storedBackgroundRules(ctx context.Context, store c.SettingsStore) (BackgroundRules, error) {
	r, err := readSettingOr(ctx, store, keyBackgroundRules, DefaultBackgroundRules)
	return r.sound(), err
}

// PutBackgroundRules stores the heavy work's rules and hands them to the
// governor, which follows them at its next look.
func (k *Core) PutBackgroundRules(ctx context.Context, r BackgroundRules) error {
	r = r.sound()
	if err := k.put(ctx, keyBackgroundRules, r); err != nil {
		return err
	}
	if k.Governor != nil && k.Governor.SetRules(r) {
		log.Printf("governor: heavy work %s, hours %d to %d, %d programs listed", r.Mode, r.Hours[0], r.Hours[1], len(r.Programs))
	}
	return nil
}

// sound is r with an unknown mode as ModeAuto, hours outside a day as the
// default ones, and the programs trimmed, each once.
func (r BackgroundRules) sound() BackgroundRules {
	out := BackgroundRules{Mode: r.Mode, Hours: r.Hours}
	if !slices.Contains([]string{ModeAuto, ModeScheduled, ModeManual}, r.Mode) {
		out.Mode = ModeAuto
	}
	for _, h := range r.Hours {
		if h < 0 || h > 23 {
			out.Hours = DefaultBackgroundRules.Hours
		}
	}
	for _, name := range r.Programs {
		name = strings.TrimSpace(name)
		if name != "" && !slices.ContainsFunc(out.Programs, func(o string) bool { return programKey(o) == programKey(name) }) {
			out.Programs = append(out.Programs, name)
		}
	}
	return out
}

func (r BackgroundRules) equal(o BackgroundRules) bool {
	return r.Mode == o.Mode && r.Hours == o.Hours && slices.Equal(r.Programs, o.Programs)
}

// inHours says whether now is inside the set hours.
func (r BackgroundRules) inHours(now time.Time) bool {
	from, to, h := r.Hours[0], r.Hours[1], now.Hour()
	switch {
	case from == to:
		return true
	case from < to:
		return h >= from && h < to
	}
	return h >= from || h < to
}

// listed is the first listed program among those running, as the owner
// wrote it; empty if none runs.
func (r BackgroundRules) listed(running []string) string {
	for _, name := range r.Programs {
		if slices.ContainsFunc(running, func(p string) bool { return programKey(p) == programKey(name) }) {
			return name
		}
	}
	return ""
}

// programKey is a program's name compared: lower case, without ".exe".
func programKey(name string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), ".exe")
}

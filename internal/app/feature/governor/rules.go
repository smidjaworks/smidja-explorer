package governor

import (
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/program"
)

// The rules the governor holds the background work by: the switches of
// what pauses it (ADR 0021) and the heavy work's mode, hours and programs.

// Pauses says which signals hold the background work.
type Pauses struct {
	FullScreen bool `json:"fullScreen"` // a full-screen program is in front
	Battery    bool `json:"battery"`    // the machine runs on battery
	// GPU holds heavy work while other programs use the graphics card
	// (phase 4). Stored switches from before it read as on.
	GPU bool `json:"gpu"`
}

// DefaultPauses are the switches until the owner changes them: all on.
var DefaultPauses = Pauses{FullScreen: true, Battery: true, GPU: true}

// The modes of the heavy work, the values of BackgroundRules.Mode.
const (
	ModeAuto      = api.BackgroundAuto      // whenever the card and the programs allow
	ModeScheduled = api.BackgroundScheduled // set hours: only inside them
	ModeManual    = api.BackgroundManual    // "Only when I say": only after "Run now"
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
	// Before is the mode before ModeManual, which "Resume the models" puts
	// back (board 135); empty is ModeAuto.
	Before string `json:"before,omitempty"`
}

// DefaultBackgroundRules are the rules until the owner changes them: no
// set hours (01:00 to 07:00 once turned on) and no programs.
var DefaultBackgroundRules = BackgroundRules{Mode: ModeAuto, Hours: [2]int{1, 7}}

// Sound is r with an unknown mode as ModeAuto, hours outside a day as the
// default ones, and the programs trimmed, each once.
func (r BackgroundRules) Sound() BackgroundRules {
	out := BackgroundRules{Mode: r.Mode, Hours: r.Hours}
	if !slices.Contains([]string{ModeAuto, ModeScheduled, ModeManual}, r.Mode) {
		out.Mode = ModeAuto
	}
	if out.Mode == ModeManual && slices.Contains([]string{ModeAuto, ModeScheduled}, r.Before) {
		out.Before = r.Before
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

func (r BackgroundRules) Equal(o BackgroundRules) bool {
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

// programKey is a program's name compared: lower case, without the ending
// the system gives a program's file (".exe").
func programKey(name string) string { return program.Key(name) }

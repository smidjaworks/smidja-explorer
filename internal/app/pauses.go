package app

import (
	"context"
	"log"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The settings of "Background work" built in phase 1a (ADR 0021): which of
// the governor's signals hold the work. The modes, the program list and the
// GPU of other programs are phase 4.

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
	text, ok, err := store.Setting(ctx, keyPauses)
	if err != nil || !ok {
		return DefaultPauses, err
	}
	return parsedOr(text, DefaultPauses), nil
}

// pausesIn is what the UI asks for.
func pausesIn(next api.SettingsDTO) Pauses {
	return Pauses{FullScreen: next.PauseFullScreen, Battery: next.PauseOnBattery}
}

// pausesOut adds the switches to what the UI gets.
func pausesOut(s *api.SettingsDTO, p Pauses) {
	s.PauseFullScreen, s.PauseOnBattery = p.FullScreen, p.Battery
}

// LoadPauses hands the stored switches to the governor. Call it at start,
// once Governor is set.
func (k *Core) LoadPauses(ctx context.Context) error {
	p, err := storedPauses(ctx, k.Lib)
	if k.Governor != nil {
		k.Governor.SetPauses(p)
	}
	return err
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

package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The settings of "Background work" (ADR 0021): which of the governor's
// signals hold the work, from phase 1a; and the heavy work's mode, set
// hours and program list, from phase 4 (ADR 0047 §12).

// keyPauses is the key of the switches.
const keyPauses = "backgroundPauses"

// storedPauses are the stored switches, or the defaults when none are
// stored or what is stored does not parse.
// A switch missing from what is stored keeps its default.
func storedPauses(ctx context.Context, store c.SettingsStore) (Pauses, error) {
	text, ok, err := store.Setting(ctx, keyPauses)
	if err != nil || !ok {
		return DefaultPauses, err
	}
	return pausesFrom(text), nil
}

// pausesFrom reads stored switches over the defaults; text that does not
// parse is the defaults.
func pausesFrom(text string) Pauses {
	p := DefaultPauses
	if json.Unmarshal([]byte(text), &p) != nil {
		return DefaultPauses
	}
	return p
}

// pausesIn is what the UI asks for.
func pausesIn(next api.Settings) Pauses {
	return Pauses{FullScreen: next.PauseFullScreen, Battery: next.PauseOnBattery, GPU: next.PauseGPU}
}

// pausesOut adds the switches to what the UI gets.
func pausesOut(s *api.Settings, p Pauses) {
	s.PauseFullScreen, s.PauseOnBattery, s.PauseGPU = p.FullScreen, p.Battery, p.GPU
}

// LoadPauses hands the stored switches, rules and limits to the governor,
// and the owner's pause kept from the last run to the backlog. Call it at
// start, once Governor is set and before any job starts.
func (k *Core) LoadPauses(ctx context.Context) error {
	p, err := storedPauses(ctx, k.Lib)
	r, rerr := storedBackgroundRules(ctx, k.Lib)
	if k.Governor != nil {
		k.Governor.SetPauses(p)
		k.Governor.SetRules(r)
	}
	return errors.Join(err, rerr, k.loadLimits(ctx), k.loadOwnerPause(ctx))
}

// putPauses stores the switches and hands them to the governor, which
// follows them at its next look.
func (k *Core) putPauses(ctx context.Context, next api.Settings) error {
	p := pausesIn(next)
	if err := k.Put(ctx, keyPauses, p); err != nil {
		return err
	}
	if k.Governor != nil && k.Governor.SetPauses(p) {
		log.Printf("governor: pause for a full-screen program %v, on battery %v, for others' use of the card %v", p.FullScreen, p.Battery, p.GPU)
	}
	return nil
}

// keyBackgroundRules is the key of the rules.
const keyBackgroundRules = "backgroundRules"

// storedBackgroundRules are the stored rules made sound, or the defaults
// when none are stored or what is stored does not parse.
func storedBackgroundRules(ctx context.Context, store c.SettingsStore) (BackgroundRules, error) {
	r, err := readSettingOr(ctx, store, keyBackgroundRules, DefaultBackgroundRules)
	return r.Sound(), err
}

// PutBackgroundRules stores the heavy work's rules and hands them to the
// governor, which follows them at its next look. Turning to ModeManual
// keeps the mode before it, for "Resume the models".
func (k *Core) PutBackgroundRules(ctx context.Context, r BackgroundRules) error {
	r = r.Sound()
	if r.Mode == ModeManual {
		was, err := storedBackgroundRules(ctx, k.Lib)
		if err != nil {
			return err
		}
		r.Before = was.Before
		if was.Mode != ModeManual {
			r.Before = was.Mode
		}
	}
	if err := k.Put(ctx, keyBackgroundRules, r); err != nil {
		return err
	}
	if k.Governor != nil && k.Governor.SetRules(r) {
		log.Printf("governor: heavy work %s, hours %d to %d, %d programs listed", r.Mode, r.Hours[0], r.Hours[1], len(r.Programs))
	}
	if k.Backlog != nil {
		k.Backlog.Announce() // the models are paused by the mode (board 135)
	}
	return nil
}

// PauseModels is the models' one pause (board 135): on, the heavy work
// waits for the owner, "Only when I say"; off, the mode before it comes
// back, ModeAuto when there was none.
func (k *Core) PauseModels(ctx context.Context, on bool) error {
	r, err := storedBackgroundRules(ctx, k.Lib)
	if err != nil {
		return err
	}
	switch {
	case on && r.Mode != ModeManual:
		r.Mode = ModeManual
	case !on && r.Mode == ModeManual:
		r.Mode, r.Before = cmp.Or(r.Before, ModeAuto), ""
	default:
		return nil
	}
	log.Printf("backlog: the models paused %v by the owner", on)
	return k.PutBackgroundRules(ctx, r)
}

// rulesIn are the rules the UI asks for.
func rulesIn(next api.Settings) BackgroundRules {
	return BackgroundRules{
		Mode: next.BackgroundMode, Hours: [2]int{next.BackgroundFrom, next.BackgroundTo},
		Programs: next.BackgroundPrograms,
	}
}

// rulesOut adds the rules to what the UI gets.
func rulesOut(s *api.Settings, r BackgroundRules) {
	s.BackgroundMode, s.BackgroundFrom, s.BackgroundTo = r.Mode, r.Hours[0], r.Hours[1]
	s.BackgroundPrograms = append([]string{}, r.Programs...)
}


package livecheck

import (
	"errors"
	"fmt"
	"strings"
)

// The modifiers a chord may hold, before its one key.
var modifiers = map[string]bool{"ctrl": true, "shift": true, "alt": true}

// The named keys a chord may end in; every driver knows each. A chord may
// also end in one letter or digit.
var namedKeys = map[string]bool{
	"enter": true, "esc": true, "tab": true, "space": true, "backspace": true,
	"delete": true, "home": true, "end": true, "pageup": true, "pagedown": true,
	"up": true, "down": true, "left": true, "right": true,
	"f1": true, "f2": true, "f3": true, "f4": true, "f5": true, "f6": true,
	"f7": true, "f8": true, "f9": true, "f10": true, "f11": true, "f12": true,
}

// validKeys holds every chord to modifiers joined by "+", then one key,
// all in lower case: "ctrl+shift+f", "enter", "a".
func validKeys(chords []string) error {
	if len(chords) == 0 {
		return errors.New("the step needs keys")
	}
	for _, c := range chords {
		if err := validChord(c); err != nil {
			return err
		}
	}
	return nil
}

func validChord(chord string) error {
	parts := strings.Split(chord, "+")
	last := parts[len(parts)-1]
	for _, m := range parts[:len(parts)-1] {
		if !modifiers[m] {
			return fmt.Errorf("chord %q: %q is not ctrl, shift or alt", chord, m)
		}
	}
	if namedKeys[last] || isOneKey(last) {
		return nil
	}
	return fmt.Errorf("chord %q: %q is not a key", chord, last)
}

func isOneKey(k string) bool {
	return len(k) == 1 && (k[0] >= 'a' && k[0] <= 'z' || k[0] >= '0' && k[0] <= '9')
}

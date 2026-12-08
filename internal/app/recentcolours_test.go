package app

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"reflib/internal/api"
)

func TestTheRecentColoursAreKeptNewestFirst(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	s := NewSettingsService(core)
	if got, err := s.get(); err != nil || got.RecentColours == nil || len(got.RecentColours) != 0 {
		t.Fatalf("the default: %v, %v", got.RecentColours, err)
	}
	for i := range api.RecentColoursKept + 2 {
		_, err := s.SaveRecentColour(fmt.Sprintf("#%06x", i))
		must(t, err)
	}
	got, err := s.SaveRecentColour("#00000A") // one more, in upper case
	must(t, err)
	if len(got) != api.RecentColoursKept || got[0] != "#00000a" || got[1] != "#000009" || slices.Contains(got, "#000001") {
		t.Errorf("kept %v", got)
	}
	if back, _ := s.get(); !slices.Equal(back.RecentColours, got) {
		t.Errorf("read back %v, want %v", back.RecentColours, got)
	}
	var apiErr *api.APIError
	if _, err := s.SaveRecentColour("teal"); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonNotColour {
		t.Errorf("not a colour: %v", err)
	}
}

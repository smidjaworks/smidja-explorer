package setting

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// store is a SettingsStore in memory; err, when set, fails every call.
type store struct {
	kept map[string]string
	err  error
}

func (s *store) Setting(_ context.Context, key string) (string, bool, error) {
	v, ok := s.kept[key]
	return v, ok, s.err
}

func (s *store) PutSetting(_ context.Context, key, value string) error {
	if s.err == nil {
		s.kept[key] = value
	}
	return s.err
}

func newStore() *store { return &store{kept: map[string]string{}} }

type look struct {
	Size int    `json:"size"`
	Name string `json:"name"`
}

func TestAWrittenSettingReadsBackAsItsType(t *testing.T) {
	t.Parallel()
	ctx, s := t.Context(), newStore()
	if err := Write(ctx, s, "look", look{Size: 3, Name: "a"}); err != nil {
		t.Fatal(err)
	}
	if s.kept["look"] != `{"size":3,"name":"a"}` {
		t.Errorf("stored as %s", s.kept["look"])
	}
	if got, err := Read[look](ctx, s, "look"); err != nil || got != (look{Size: 3, Name: "a"}) {
		t.Errorf("read %+v, %v", got, err)
	}
}

func TestAKeyNeverWrittenOrUnreadableGivesTheFallback(t *testing.T) {
	t.Parallel()
	ctx, s := t.Context(), newStore()
	if on, err := Read[bool](ctx, s, "switch"); err != nil || on {
		t.Errorf("a switch never written: %v, %v", on, err)
	}
	if n, err := ReadOr(ctx, s, "count", 7); err != nil || n != 7 {
		t.Errorf("a count never written: %d, %v", n, err)
	}
	s.kept["count"] = `"seven"`
	if n, err := ReadOr(ctx, s, "count", 7); err != nil || n != 7 {
		t.Errorf("a count that does not parse: %d, %v", n, err)
	}
}

func TestAStoresFailureIsTheErrorWithTheFallback(t *testing.T) {
	t.Parallel()
	ctx, s := t.Context(), newStore()
	s.err = errors.New("disk")
	if n, err := ReadOr(ctx, s, "count", 7); !errors.Is(err, s.err) || n != 7 {
		t.Errorf("read %d, %v", n, err)
	}
	if err := Write(ctx, s, "count", 1); !errors.Is(err, s.err) {
		t.Errorf("write: %v", err)
	}
	if is, err := VersionIs(ctx, s, "done", ""); !errors.Is(err, s.err) || is {
		t.Errorf("version: %v, %v", is, err)
	}
}

func TestOnlyAnOfferedValueIsRead(t *testing.T) {
	t.Parallel()
	ctx, s := t.Context(), newStore()
	offered := func(v string) bool { return v == "day" || v == "week" }
	for stored, want := range map[string]string{"week": "week", "year": "day"} {
		if err := Write(ctx, s, "every", stored); err != nil {
			t.Fatal(err)
		}
		if got, err := ReadOffered(ctx, s, "every", offered, "day"); err != nil || got != want {
			t.Errorf("stored %s: read %s, %v; want %s", stored, got, err, want)
		}
	}
}

func TestAStoredVersionIsComparedAsText(t *testing.T) {
	t.Parallel()
	ctx, s := t.Context(), newStore()
	if is, err := VersionIs(ctx, s, "done", "2"); err != nil || is {
		t.Errorf("never stored: %v, %v", is, err)
	}
	if err := Write(ctx, s, "done", "2"); err != nil {
		t.Fatal(err)
	}
	if is, _ := VersionIs(ctx, s, "done", "2"); !is {
		t.Error("the stored version is not seen")
	}
	if is, _ := VersionIs(ctx, s, "done", "3"); is {
		t.Error("another version is taken for the stored one")
	}
}

func TestStoredNamesAreNeverNil(t *testing.T) {
	t.Parallel()
	ctx, s := t.Context(), newStore()
	if names, err := Names(ctx, s, "folded"); err != nil || names == nil || len(names) != 0 {
		t.Errorf("never stored: %#v, %v", names, err)
	}
	s.kept["folded"] = "null"
	if names, _ := Names(ctx, s, "folded"); names == nil {
		t.Error("a stored null reads as nil")
	}
	if err := Write(ctx, s, "folded", []string{"tags", "sites"}); err != nil {
		t.Fatal(err)
	}
	if names, _ := Names(ctx, s, "folded"); !slices.Equal(names, []string{"tags", "sites"}) {
		t.Errorf("read %v", names)
	}
}

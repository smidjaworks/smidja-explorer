package platform_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/platform"
	"reflib/internal/platform/platformtest"
)

func TestWithPlacesListsOnlyTheGivenPlaces(t *testing.T) {
	inner := platformtest.NewFake()
	inner.PlaceList = []contracts.Place{{Kind: "known", Name: "Pictures", Path: `C:\Users\someone\Pictures`}}
	mine := []contracts.Place{{Kind: "known", Name: "Test", Path: t.TempDir()}}
	p := platform.WithPlaces(inner, mine)
	got, err := p.Places()
	if err != nil || !reflect.DeepEqual(got, mine) {
		t.Errorf("places: %+v, %v; want %+v", got, err, mine)
	}
	got[0].Name = "changed"
	if again, _ := p.Places(); again[0].Name != "Test" {
		t.Error("a caller changed the list")
	}
	if err := p.LowerPriority(7); err != nil || len(inner.Lowered) != 1 {
		t.Errorf("the rest goes to the platform inside: %v %v", err, inner.Lowered)
	}
}

func TestParsePlaces(t *testing.T) {
	a, b := t.TempDir(), filepath.Join(t.TempDir(), "Set B")
	got, err := platform.ParsePlaces("Test=" + a + "; " + b + ";")
	want := []contracts.Place{
		{Kind: "known", Name: "Test", Path: contracts.CleanDirPath(a)},
		{Kind: "known", Name: "Set B", Path: contracts.CleanDirPath(b)},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	for _, bad := range []string{"", " ; ", "x=relative", "relative"} {
		if _, err := platform.ParsePlaces(bad); !errors.Is(err, platform.ErrNoPlaces) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

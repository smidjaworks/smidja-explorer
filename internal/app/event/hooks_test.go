package event

import (
	"slices"
	"testing"
)

func TestHooksTellEveryOneAddedInOrder(t *testing.T) {
	t.Parallel()
	var h Hooks[int]
	var got []string
	h.Add(func(n int) { got = append(got, "a") })
	h.Add(func(n int) {
		got = append(got, "b")
		h.Add(func(int) { got = append(got, "late") }) // told from the next call
	})
	h.Call(1)
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("first call told %v", got)
	}
	got = nil
	h.Call(2)
	if !slices.Equal(got, []string{"a", "b", "late"}) {
		t.Errorf("second call told %v", got)
	}
}

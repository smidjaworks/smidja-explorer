package windows

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

// fakeRun is a Run key: its values by name, whose names ignore case.
type fakeRun struct {
	values map[string]string
	refuse bool // no value can be written
}

func (f *fakeRun) ReadValueNames(int) ([]string, error) {
	return slices.Sorted(maps.Keys(f.values)), nil
}

func (f *fakeRun) GetStringValue(name string) (string, uint32, error) {
	return f.values[name], 1, nil
}

func (f *fakeRun) SetStringValue(name, value string) error {
	if f.refuse {
		return errors.New("access denied")
	}
	for n := range f.values {
		if strings.EqualFold(n, name) {
			name = n
		}
	}
	f.values[name] = value
	return nil
}

func (f *fakeRun) DeleteValue(name string) error {
	delete(f.values, name)
	return nil
}

func TestMoveStartsNeverLosesTheStart(t *testing.T) {
	t.Parallel()
	const from, to = `C:\Apps\reflib.exe`, `C:\Apps\smidja-explorer.exe`
	const old, next = `"C:\Apps\reflib.exe" --tray`, `"C:\Apps\smidja-explorer.exe" --tray`
	for _, c := range []struct {
		what   string
		name   string // what the start was called
		refuse bool
		want   map[string]string
	}{
		{"moved", "Reference library", false, map[string]string{"smidja": next, "other": "x.exe"}},
		{"the new one refused", "Reference library", true, map[string]string{"Reference library": old, "other": "x.exe"}},
		{"the same name in another case", "Smidja", false, map[string]string{"Smidja": next, "other": "x.exe"}},
	} {
		key := &fakeRun{values: map[string]string{c.name: old, "other": "x.exe"}, refuse: c.refuse}
		moved, err := moveStarts(key, from, to, "smidja")
		if !maps.Equal(key.values, c.want) || moved == c.refuse || (err != nil) != c.refuse {
			t.Errorf("%s: %v, moved %v, %v", c.what, key.values, moved, err)
		}
	}
}

func TestMovedCommandKeepsTheArgumentsAndQuotesTheNewProgram(t *testing.T) {
	t.Parallel()
	const from, to = `C:\Apps\Reference library\reflib.exe`, `C:\Apps\Reference library\smidja-explorer.exe`
	cases := []struct {
		command, want string
		ok            bool
	}{
		{`"C:\Apps\Reference library\reflib.exe" --tray`, `"` + to + `" --tray`, true},
		{`"c:\apps\reference library\REFLIB.EXE"`, `"` + to + `"`, true},
		{`C:\Apps\Other\reflib.exe --tray`, "", false},
		{`"C:\Apps\Reference library\smidja-explorer.exe" --tray`, "", false},
		{``, "", false},
	}
	for _, c := range cases {
		got, ok := movedCommand(c.command, from, to)
		if got != c.want || ok != c.ok {
			t.Errorf("movedCommand(%q) = %q, %v; want %q, %v", c.command, got, ok, c.want, c.ok)
		}
	}
}

func TestSplitCommandReadsAProgramWithoutQuotes(t *testing.T) {
	t.Parallel()
	if file, args := splitCommand(`C:\a\reflib.exe --tray`); file != `C:\a\reflib.exe` || args != " --tray" {
		t.Errorf("got %q, %q", file, args)
	}
	if file, args := splitCommand(`"C:\a b\reflib.exe`); file != `C:\a b\reflib.exe` || args != "" {
		t.Errorf("got %q, %q", file, args)
	}
}

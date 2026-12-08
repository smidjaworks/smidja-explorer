package windows

import "testing"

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

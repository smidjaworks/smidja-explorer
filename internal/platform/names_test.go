package platform

import (
	"strings"
	"testing"

	"reflib/internal/contracts"
)

func TestWindowsNames(t *testing.T) {
	cases := []struct {
		name, problem, chars string
	}{
		{"concept_sheet_13.png", "", ""},
		{"Ünïcödé 名前.jpg", "", ""},
		{".hidden", "", ""},
		{"", contracts.NameEmpty, ""},
		{"   ", contracts.NameEmpty, ""},
		{"ref:final?", contracts.NameChars, ":?"},
		{"a?b?c:", contracts.NameChars, "?:"},
		{"tab\there", contracts.NameChars, ""},
		{"name.", contracts.NameEnd, ""},
		{"name ", contracts.NameEnd, ""},
		{"CON", contracts.NameReserved, ""},
		{"con.txt", contracts.NameReserved, ""},
		{"Lpt9.png", contracts.NameReserved, ""},
		{"console.png", "", ""},
		{"..", contracts.NameReserved, ""},
		{strings.Repeat("a", 255), "", ""},
		{strings.Repeat("a", 256), contracts.NameLong, ""},
		{strings.Repeat("😀", 128), contracts.NameLong, ""},
	}
	for _, c := range cases {
		got := WindowsName(c.name)
		if got.Problem != c.problem || got.Chars != c.chars {
			t.Errorf("WindowsName(%q) = %+v, want %q %q", c.name, got, c.problem, c.chars)
		}
	}
}

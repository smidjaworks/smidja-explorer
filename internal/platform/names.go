package platform

import (
	"strings"
	"unicode/utf8"

	"reflib/internal/contracts"
)

// maxNameLen is the longest name, in UTF-16 units, NTFS takes.
const maxNameLen = 255

// notInNames are the characters Windows does not allow in a name, besides
// the control characters.
const notInNames = `<>:"/\|?*`

// reservedNames are the device names Windows keeps, with or without an
// ending (CON, con.txt).
var reservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// WindowsName checks a name by the rules of Windows. It is plain Go, and
// exported so platformtest's Fake checks names the same way.
func WindowsName(name string) contracts.NameCheck {
	switch {
	case strings.TrimSpace(name) == "":
		return contracts.NameCheck{Problem: contracts.NameEmpty}
	case name == "." || name == "..":
		return contracts.NameCheck{Problem: contracts.NameReserved}
	}
	if chars, ok := badChars(name); !ok {
		return contracts.NameCheck{Problem: contracts.NameChars, Chars: chars}
	}
	switch {
	case strings.HasSuffix(name, ".") || strings.HasSuffix(name, " "):
		return contracts.NameCheck{Problem: contracts.NameEnd}
	case reservedNames[strings.ToUpper(strings.TrimRight(strings.SplitN(name, ".", 2)[0], " "))]:
		return contracts.NameCheck{Problem: contracts.NameReserved}
	case utf16Len(name) > maxNameLen:
		return contracts.NameCheck{Problem: contracts.NameLong}
	}
	return contracts.NameCheck{}
}

// badChars lists the characters of name that Windows does not allow, each
// once, in the order typed. A control character is not shown; it is there
// when ok is false and the list is empty.
func badChars(name string) (chars string, ok bool) {
	var out strings.Builder
	ok = true
	for _, r := range name {
		switch {
		case r < 32:
			ok = false
		case strings.ContainsRune(notInNames, r) && !strings.ContainsRune(out.String(), r):
			out.WriteRune(r)
			ok = false
		}
	}
	return out.String(), ok
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	if !utf8.ValidString(s) {
		return maxNameLen + 1
	}
	return n
}

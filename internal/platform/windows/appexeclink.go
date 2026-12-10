package windows

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

// The Windows Store puts App Execution Aliases on PATH (in the user's
// WindowsApps folder): reparse points of the tag appExecLinkTag, each
// naming a package and a program in it. Some only stand in for a program
// that is not installed: "python" without Python opens the Store's page.
// Their program is the App Installer's redirector.

// appExecLinkTag is IO_REPARSE_TAG_APPEXECLINK.
const appExecLinkTag = 0x8000001B

// reparseHeader is the length of a reparse point's header: its tag, the
// length of its data and two bytes reserved.
const reparseHeader = 8

// appExecLinkStrings reads the strings of an App Execution Alias's reparse
// data, as FSCTL_GET_REPARSE_POINT gives it: after the header, a version
// of four bytes, then strings in UTF-16, each ended by a zero (the
// package, the app's model ID, the program it runs). Not ok for another
// tag or data too short.
func appExecLinkStrings(data []byte) ([]string, bool) {
	if len(data) < reparseHeader+4 || binary.LittleEndian.Uint32(data) != appExecLinkTag {
		return nil, false
	}
	body := data[reparseHeader+4:]
	units := make([]uint16, len(body)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(body[2*i:])
	}
	var out []string
	start := 0
	for i, u := range units {
		if u == 0 {
			out = append(out, string(utf16.Decode(units[start:i])))
			start = i + 1
		}
	}
	return out, true
}

// standsIn says whether an alias's strings name the App Installer's
// redirector ("AppInstallerPythonRedirector.exe"), a stand-in that only
// offers to install the program, rather than a program installed.
func standsIn(aliasStrings []string) bool {
	for _, s := range aliasStrings {
		name := strings.ToLower(s[strings.LastIndexAny(s, `\/`)+1:])
		if strings.HasPrefix(name, "appinstaller") && strings.HasSuffix(name, "redirector.exe") {
			return true
		}
	}
	return false
}

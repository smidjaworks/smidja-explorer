package windows

import (
	"encoding/binary"
	"slices"
	"testing"
	"unicode/utf16"
)

// aliasData is reparse data as an App Execution Alias holds it.
func aliasData(tag uint32, strs ...string) []byte {
	var body []byte
	body = binary.LittleEndian.AppendUint32(body, 3)
	for _, s := range strs {
		for _, u := range utf16.Encode([]rune(s)) {
			body = binary.LittleEndian.AppendUint16(body, u)
		}
		body = binary.LittleEndian.AppendUint16(body, 0)
	}
	data := binary.LittleEndian.AppendUint32(nil, tag)
	data = binary.LittleEndian.AppendUint16(data, uint16(len(body)))
	data = binary.LittleEndian.AppendUint16(data, 0)
	return append(data, body...)
}

func TestTheStoresPythonStandIn(t *testing.T) {
	data := aliasData(appExecLinkTag,
		"Microsoft.DesktopAppInstaller_8wekyb3d8bbwe",
		"Microsoft.DesktopAppInstaller_8wekyb3d8bbwe!PythonRedirector",
		`C:\Program Files\WindowsApps\Microsoft.DesktopAppInstaller_1.0_x64__8wekyb3d8bbwe\AppInstallerPythonRedirector.exe`,
		"0")
	strs, ok := appExecLinkStrings(data)
	if !ok || len(strs) != 4 || !standsIn(strs) {
		t.Fatalf("%q, %v", strs, ok)
	}
}

func TestAnInstalledProgramsAlias(t *testing.T) {
	for _, target := range []string{
		`C:\Program Files\WindowsApps\PythonSoftwareFoundation.Python.3.12_3.12.1_x64__qbz5n2kfra8p0\python3.12.exe`,
		`C:\Program Files\WindowsApps\Microsoft.DesktopAppInstaller_1.0_x64__8wekyb3d8bbwe\winget.exe`,
	} {
		strs, ok := appExecLinkStrings(aliasData(appExecLinkTag, "pkg", "pkg!App", target, "0"))
		if !ok || standsIn(strs) {
			t.Errorf("%s: %q, %v", target, strs, ok)
		}
	}
}

func TestNotAnAlias(t *testing.T) {
	if _, ok := appExecLinkStrings(aliasData(0xA000000C, "x")); ok {
		t.Error("a symbolic link read as an alias")
	}
	if _, ok := appExecLinkStrings([]byte{1, 2}); ok {
		t.Error("short data read")
	}
	if strs, _ := appExecLinkStrings(aliasData(appExecLinkTag, "a", "b")); !slices.Equal(strs, []string{"a", "b"}) {
		t.Errorf("%q", strs)
	}
}

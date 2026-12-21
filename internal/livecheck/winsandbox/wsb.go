// Package winsandbox is the live checks' sandbox on Windows: Windows Sandbox,
// started from a .wsb file that maps the Setup's folders (the fixture too,
// read only at C:\fixture, when the check has one) and runs the driver of
// build/livecheck/windows at logon (ADR 0073).
package winsandbox

import (
	"encoding/xml"
	"fmt"
	"path/filepath"

	"reflib/internal/livecheck"
)

// Where the Setup's folders are inside the sandbox; the driver's run.ps1
// knows the same paths.
const (
	AppFolder      = `C:\app`
	DriverFolder   = `C:\driver`
	FixtureFolder  = `C:\fixture`
	LibraryFolder  = `C:\library`
	RecorderFolder = `C:\recorder`
	ResultsFolder  = `C:\results`
	// WebViewFolder is this computer's own WebView2 runtime, for a sandbox
	// whose Windows has none (run.ps1 registers it there).
	WebViewFolder = `C:\webview`
)

// LogonCommand starts the driver once the sandbox's desktop is up.
const LogonCommand = `powershell.exe -NoProfile -ExecutionPolicy Bypass -File ` + DriverFolder + `\run.ps1`

// The values of a .wsb switch.
const (
	enable  = "Enable"
	disable = "Disable"
)

// memoryMB is the sandbox's memory: the app, its web view and its worker.
const memoryMB = 6144

type configuration struct {
	XMLName             xml.Name      `xml:"Configuration"`
	VGpu                string        `xml:"vGPU"`
	Networking          string        `xml:"Networking"`
	MemoryInMB          int           `xml:"MemoryInMB"`
	ClipboardRedirect   string        `xml:"ClipboardRedirection"`
	PrinterRedirect     string        `xml:"PrinterRedirection"`
	AudioInput          string        `xml:"AudioInput"`
	VideoInput          string        `xml:"VideoInput"`
	MappedFolders       mappedFolders `xml:"MappedFolders"`
	LogonCommandElement logonCommand  `xml:"LogonCommand"`
}

type mappedFolders struct {
	Folders []mappedFolder `xml:"MappedFolder"`
}

type mappedFolder struct {
	HostFolder    string `xml:"HostFolder"`
	SandboxFolder string `xml:"SandboxFolder"`
	ReadOnly      bool   `xml:"ReadOnly"`
}

type logonCommand struct {
	Command string `xml:"Command"`
}

// WSB gives the .wsb file for a Setup: every folder read-only but the
// results, the clipboard, printers, microphone and camera kept from the
// host, the network off unless the Setup allows it. webView is the folder of
// this computer's WebView2 runtime, empty when it has none to lend.
func WSB(s livecheck.Setup, webView string) ([]byte, error) {
	folders, err := mapped(s, webView)
	if err != nil {
		return nil, err
	}
	c := configuration{
		VGpu:                enable,
		Networking:          onOff(s.Network),
		MemoryInMB:          memoryMB,
		ClipboardRedirect:   disable,
		PrinterRedirect:     disable,
		AudioInput:          disable,
		VideoInput:          disable,
		MappedFolders:       mappedFolders{Folders: folders},
		LogonCommandElement: logonCommand{Command: LogonCommand},
	}
	out, err := xml.MarshalIndent(c, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func mapped(s livecheck.Setup, webView string) ([]mappedFolder, error) {
	pairs := []struct {
		m      livecheck.Mount
		inside string
		need   bool
	}{
		{s.App, AppFolder, true},
		{s.Driver, DriverFolder, true},
		{s.Library, LibraryFolder, true},
		{s.Recorder, RecorderFolder, false},
		{s.Fixture, FixtureFolder, false},
		{livecheck.Mount{Host: webView}, WebViewFolder, false},
		{s.Results, ResultsFolder, true},
	}
	var out []mappedFolder
	for _, p := range pairs {
		if p.m.Host == "" {
			if p.need {
				return nil, fmt.Errorf("no folder for %s", p.inside)
			}
			continue
		}
		if !filepath.IsAbs(p.m.Host) {
			return nil, fmt.Errorf("the folder for %s is not a full path: %s", p.inside, p.m.Host)
		}
		out = append(out, mappedFolder{HostFolder: p.m.Host, SandboxFolder: p.inside, ReadOnly: !p.m.Write})
	}
	return out, nil
}

func onOff(on bool) string {
	if on {
		return enable
	}
	return disable
}

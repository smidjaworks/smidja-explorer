package datafiles

import (
	"path/filepath"
	"strings"

	"reflib/internal/platform/program"
)

// The scratch files at the top of the data folder (ADR 0050 §6): made by
// os.CreateTemp, which puts digits in place of the star. The app's own
// prefix keeps them from a name the owner might give a file.
const (
	ExportPattern = "reflib-export-*.scratch"
	PastedPattern = "reflib-pasted-*.png"
	// WebPattern is a picture dragged from a web browser, held until the
	// transfer has copied it into the folder it was dropped on (board 136).
	WebPattern = "reflib-web-*.scratch"
)

// ScratchFile says whether a name is a scratch file's.
func ScratchFile(name string) bool {
	for _, p := range []string{ExportPattern, PastedPattern, WebPattern} {
		if starDigits(p, name) {
			return true
		}
	}
	return false
}

// starDigits says whether name is pattern with digits in place of its one
// star, case ignored.
func starDigits(pattern, name string) bool {
	before, after, _ := strings.Cut(pattern, "*")
	n := strings.ToLower(name)
	mid, ok := strings.CutPrefix(n, before)
	if !ok {
		return false
	}
	mid, ok = strings.CutSuffix(mid, after)
	return ok && digitsAnd(mid, "")
}

// The folders of the data folder that are the app's. Each holds only
// files the app names; one of the owner's under the same name is left.
const (
	LogsFolder     = "logs"
	UpdatesFolder  = "updates"
	StandInsFolder = "standins"
	WebViewFolder  = "webview"
	// webViewData is the folder WebView2 keeps its user data in, below
	// the folder the app gives it: all of it is WebView2's.
	webViewData = "EBWebView"
)

// Folders are the app's folders of the data folder.
var Folders = []string{LogsFolder, UpdatesFolder, StandInsFolder, WebViewFolder}

// In is the kind of a file below one of the app's folders, by the folder's
// name and the file's path below it; Foreign when the app did not write it.
func In(folder, rel string) Kind {
	rel = filepath.ToSlash(rel)
	switch strings.ToLower(folder) {
	case LogsFolder:
		return logKind(rel)
	case UpdatesFolder:
		return only(InstallerFile(rel), Installer)
	case StandInsFolder:
		return only(StandInFile(rel), StandIn)
	case WebViewFolder:
		first, _, deeper := strings.Cut(rel, "/")
		return only(deeper && strings.EqualFold(first, webViewData), WebView)
	}
	return Foreign
}

// only is kind when ok, else Foreign.
func only(ok bool, kind Kind) Kind {
	if ok {
		return kind
	}
	return Foreign
}

// The logs, by name; the rotated ones are <prefix>N.jsonl.
const (
	AppLogName  = "reflib.log"
	OldLogName  = "reflib.old.log"
	CallLogName = "mcp.jsonl"
	FileLogs    = "files.jsonl"
)

// logKind is the kind of a file of the logs folder.
func logKind(rel string) Kind {
	n := strings.ToLower(rel)
	switch {
	case n == AppLogName || n == OldLogName || n == CrashName:
		return AppLog
	case n == FileLogs || rotated(n, "files."):
		return FileLog
	case n == CallLogName || rotated(n, "mcp."):
		return CallLog
	}
	return Foreign
}

// rotated says whether a name is <prefix>N.jsonl.
func rotated(n, prefix string) bool {
	rest, ok := strings.CutPrefix(n, prefix)
	if !ok {
		return false
	}
	num, ok := strings.CutSuffix(rest, ".jsonl")
	return ok && digitsAnd(num, "")
}

// partSuffix ends the name of a download not finished.
const partSuffix = ".part"

// InstallerFile says whether a name at the top of updates\ is a release's
// installer, whole or in part: a name with this system's ending for one, as
// internal/update takes it (smidja-explorer-1.1.0-amd64-installer.exe on Windows;
// internal/platform/program knows the ending).
func InstallerFile(rel string) bool {
	n := strings.TrimSuffix(strings.ToLower(rel), partSuffix)
	if strings.ContainsAny(n, `/\`) {
		return false
	}
	_, ok := program.InstallerStem(n)
	return ok
}

// StandInFile says whether a name at the top of standins\ is a stand-in:
// <file ID>-<size>-<time>-<adapter><version><extension>, the size and time
// in base 36 (the time may be negative), as the app names them.
func StandInFile(rel string) bool {
	n := strings.ToLower(rel)
	if strings.ContainsAny(n, `/\`) {
		return false
	}
	ext := filepath.Ext(n)
	if ext != ".jpg" && ext != ".png" {
		return false
	}
	id, rest, ok := strings.Cut(strings.TrimSuffix(n, ext), "-")
	if !ok || !digitsAnd(id, "") {
		return false
	}
	return rest != "" && strings.Trim(rest, "0123456789abcdefghijklmnopqrstuvwxyz-") == "" && strings.Count(rest, "-") >= 2
}

// Package datafiles names the app's own files in its data folder, the one
// list read by Settings › Storage, by the uninstaller and by the app's own
// clean-ups (ADR 0050 §6, 0058). The app removes a file of the data folder
// only when this list names it, and never a whole folder: a data folder may
// be one the owner chose, which holds files of theirs, and a folder of the
// app's that holds a file it does not name is left as it is.
//
// Rotated (rotated.go) turns the files of a log kept in several.
//
// Beside the standard library it imports only what names files: dbcopy (the
// library's copies) and platform/program, so the uninstaller needs no store.
//
// The kinds: the databases, every copy, the small files, the scratch files,
// the logs, the extensions' logs and unpacked archives, and the files of
// updates, standins, previews and webview. A test in
// internal/app fails on a constant naming a file this list does not know.
package datafiles

import (
	"path/filepath"
	"strings"

	"reflib/internal/sqlitedb/dbcopy"
)

// Kind is what a file of the data folder is; Foreign is not the app's.
type Kind string

// The kinds of the app's files.
const (
	Foreign       Kind = ""
	Library       Kind = "library"        // library.db and its journals
	Thumbs        Kind = "thumbs"         // thumbs.db and its journals
	Vectors       Kind = "vectors"        // vectors.db and its journals
	TextVectors   Kind = "textvectors"    // textvectors.db and its journals
	UpdateCopy    Kind = "update_copy"    // a database's copy before a schema change
	Scheduled     Kind = "scheduled"      // library.db's scheduled copy
	BeforeRestore Kind = "before_restore" // library.db as it was before a restore
	Restoring     Kind = "restoring"      // a copy on its way into library.db's place
	SetAside      Kind = "set_aside"      // damaged, a failed update, a failed move
	Record        Kind = "record"         // the small files: settings, session, restore
	Scratch       Kind = "scratch"        // an export's or a pasted image's scratch
	FileLog       Kind = "file_log"       // logs\files.jsonl and its rotations
	AppLog        Kind = "app_log"        // logs\reflib.log, the one before, crash.log
	CallLog       Kind = "call_log"       // logs\mcp.jsonl and its rotations
	MetricsLog    Kind = "metrics_log"    // logs\metrics.jsonl and its rotations
	Installer     Kind = "installer"      // updates\: an update's installer, whole or in part
	StandIn       Kind = "stand_in"       // standins\: a stand-in for the worker
	WebView       Kind = "web_view"       // webview\EBWebView\: a background run's web view
	ExtensionLog  Kind = "extension_log"  // logs\extensions.jsonl, its rotations, and logs\extensions\<id>.log
	Preview       Kind = "preview"        // previews\<id>\: a picture an extension made of a file
	Extension     Kind = "extension"      // extensions\<id>\: an extension's archive unpacked
)

// The databases of the data folder, by kind.
var databases = []struct {
	name string
	kind Kind
}{
	{"library.db", Library}, {"thumbs.db", Thumbs}, {"vectors.db", Vectors}, {"textvectors.db", TextVectors},
}

// journals end a database's name.
var journals = []string{"-wal", "-shm", "-journal"}

// The parts of a database's name that make it a copy or a file set aside,
// after the database's name and maybe a journal's.
const (
	// FailedCopySuffix ends a copy a data-folder move made that did not
	// pass; renamed, so the folder holds no library.
	FailedCopySuffix = ".failed-copy"
	// RestoringSuffix ends a copy on its way into library.db's place.
	RestoringSuffix = ".restoring"
	damagedMark     = ".damaged-"
	failedMark      = ".failed-update-"
	legacyUpdate    = ".before-migration.bak"
)

// marks are the parts of a database's name, past the database's own, that
// make it one of the app's other files; the first that is in it counts.
var marks = []struct {
	mark string
	kind Kind
}{
	{damagedMark, SetAside},
	{failedMark, SetAside},
	{FailedCopySuffix, SetAside},
	{dbcopy.Infix(dbcopy.Update), UpdateCopy},
	{legacyUpdate, UpdateCopy},
	{dbcopy.Infix(dbcopy.Scheduled), Scheduled},
	{dbcopy.Infix(dbcopy.BeforeRestore), BeforeRestore},
}

// The small files at the top of the data folder. Each may have ".new"
// beside it, a write that did not finish.
const (
	WindowName       = "window.json"
	SessionName      = "session.json"
	LastExportName   = "last-export.json"
	ComparisonName   = "tagger-comparison.json"
	CatalogueName    = "models-catalogue.json"
	BootstrapName    = "data-folder.json"
	CrashName        = "crash.log"
	InstallerResult  = "installer-result.json"
	UpdatePending    = "update.json"
	LanguageName     = "language.json"
	SequenceRules    = "sequence-rules.json"     // the sequence finder's table fitted on the owner's answers (ADR 0061 §2)
	ExtensionCalling = "extensions-calling.json" // the extensions whose calls are under way: the crash marker (step 2.2)
	// ExtensionContainers names docker's containers of the extensions' tools
	// running, for the next run to remove after a crash (ADR 0072).
	ExtensionContainers = "extensions-containers.json"
	RestorePending      = dbcopy.PendingFile
	CopiesFolder        = dbcopy.PlacesFile // where the scheduled copies go; the folder itself is the owner's
	newSuffix           = ".new"
	unmatchedPattern    = "import-*-unmatched.jsonl"
)

// records are the small files.
var records = []string{
	WindowName, SessionName, LastExportName, ComparisonName, CatalogueName, BootstrapName,
	CrashName, InstallerResult, UpdatePending, LanguageName, RestorePending, CopiesFolder, SequenceRules, ExtensionCalling,
	ExtensionContainers,
}

// Of is the kind of a file at the top of the data folder, by its name.
func Of(name string) Kind {
	n := strings.ToLower(name)
	if k := databaseKind(n); k != Foreign {
		return k
	}
	base := strings.TrimSuffix(n, newSuffix)
	switch {
	case containsFold(records, base):
		return Record
	case unmatched(n):
		return Record
	case ScratchFile(n):
		return Scratch
	}
	return Foreign
}

// databaseKind is the kind of a lower-case name that starts with a
// database's: the database, a journal of it, or a copy or a file set
// aside of either.
func databaseKind(n string) Kind {
	for _, db := range databases {
		rest, ok := strings.CutPrefix(n, db.name)
		if !ok {
			continue
		}
		if rest == "" || containsFold(journals, rest) {
			return db.kind
		}
		if strings.HasPrefix(rest, RestoringSuffix) && db.kind == Library {
			return Restoring
		}
		for _, m := range marks {
			if strings.Contains(rest, m.mark) {
				return m.kind
			}
		}
	}
	return Foreign
}

// unmatched says whether a lower-case name is the list of the lines an
// import did not match: import-<date>-<time>-unmatched.jsonl.
func unmatched(n string) bool {
	ok, _ := filepath.Match(unmatchedPattern, n)
	if !ok {
		return false
	}
	stamp := strings.TrimSuffix(strings.TrimPrefix(n, "import-"), "-unmatched.jsonl")
	return digitsAnd(stamp, "-")
}

// UnmatchedPattern is the glob of the lists of lines an import did not
// match.
const UnmatchedPattern = unmatchedPattern

// containsFold says whether list holds name, case ignored.
func containsFold(list []string, name string) bool {
	for _, s := range list {
		if strings.EqualFold(s, name) {
			return true
		}
	}
	return false
}

// digitsAnd says whether s is not empty and holds only digits and the
// characters of also.
func digitsAnd(s, also string) bool {
	return s != "" && strings.Trim(s, "0123456789"+also) == ""
}

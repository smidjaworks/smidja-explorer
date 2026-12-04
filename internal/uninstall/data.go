package uninstall

import (
	"path/filepath"
	"strings"

	"reflib/internal/audit"
	"reflib/internal/instance"
)

// The data folder's own files, by name. internal/app's test
// TestUninstallKnowsTheDataFolder writes a file under every name the app
// uses and fails when one is not found here.

// databases are the database files; each may have its journals, its
// copies made before an update and the copies set aside beside it.
var databases = []string{"library.db", "thumbs.db", "vectors.db", "textvectors.db"}

// journals end a database's name.
var journals = []string{"-wal", "-shm", "-journal"}

// copyMarks are in the name of a database's copy: before an update
// (sqlitedb.BackupName), damaged, or a failed update (sqlitedb).
var copyMarks = []string{".before-migration", ".damaged-", ".failed-update-"}

// ownNames are the other files at the top of the data folder: the window's
// place, the session, the last export, the taggers' comparison, the
// models' catalogue as fetched, the bootstrap file, the crash log, the
// installer's result and the app's update.json before it. Each may have a ".new" beside it, a write that did
// not finish.
var ownNames = []string{
	"window.json", "session.json", "last-export.json", "tagger-comparison.json",
	"models-catalogue.json", instance.BootstrapName, "crash.log", ResultName, "update.json",
}

// ownPatterns are the scratch files at the top of the data folder.
var ownPatterns = []string{"export-*.scratch", "pasted-*.png"}

// ownTrees are folders of the data folder that are the app's with all
// they hold: the stand-ins for the worker, a background run's web view and
// an update's download.
var ownTrees = []string{"standins", "webview", "updates"}

// logsFolder holds the logs, which are taken by name.
const logsFolder = "logs"

// logNames are the logs; the rotated ones are logPrefixes.N.jsonl.
var logNames = []string{"reflib.log", "reflib.old.log", "crash.log", "mcp.jsonl", audit.FileName}

var logPrefixes = []string{"mcp.", "files."}

// ResultName is the installer's result in the data folder, written after
// an update the app started (ADR 0058) and read by the app's next start.
const ResultName = "installer-result.json"

// DataFiles is what the data folder holds of the app's. The default
// folder's bootstrap file, when the data folder is another one, is
// DefaultFiles.
func DataFiles(dir string) Found {
	f := Found{Root: dir}
	c := collector{&f}
	for _, e := range names(dir) {
		path := filepath.Join(dir, e.Name())
		switch {
		case e.IsDir() && containsFold(ownTrees, e.Name()):
			c.tree(path)
		case e.IsDir() && strings.EqualFold(e.Name(), logsFolder):
			c.logs(path)
		case !e.IsDir() && ownDataFile(e.Name()):
			c.file(path)
		}
	}
	return f
}

// DefaultFiles is the bootstrap file of the default data folder, which
// names the data folder in use when the owner chose another.
func DefaultFiles(dir string) Found {
	f := Found{Root: dir}
	collector{&f}.file(filepath.Join(dir, instance.BootstrapName))
	return f
}

// logs adds the logs folder's files the app writes, and the folder.
func (c collector) logs(dir string) {
	c.f.Dirs = append(c.f.Dirs, dir)
	for _, e := range names(dir) {
		if !e.IsDir() && ownLog(e.Name()) {
			c.file(filepath.Join(dir, e.Name()))
		}
	}
}

// ownDataFile says whether a file at the top of the data folder is the
// app's.
func ownDataFile(name string) bool {
	n := lower(name)
	if base, ok := strings.CutSuffix(n, ".new"); ok && containsFold(ownNames, base) {
		return true
	}
	if containsFold(ownNames, n) || ownDatabase(n) {
		return true
	}
	for _, p := range ownPatterns {
		if ok, _ := filepath.Match(p, n); ok {
			return true
		}
	}
	return false
}

// ownDatabase says whether a lower-case name is a database, a journal of
// one, or a copy of one.
func ownDatabase(n string) bool {
	for _, db := range databases {
		rest, ok := strings.CutPrefix(n, db)
		if !ok {
			continue
		}
		if rest == "" || containsFold(journals, rest) {
			return true
		}
		for _, m := range copyMarks {
			if strings.Contains(rest, m) {
				return true
			}
		}
	}
	return false
}

// ownLog says whether a file of the logs folder is one the app writes.
func ownLog(name string) bool {
	n := lower(name)
	if containsFold(logNames, n) {
		return true
	}
	for _, p := range logPrefixes {
		if num, ok := strings.CutPrefix(n, p); ok && rotated(num) {
			return true
		}
	}
	return false
}

// rotated says whether the rest of a log's name is "N.jsonl".
func rotated(rest string) bool {
	num, ok := strings.CutSuffix(rest, ".jsonl")
	if !ok || num == "" {
		return false
	}
	return strings.Trim(num, "0123456789") == ""
}

func containsFold(list []string, name string) bool {
	for _, s := range list {
		if strings.EqualFold(s, name) {
			return true
		}
	}
	return false
}

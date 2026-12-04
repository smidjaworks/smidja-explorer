package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"reflib/internal/audit"
	"reflib/internal/datafiles"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/uninstall"
	"reflib/internal/vectors/sqlitevec"
)

// The uninstaller takes the data folder's files by name (ADR 0058): every
// name the app writes there must be one it knows, or ticking "Also remove
// the library" would leave it behind.
func TestUninstallKnowsTheDataFolder(t *testing.T) {
	dir := t.TempDir()
	names := appDataNames(filepath.Join(dir, libraryFile))
	for _, n := range names {
		write(t, filepath.Join(dir, n))
	}
	found := map[string]bool{}
	for _, p := range uninstall.DataFiles(dir).Files {
		found[p] = true
	}
	for _, n := range names {
		if !found[filepath.Join(dir, n)] {
			t.Errorf("the uninstaller does not know %s", n)
		}
	}
}

// appDataNames is a name of every kind of file the app writes in the data
// folder, made with the app's own names and name functions.
func appDataNames(lib string) []string {
	at := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	logs := filepath.Base(LogDir(filepath.Dir(lib)))
	names := []string{
		libraryFile, libraryFile + "-wal", thumbsFile, vectorsFile + "-shm", sqlitevec.TextFileName,
		filepath.Base(sqlitedb.BackupName(lib, at)), filepath.Base(sqlitedb.DamagedName(lib, at)),
		libraryFile + sqlitedb.FailedInfix + "20261204T100000Z", libraryFile + failedSuffix, libraryFile + "-wal" + failedSuffix,
		libraryFile + datafiles.RestoringSuffix, dbcopy.PendingFile, dbcopy.PendingFile + ".new",
		WindowPlaceName, WindowPlaceName + ".new", SessionFile, LastExportFile, ComparisonFile,
		BootstrapName, CrashName, LanguageName, LanguageName + ".new", restName(at), datafiles.CatalogueName,
		strings.Replace(scratchPattern, "*", "1", 1), strings.Replace(pastedPattern, "*", "2", 1),
		filepath.Join(logs, LogName), filepath.Join(logs, OldLogName), filepath.Join(logs, CrashName),
		filepath.Join(logs, CallLogName), filepath.Join(logs, "mcp.3.jsonl"), filepath.Join(logs, audit.FileName),
		filepath.Join(standInsFolder, "812-1a2b-kx3e9f0-psd2"+standInJPEG),
		updatePendingName, installerResultName, filepath.Join(updateDirName, "reflib-0.2.0-amd64-installer.exe.part"),
		filepath.Join(datafiles.WebViewFolder, "EBWebView", "Local State"),
	}
	for _, kind := range dbcopy.Kinds {
		name := filepath.Base(dbcopy.Name(lib, kind, at))
		names = append(names, name, name+".tmp", name+"-wal")
	}
	return names
}

// fileNameConst is a constant that names a file.
var fileNameConst = regexp.MustCompile(`^[A-Za-z0-9_.*-]+\.(json|jsonl|db|log|png|jpg|scratch|bak|exe|txt|tmp|new|part|lock)$`)

// notInTheDataFolder are the constants of a file's name the app writes
// elsewhere, each with where.
var notInTheDataFolder = map[string]string{
	"uninstall.exe": "beside the app, written by the installer",
	"rl.exe":        "beside the app, the console program",
	"reflib.exe":    "beside the app, the app",
}

// A new name of a file the app gives in a constant fails here until the
// uninstaller and Settings › Storage know it (datafiles), or it is listed
// above as written elsewhere: the lists cannot drift from the code.
func TestEveryFileNameTheAppDeclaresIsKnown(t *testing.T) {
	for _, dir := range []string{".", filepath.Join("..", ".."), filepath.Join("..", "audit"), filepath.Join("..", "instance")} {
		for _, name := range declaredFileNames(t, dir) {
			if _, ok := notInTheDataFolder[name]; ok {
				continue
			}
			sample := strings.ReplaceAll(name, "*", "1")
			if datafiles.Of(sample) == datafiles.Foreign && datafiles.In(datafiles.LogsFolder, sample) == datafiles.Foreign {
				t.Errorf("%s declares %q, which datafiles does not know", dir, name)
			}
		}
	}
}

// declaredFileNames are the string constants of a package's files, tests
// aside, that look like a file's name.
func declaredFileNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if g, ok := decl.(*ast.GenDecl); ok && g.Tok == token.CONST {
				out = append(out, constFileNames(g)...)
			}
		}
	}
	return out
}

// constFileNames are a const block's string literals that look like a
// file's name.
func constFileNames(decl *ast.GenDecl) []string {
	var out []string
	for _, spec := range decl.Specs {
		for _, v := range spec.(*ast.ValueSpec).Values {
			lit, ok := v.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			if s, err := strconv.Unquote(lit.Value); err == nil && fileNameConst.MatchString(s) {
				out = append(out, s)
			}
		}
	}
	return out
}

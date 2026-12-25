package datafiles

import (
	"testing"

	"reflib/internal/testkit"
)

// Every name the app gives a file of the data folder is the app's, of its
// kind; a name of the owner's like one of them is not.
func TestOfNamesTheAppsFiles(t *testing.T) {
	cases := map[string]Kind{
		"library.db": Library, "Library.DB-wal": Library, "thumbs.db-shm": Thumbs,
		"vectors.db": Vectors, "textvectors.db-wal": TextVectors,
		"library.db.before-migration-20261201T100000.000Z.bak":   UpdateCopy,
		"library.db.before-migration.bak":                        UpdateCopy,
		"library.db.scheduled-20261201T100000.000Z.bak":          Scheduled,
		"library.db.scheduled-20261201T100000.000Z.bak.tmp":      Scheduled,
		"library.db.before-restore-20261201T100000.000Z.bak":     BeforeRestore,
		"library.db.before-restore-20261201T100000.000Z.bak-wal": BeforeRestore,
		"library.db.restoring":                                   Restoring,
		"library.db.restoring.tmp-wal":                           Restoring,
		"thumbs.db.damaged-20261201T100000Z-wal":                 SetAside,
		"library.db.failed-update-20261201T100000Z":              SetAside,
		"library.db-wal.failed-copy":                             SetAside,
		"window.json":                                            Record, "window.json.new": Record, "restore.json": Record, "restore.json.new": Record, "copies-folder.json": Record,
		"language.json": Record, "data-folder.json": Record, "update.json": Record, "installer-result.json": Record,
		"extensions-calling.json": Record, "extensions-containers.json": Record,
		"import-20261204-101500-unmatched.jsonl": Record,
		"reflib-export-123.scratch":              Scratch, "reflib-pasted-4567.png": Scratch,
		// The owner's.
		"notes.txt": Foreign, "library.db.mine": Foreign, "my-library.db": Foreign, "pasted-1.png": Foreign,
		"export-1.scratch": Foreign, "reflib-pasted-me.png": Foreign, "import-mine-unmatched.jsonl": Foreign,
		"window.json.old": Foreign,
	}
	for name, want := range cases {
		if got := Of(name); got != want {
			t.Errorf("Of(%q) = %q, want %q", name, got, want)
		}
	}
}

// Below the app's folders, only the names it writes are its.
func TestInNamesOnlyWhatTheAppWrote(t *testing.T) {
	testkit.Windows(t)
	cases := []struct {
		folder, rel string
		want        Kind
	}{
		{"updates", "smidja-explorer-1.2.0-amd64-installer.exe", Installer},
		{"updates", "smidja-explorer-1.2.0-rc1-amd64-installer.exe.part", Installer},
		{"updates", "notes.txt", Foreign},
		{"updates", "sub/smidja-explorer-1.2.0-amd64-installer.exe", Foreign},
		{"standins", "812-1a2b-kx3e9f0-psd2.jpg", StandIn},
		{"standins", "812-1a2b--kx3e9f0-raw1.png", StandIn},
		{"standins", "812-1a2b-kx3e9f0-video1-0.nut", StandIn},
		{"standins", "812-1a2b-kx3e9f0-video1.webp", StandIn},
		{"standins", "holiday.webp", Foreign},
		{"standins", "holiday.jpg", Foreign},
		{"standins", "a/812-1a2b-kx3e9f0-psd2.jpg", Foreign},
		{"webview", "EBWebView/Local State", WebView},
		{"webview", "EBWebView", Foreign},
		{"webview", "mine.txt", Foreign},
		{"logs", "reflib.log", AppLog},
		{"logs", "files.3.jsonl", FileLog},
		{"logs", "mcp.12.jsonl", CallLog},
		{"logs", "files.old.jsonl", Foreign},
		{"logs", "extensions.jsonl", ExtensionLog},
		{"logs", "metrics.jsonl", MetricsLog},
		{"logs", "metrics.2.jsonl", MetricsLog},
		{"logs", "extensions.4.jsonl", ExtensionLog},
		{"logs", "extensions/dead-links.log", ExtensionLog},
		{"logs", "extensions/Dead Links.log", Foreign},
		{"logs", "extensions/dead-links.txt", Foreign},
		{"logs", "extensions.old.jsonl", Foreign},
		{"extensions", "source-lookup/extension.json", Extension},
		{"extensions", "source-lookup/ui/compare/index.html", Extension},
		{"extensions", "source-lookup", Foreign},
		{"extensions", "notes.txt", Foreign},
		{"extensions", "My Tools/run.exe", Foreign},
		{"previews", "pixel-text/812_1a2b_kx3e9f0_1_32x16.png", Preview},
		{"previews", "pixel-text/812_1a2b_-kx3e9f0_1_0x0.unreadable.new", Preview},
		{"previews", "pixel-text/holiday.png", Foreign},
		{"previews", "Mine/812_1a2b_kx3e9f0_1_32x16.png", Foreign},
		{"previews", "812_1a2b_kx3e9f0_1_32x16.png", Foreign},
		{"pictures", "cat.png", Foreign},
	}
	for _, c := range cases {
		if got := In(c.folder, c.rel); got != c.want {
			t.Errorf("In(%q, %q) = %q, want %q", c.folder, c.rel, got, c.want)
		}
	}
}

// An extension's ID is the manifest's: lower-case letters, digits and "-",
// not first, at most 40.
func TestExtensionIDIsTheManifests(t *testing.T) {
	for id, want := range map[string]bool{
		"dead-links": true, "a": true, "0x": true, "abcdefghijklmnopqrstuvwxyz0123456789-abc": true,
		"": false, "-a": false, "Dead": false, "a b": false, "a_b": false, "..": false,
		"abcdefghijklmnopqrstuvwxyz0123456789-abcd": false,
	} {
		if got := ExtensionID(id); got != want {
			t.Errorf("ExtensionID(%q) = %v, want %v", id, got, want)
		}
	}
	if got := In(LogsFolder, ToolLog("dead-links")); got != ExtensionLog {
		t.Errorf("a tool's log is %q", got)
	}
	if got := In(ExtensionsFolder, ExtensionDir("dead-links")+"/extension.json"); got != Extension {
		t.Errorf("an unpacked archive's manifest is %q", got)
	}
}

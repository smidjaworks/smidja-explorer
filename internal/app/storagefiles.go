package app

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/audit"
	"reflib/internal/sqlitedb"
)

// The quick part of Settings › Storage that reads the app's own folders:
// the data folder's files, each put with the item it belongs to, and the
// models folder's packs, models and unfinished downloads. Both folders are
// the app's own; nothing of the owner's is read.

// The database files of the data folder.
const (
	libraryFile = "library.db"
	thumbsFile  = "thumbs.db"
	vectorsFile = "vectors.db"
)

// dataWhere is what the data folder's items are, by the names of their files.
var dataWhere = map[string]string{
	api.StorageLibrary:     "library.db, -wal, -shm",
	api.StorageBackups:     "library.db.before-migration-*.bak",
	api.StorageScheduled:   "library.db.scheduled-*.bak",
	api.StorageRestore:     "library.db.before-restore-*.bak",
	api.StorageThumbs:      "thumbs.db, -wal, -shm",
	api.StorageVectorsFile: "vectors.db, -wal, -shm",
	api.StorageFileLog:     `logs\` + audit.FileName + ", files.1 to 9",
	api.StorageAppLog:      `logs\` + LogName + ", " + OldLogName + ", " + CrashName,
	api.StorageSetAside:    "*.damaged-*, *" + sqlitedb.FailedInfix + "*",
}

// alwaysShown are the data folder's items listed even when they hold nothing.
var alwaysShown = []string{api.StorageLibrary, api.StorageBackups, api.StorageScheduled, api.StorageFileLog, api.StorageAppLog, api.StorageSetAside}

// dataItems sorts the data folder's files into their items. A folder that
// cannot be read gives the items that are always shown, empty.
func dataItems(dir string) []api.StorageItem {
	items := map[string]*api.StorageItem{}
	for _, kind := range alwaysShown {
		items[kind] = &api.StorageItem{Kind: kind, Where: dataWhere[kind]}
	}
	var others []string
	add := func(kind, name string, size int64) {
		if items[kind] == nil {
			items[kind] = &api.StorageItem{Kind: kind, Where: dataWhere[kind]}
		}
		items[kind].Bytes += size
		items[kind].Files++
		if kind == api.StorageOther && !slices.Contains(others, name) {
			others = append(others, name)
		}
	}
	walkData(dir, add)
	if o := items[api.StorageOther]; o != nil {
		o.Where = strings.Join(others, ", ")
	}
	items[api.StorageBackups].Spare = items[api.StorageBackups].Bytes - newestBackupBytes(dir)
	if t := items[api.StorageThumbs]; t != nil {
		t.Pending = true
	}
	if v := items[api.StorageVectorsFile]; v != nil {
		v.Pending = true
	}
	return sortedItems(items)
}

// newestBackupBytes is the size of the newest copy of library.db made
// before a database update; 0 when there is none.
func newestBackupBytes(dir string) int64 {
	newest, err := sqlitedb.NewestBackup(filepath.Join(dir, libraryFile))
	if err != nil || newest == "" {
		return 0
	}
	info, err := os.Stat(newest)
	if err != nil {
		return 0
	}
	return info.Size()
}

// walkData hands add every file of the data folder with its item: the top
// level by name, the logs folder by name, any other folder as other.
func walkData(dir string, add func(kind, name string, size int64)) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		switch {
		case e.IsDir() && strings.EqualFold(e.Name(), filepath.Base(LogDir(dir))):
			for name, size := range dirFiles(path, false) {
				add(logKind(name), `logs\`+name, size)
			}
		case e.IsDir():
			for _, size := range dirFiles(path, true) {
				add(api.StorageOther, e.Name()+`\`, size)
			}
		default:
			if size, ok := fileSize(path); ok {
				add(dataKind(e.Name()), e.Name(), size)
			}
		}
	}
}

// fileSize is the size of a regular file, read from the file itself: the
// size a folder's listing gives can lag behind a file held open and
// written to, as the log and a database's journal are.
func fileSize(path string) (int64, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0, false
	}
	return info.Size(), true
}

// dirFiles is the regular files of a folder by name, with their sizes; with
// deep, of every folder below it too, by their path below it.
func dirFiles(dir string, deep bool) map[string]int64 {
	out := map[string]int64{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return filepath.SkipDir // a folder that cannot be read counts as empty
		}
		if d.IsDir() && path != dir && !deep {
			return filepath.SkipDir
		}
		if size, ok := fileSize(path); ok && !d.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			out[rel] = size
		}
		return nil
	})
	return out
}

// dataKind is the item a file at the top of the data folder belongs to.
func dataKind(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, ".damaged-") || strings.Contains(lower, sqlitedb.FailedInfix):
		return api.StorageSetAside
	case strings.Contains(lower, ".before-migration") && strings.HasSuffix(lower, ".bak"):
		return api.StorageBackups
	case strings.Contains(lower, ".scheduled-") && strings.Contains(lower, ".bak"):
		return api.StorageScheduled
	case strings.Contains(lower, ".before-restore-") && strings.Contains(lower, ".bak"):
		return api.StorageRestore
	case isDatabase(lower, libraryFile):
		return api.StorageLibrary
	case isDatabase(lower, thumbsFile):
		return api.StorageThumbs
	case isDatabase(lower, vectorsFile):
		return api.StorageVectorsFile
	default:
		return api.StorageOther
	}
}

// isDatabase says whether a lower-case name is the database file or one of
// its journals.
func isDatabase(name, file string) bool {
	return name == file || name == file+"-wal" || name == file+"-shm"
}

// logKind is the item a file of the logs folder belongs to.
func logKind(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasPrefix(lower, "files.") && strings.HasSuffix(lower, ".jsonl"):
		return api.StorageFileLog
	case lower == LogName || lower == OldLogName || lower == CrashName:
		return api.StorageAppLog
	default:
		return api.StorageOther
	}
}

// sortedItems is the items largest first, then by kind and name.
func sortedItems(items map[string]*api.StorageItem) []api.StorageItem {
	out := make([]api.StorageItem, 0, len(items))
	for _, it := range items {
		out = append(out, *it)
	}
	slices.SortFunc(out, func(a, b api.StorageItem) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Kind, b.Kind), strings.Compare(a.Name, b.Name))
	})
	return out
}

// modelItems is the models folder's runtime packs, models and unfinished
// downloads; none when the folder is not there.
func modelItems(root string) []api.StorageItem {
	items := map[string]*api.StorageItem{}
	for _, sub := range []string{"runtime", "models"} {
		entries, err := os.ReadDir(filepath.Join(root, sub))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				addModelDir(items, sub, e.Name(), filepath.Join(root, sub, e.Name()))
			}
		}
	}
	return sortedItems(items)
}

// addModelDir adds one pack or model, its unfinished downloads apart.
func addModelDir(items map[string]*api.StorageItem, sub, name, dir string) {
	kind := api.StorageModel
	if sub == "runtime" {
		kind = api.StoragePack
	}
	for rel, size := range dirFiles(dir, true) {
		k := kind
		if kind == api.StorageModel && strings.HasSuffix(strings.ToLower(rel), ".part") {
			k = api.StoragePart
		}
		key := k + "/" + name
		if items[key] == nil {
			where := sub + `\` + name
			if k == api.StoragePart {
				where += `\*.part`
			}
			items[key] = &api.StorageItem{Kind: k, Name: name, Where: where}
		}
		items[key].Bytes += size
		items[key].Files++
	}
}

// existingAbove is the path, or the nearest folder above it that exists:
// a models folder not made yet is on the drive of its parent. Empty stays
// empty.
func existingAbove(path string) string {
	for path != "" {
		if _, err := os.Stat(path); err == nil {
			return path
		}
		up := filepath.Dir(path)
		if up == path {
			return path
		}
		path = up
	}
	return path
}

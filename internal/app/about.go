package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/notices"
	"reflib/internal/sqlitedb/dbcopy"
)

// The page "About and diagnostics" (board UiAbout): everything a bug report
// needs, as data. The UI writes it out, and "Copy details" puts that text on
// the clipboard. Nothing here is sent anywhere.

// About is what main.go finds at the start and the page shows.
type About struct {
	WebView        string // the version of the WebView2 runtime
	DatabaseFormat int    // how many migrations library.db has in this build
	Started        time.Time
}

// Diagnostics is what the page shows.
func (s *AppService) Diagnostics() (api.Diagnostics, error) {
	ctx := context.Background()
	lib, err := s.core.aboutLibrary(ctx)
	if err != nil {
		return api.Diagnostics{}, err
	}
	return api.Diagnostics{
		App:      s.aboutApp(),
		Worker:   s.aboutWorker(),
		Data:     s.core.aboutData(),
		Library:  lib,
		Problems: s.core.Problems.List(),
	}, nil
}

// aboutApp is the app's version and build, and what it runs on.
func (s *AppService) aboutApp() api.AboutApp {
	about := s.core.About
	app := api.AboutApp{
		Version:        s.version,
		BuiltMs:        builtMs(),
		DatabaseFormat: about.DatabaseFormat,
		WebView:        about.WebView,
		StartedMs:      ms(about.Started),
	}
	if v, err := s.core.Plat.SystemVersion(); err == nil && v.Build > 0 {
		app.Windows, app.WindowsBuild = windowsRelease(v.Major, v.Build), v.Build
	}
	return app
}

// windowsRelease is the name Windows goes by: 11 is still 10.0 inside, from
// build 22000 on.
func windowsRelease(major, build int) string {
	switch {
	case major == 10 && build >= 22000:
		return "11"
	case major == 10:
		return "10"
	default:
		return ""
	}
}

// builtMs is when the program file was written, which is when it was built.
func builtMs() int64 {
	exe, err := os.Executable()
	if err != nil {
		return 0
	}
	info, err := os.Stat(exe)
	if err != nil {
		return 0
	}
	return ms(info.ModTime())
}

// aboutWorker is the worker's state; a service without one says it starts.
func (s *AppService) aboutWorker() api.AboutWorker {
	if s.worker == nil {
		return api.AboutWorker{State: "starting", Formats: []string{}}
	}
	return s.worker.About()
}

// aboutData is the data folder, its database files, the room left on its
// drive and when library.db was last copied.
func (k *Core) aboutData() api.AboutData {
	data := api.AboutData{Path: k.DataDir, Files: databaseSizes(k.DataDir), FreeBytes: -1}
	if free, err := k.Plat.FreeSpace(k.DataDir); err == nil {
		data.FreeBytes = free
	}
	data.CopyMs, data.CopyKind = lastCopy(k.DataDir, data.Files)
	return data
}

// databaseSizes is the size of each database file in a folder, its
// journals counted in, in the order of their names.
func databaseSizes(dir string) []api.AboutFile {
	out := []api.AboutFile{}
	at := map[string]int{}
	for _, f := range databaseFiles(dir) {
		name := strings.TrimSuffix(strings.TrimSuffix(f.name, "-wal"), "-shm")
		i, ok := at[strings.ToLower(name)]
		if !ok {
			i = len(out)
			at[strings.ToLower(name)] = i
			out = append(out, api.AboutFile{Name: name})
		}
		out[i].Bytes += f.size
	}
	return out
}

// lastCopy is when the newest copy of a database file in dir was made,
// before a migration or on the schedule, and its kind; 0 and "" when there
// is none. Only library.db is copied.
func lastCopy(dir string, files []api.AboutFile) (int64, string) {
	var last dbcopy.Copy
	for _, f := range files {
		all, err := dbcopy.List(filepath.Join(dir, f.Name), dbcopy.Update, dbcopy.Scheduled)
		if newest := dbcopy.Newest(all); err == nil && newest.Made.After(last.Made) {
			last = newest
		}
	}
	return ms(last.Made), last.Kind
}

// copyKind is the kind of a copy of the file at path: an api.Copy
// constant, "" for none. The copy older builds made is one before an
// update.
func copyKind(path, copyPath string) string {
	if copyPath == "" {
		return ""
	}
	if kind, _, ok := dbcopy.Parse(path, copyPath); ok {
		return kind
	}
	return api.CopyBeforeUpdate
}

// aboutLibrary counts the library folders, their files, the missing files
// and the background jobs.
func (k *Core) aboutLibrary(ctx context.Context) (api.AboutLibrary, error) {
	dirs, err := k.libraryDirs(ctx)
	if err != nil {
		return api.AboutLibrary{}, storeError(err, errNotBuilt())
	}
	var out api.AboutLibrary
	for _, d := range dirs {
		out.Folders++
		out.Files += d.Files
		if d.State != api.ScanMissing {
			out.Connected++
		}
	}
	if out.Missing, err = k.missingCount(ctx); err != nil {
		return api.AboutLibrary{}, storeError(err, errNotBuilt())
	}
	jobs, err := k.JobStatus(ctx)
	if err != nil {
		return api.AboutLibrary{}, err
	}
	for _, j := range jobs {
		out.JobsWaiting += j.Pending + j.Running
		out.JobsFailed += j.Failed
	}
	return out, nil
}

// Licences is the list the build embedded (internal/notices).
func (s *AppService) Licences() (api.Licences, error) {
	set, err := notices.Load()
	if err != nil {
		return api.Licences{}, err
	}
	out := api.Licences{Parts: make([]api.LicensedPart, 0, len(set.Components)), Texts: set.Texts}
	for _, c := range set.Components {
		out.Parts = append(out.Parts, api.LicensedPart{
			Name: c.Name, Version: c.Version, Licence: c.Licence, Part: c.Part, URL: c.URL, Text: c.Text,
		})
	}
	return out, nil
}

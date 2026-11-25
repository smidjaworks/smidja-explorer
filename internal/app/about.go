package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/notices"
	"reflib/internal/sqlitedb"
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
	data.CopyMs = lastCopyMs(k.DataDir)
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

// lastCopyMs is when the newest copy made before a migration was written; 0
// when there is none.
func lastCopyMs(dir string) int64 {
	copies, err := filepath.Glob(filepath.Join(dir, "*"+sqlitedb.BackupSuffix))
	if err != nil {
		return 0
	}
	var last time.Time
	for _, path := range copies {
		if info, err := os.Stat(path); err == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
	}
	return ms(last)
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
	jobs, err := k.jobStatus(ctx)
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

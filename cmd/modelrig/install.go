package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/app"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/modelmanager"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/models"
	"reflib/internal/platform"
	"reflib/internal/update"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// appVersion is the version bin/smidja-explorer.exe records; written into the new
// library so the app does not take it for one opened by another version.
const appVersion = update.Version

// The settings the rig writes, as the app keeps them: the models folder
// (internal/models) and the heavy work's rules (internal/app).
const (
	settingModelsFolder = "models.folder"
	settingRules        = "backgroundRules"
)

// The models put in their roles, with the folder of the spike that holds
// each one's files.
var roleModels = []struct {
	role   c.ModelRole
	id     string
	folder string
}{
	{c.RoleEmbedderImage, "siglip2-so400m-16-384-v1", "siglip2"},
	{c.RoleTaggerImage, "pixai-tagger-v0.9", "pixai"},
	{c.RoleTaggerImagePhoto, "joytag-v1", "joytag"},
}

// installWait is how long one install and its check may take.
const installWait = 15 * time.Minute

type installOptions struct {
	data, lib, models, from, hold, worker string
}

func parseInstall(args []string) (installOptions, error) {
	var o installOptions
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	data := dataFlag(fs)
	fs.StringVar(&o.lib, "lib", "", "the folder to mark as a library folder (required)")
	fs.StringVar(&o.models, "models", "", "the models folder (required)")
	fs.StringVar(&o.from, "from", "", "the folder holding models\\ and dl\\ as the spike left them (required)")
	fs.StringVar(&o.hold, "hold", "", "a program whose run holds heavy work")
	fs.StringVar(&o.worker, "worker", filepath.Join("bin", worker.ExeName), "the worker")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.data = *data
	if o.data == "" || o.lib == "" || o.models == "" || o.from == "" {
		return o, errors.New("-data, -lib, -models and -from are required")
	}
	return o, nil
}

func runInstall(ctx context.Context, args []string) error {
	o, err := parseInstall(args)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(o.data, 0o755); err != nil {
		return err
	}
	lib, err := openLibrary(ctx, o.data)
	if err != nil {
		return err
	}
	defer lib.Close()
	if err := prepareLibrary(ctx, lib, o); err != nil {
		return err
	}
	mgr, stop, err := newManager(lib, o.worker)
	if err != nil {
		return err
	}
	defer stop()
	cat := mgr.Catalogue()
	if err := placeAll(cat, o); err != nil {
		return err
	}
	return installAll(ctx, lib, mgr, cat)
}

// prepareLibrary records the app's version, marks the library folder, and
// stores the models folder and the program that holds heavy work.
func prepareLibrary(ctx context.Context, lib *sqlitelib.Library, o installOptions) error {
	if err := datafolder.RecordVersion(ctx, lib, appVersion); err != nil {
		return err
	}
	d, err := lib.EnsureDir(ctx, c.CleanDirPath(o.lib))
	if err != nil {
		return err
	}
	if err := lib.SetLibrary(ctx, d.ID, true); err != nil {
		return err
	}
	if err := putJSON(ctx, lib, settingModelsFolder, o.models); err != nil {
		return err
	}
	rules := app.DefaultBackgroundRules
	if o.hold != "" {
		rules.Programs = []string{o.hold}
	}
	return putJSON(ctx, lib, settingRules, rules)
}

func putJSON(ctx context.Context, lib *sqlitelib.Library, key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return lib.PutSetting(ctx, key, string(data))
}

// newManager is the model manager over lib, with a worker of its own for
// the known-answer checks, which checks the pack before load_runtime.
func newManager(lib *sqlitelib.Library, exe string) (*modelmanager.Manager, func(), error) {
	exe, err := filepath.Abs(exe)
	if err != nil {
		return nil, nil, err
	}
	mgr, err := modelmanager.NewManager(lib, platform.New(), platform.NewFiles(), filepath.Dir(exe), c.NewRun(time.Now()))
	if err != nil {
		return nil, nil, err
	}
	sup := worker.NewSupervisor(exe, io.Discard, nil)
	sup.SetPackCheck(mgr.VerifyPack)
	go sup.Run()
	mgr.Runtime = func() modelmanager.Runtime { return sup }
	return mgr, func() { mgr.Stop(); sup.Stop() }, nil
}

// placeAll links every file of the pack and the three models from the
// spike's folder to where a download would have put it.
func placeAll(cat models.Catalogue, o installOptions) error {
	pack, ok := cat.Pack()
	if !ok {
		return errors.New("the catalogue has no runtime pack")
	}
	dl := filepath.Join(o.from, "dl")
	for _, f := range pack.Files {
		src, err := findFile(dl, filepath.Base(f.Name), f.Size)
		if err != nil {
			return err
		}
		if err := link(src, filepath.Join(o.models, "runtime", pack.Version, "download", f.Name)); err != nil {
			return err
		}
	}
	for _, m := range roleModels {
		e, ok := cat.Entry(m.id)
		if !ok {
			return fmt.Errorf("the catalogue has no %s", m.id)
		}
		for _, f := range e.Files {
			src := filepath.Join(o.from, "models", m.folder, filepath.FromSlash(f.Name))
			if err := link(src, filepath.Join(o.models, "models", m.id, filepath.FromSlash(f.Name))); err != nil {
				return err
			}
		}
	}
	return nil
}

// findFile finds a file by name and size below dir.
func findFile(dir, name string, size int64) (string, error) {
	found := ""
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found != "" || d.IsDir() || d.Name() != name {
			return err
		}
		if info, err := d.Info(); err == nil && info.Size() == size {
			found = path
		}
		return nil
	})
	if err == nil && found == "" {
		err = fmt.Errorf("%s of %d bytes is not below %s", name, size, dir)
	}
	return found, err
}

// link makes dst a hard link of src, unless dst is there.
func link(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Link(src, dst)
}

// installAll installs the pack, then each model, accepting the licences
// shown, waits for each to be ready, and puts the models in their roles.
func installAll(ctx context.Context, lib *sqlitelib.Library, mgr *modelmanager.Manager, cat models.Catalogue) error {
	if f := mgr.Features(); !f.On {
		return fmt.Errorf("the model features are off here: %s", f.Reason)
	}
	pack, _ := cat.Pack()
	ids := []string{pack.ID}
	for _, m := range roleModels {
		ids = append(ids, m.id)
	}
	for _, id := range ids {
		if err := installOne(ctx, lib, mgr, cat, id); err != nil {
			return err
		}
	}
	for _, m := range roleModels {
		if err := mgr.Select(ctx, m.role, m.id); err != nil {
			return fmt.Errorf("%s in %s: %w", m.id, m.role, err)
		}
		fmt.Printf("modelrig: %s holds %s\n", m.id, m.role)
	}
	return nil
}

// installOne downloads (from the linked files) and checks one entry.
func installOne(ctx context.Context, lib *sqlitelib.Library, mgr *modelmanager.Manager, cat models.Catalogue, id string) error {
	if row, err := lib.Model(ctx, id); err == nil && row.State == c.ModelReady {
		fmt.Printf("modelrig: %s is ready already\n", id)
		return nil
	}
	e, _ := cat.Entry(id)
	if err := mgr.Download(ctx, id, e.LicenceKey()); err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	return waitReady(ctx, lib, id)
}

// waitReady waits for a model's state to settle.
func waitReady(ctx context.Context, lib *sqlitelib.Library, id string) error {
	deadline := time.Now().Add(installWait)
	last := ""
	for time.Now().Before(deadline) {
		row, err := lib.Model(ctx, id)
		if err != nil {
			return err
		}
		if now := string(row.State) + " " + row.StateDetail; now != last {
			fmt.Printf("modelrig: %s: %s\n", id, now)
			last = now
		}
		switch row.State {
		case c.ModelReady:
			return nil
		case c.ModelFailed, c.ModelFailedCheck, c.ModelPaused, c.ModelDisabled:
			return fmt.Errorf("%s: %s %s", id, row.State, row.StateDetail)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("%s: not ready after %s", id, installWait)
}

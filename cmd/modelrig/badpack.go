package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"reflib/internal/library/sqlitelib"
	"reflib/internal/models"
	"reflib/internal/platform"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// badpack: a copy of the installed pack with one file's bytes changed (its
// size kept) is refused before load_runtime: the worker is never asked to
// load it, and the pack's row turns failed with the file named. The data
// folder and the pack are copied into -out first; neither original is
// changed.

// damaged is the file of the pack whose copy gets a changed byte: a small
// one, so the copy is quick.
const damaged = "cudnn64_9.dll"

func runBadPack(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("badpack", flag.ContinueOnError)
	data := fs.String("data", "", "the scratch data folder whose pack is copied (required; the app stopped)")
	out := fs.String("out", "", "an empty scratch folder for the copies (required)")
	exe := fs.String("worker", filepath.Join("bin", worker.ExeName), "the worker")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *data == "" || *out == "" {
		return errors.New("-data and -out are required")
	}
	lib, packDir, err := copyDataAndPack(ctx, *data, *out)
	if err != nil {
		return err
	}
	defer lib.Close()
	return tryBrokenPack(ctx, lib, packDir, *exe)
}

// copyDataAndPack copies library.db into out\data, links the pack into
// out\models with one file copied and damaged, and points the copy's
// models folder there.
func copyDataAndPack(ctx context.Context, data, out string) (*sqlitelib.Library, string, error) {
	dataCopy := filepath.Join(out, "data")
	for _, name := range []string{sqlitelib.FileName, sqlitelib.FileName + "-wal"} {
		if err := copyFile(filepath.Join(data, name), filepath.Join(dataCopy, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, "", err
		}
	}
	lib, err := sqlitelib.Open(ctx, filepath.Join(dataCopy, sqlitelib.FileName))
	if err != nil {
		return nil, "", err
	}
	from, err := settingPath(ctx, lib, settingModelsFolder)
	if err != nil {
		_ = lib.Close()
		return nil, "", err
	}
	models := filepath.Join(out, "models")
	if err := copyPack(filepath.Join(from, "runtime"), filepath.Join(models, "runtime")); err != nil {
		_ = lib.Close()
		return nil, "", err
	}
	if err := putJSON(ctx, lib, settingModelsFolder, models); err != nil {
		_ = lib.Close()
		return nil, "", err
	}
	return lib, models, nil
}

func settingPath(ctx context.Context, lib *sqlitelib.Library, key string) (string, error) {
	raw, ok, err := lib.Setting(ctx, key)
	if err != nil || !ok {
		return "", fmt.Errorf("no setting %s: %w", key, err)
	}
	return strings.Trim(strings.ReplaceAll(raw, `\\`, `\`), `"`), nil
}

// copyPack links the pack's libraries and copies its other files; the
// damaged one is copied with one byte changed.
func copyPack(from, to string) error {
	return filepath.WalkDir(from, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.Contains(path, string(filepath.Separator)+"download"+string(filepath.Separator)) {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		switch {
		case d.Name() == damaged:
		case strings.HasSuffix(d.Name(), ".dll"): // never written: linked
			return link(path, target)
		default: // the record and the manifest, which a check may write
			return copyFile(path, target)
		}
		if err := copyFile(path, target); err != nil {
			return err
		}
		return flipByte(target, 4096)
	})
}

func copyFile(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	dst, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return err
	}
	return dst.Close()
}

// flipByte inverts the byte at off.
func flipByte(path string, off int64) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	b := make([]byte, 1)
	if _, err := f.ReadAt(b, off); err != nil {
		return err
	}
	b[0] = ^b[0]
	_, err = f.WriteAt(b, off)
	return err
}

// lockedBuffer is the worker's log, written by the supervisor's reader.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// tryBrokenPack asks a real worker for a model with the damaged pack, as
// the app does at its start, and reports what the worker was sent.
func tryBrokenPack(ctx context.Context, lib *sqlitelib.Library, packDir, exe string) error {
	exe, err := filepath.Abs(exe)
	if err != nil {
		return err
	}
	mgr, err := models.NewManager(lib, platform.New(), platform.NewFiles(), filepath.Dir(exe))
	if err != nil {
		return err
	}
	logs := &lockedBuffer{}
	sup := worker.NewSupervisor(exe, logs, nil)
	sup.SetPackCheck(mgr.VerifyPack)
	sup.SetPackSource(func() (c.LoadRuntimeParams, bool) { return mgr.RuntimeParams(context.Background()) })
	mgr.Runtime = func() models.Runtime { return sup }
	go sup.Run()
	defer sup.Stop()
	pack, _ := mgr.Catalogue().Pack()
	params, _ := mgr.RuntimeParams(ctx)
	fmt.Printf("modelrig: the pack's copy at %s, %s changed\n", params.Dir, damaged)
	_, loadErr := sup.LoadRuntime(ctx, params)
	row, err := lib.Model(ctx, pack.ID)
	if err != nil {
		return err
	}
	sent := strings.Contains(logs.String(), "onnxruntime")
	fmt.Printf("modelrig: load_runtime answered %v\n", loadErr)
	fmt.Printf("modelrig: the pack's row: %s %s; the worker loaded ONNX Runtime: %v\n", row.State, row.StateDetail, sent)
	if !errors.Is(loadErr, worker.ErrPackBroken) || row.State != c.ModelFailed || sent || packDir == "" {
		return errors.New("the damaged pack was not refused before load_runtime")
	}
	fmt.Println("ok   a damaged pack file is refused before load_runtime")
	return nil
}

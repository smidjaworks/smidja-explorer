package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/app"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/thumbs/sqlitethumbs"
)

func TestADamagedThumbsFileIsSetAsideAndMadeAgain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, sqlitethumbs.FileName)
	junk := bytes.Repeat([]byte("not a database "), 1000)
	if err := os.WriteFile(path, junk, 0o644); err != nil {
		t.Fatal(err)
	}
	thumbs, remade, err := openThumbs(context.Background(), path)
	if err != nil || !remade {
		t.Fatalf("remade %v, %v", remade, err)
	}
	_ = thumbs.Close()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	kept := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "thumbs.db.damaged-") && !strings.HasSuffix(e.Name(), "-wal") && !strings.HasSuffix(e.Name(), "-shm") {
			got, _ := os.ReadFile(filepath.Join(dir, e.Name()))
			kept = bytes.Equal(got, junk)
		}
	}
	if !kept {
		t.Errorf("the damaged file is not kept as it was: %v", entries)
	}
}

func TestAWholeThumbsFileIsOpenedAsItIs(t *testing.T) {
	path := filepath.Join(t.TempDir(), sqlitethumbs.FileName)
	for range 2 {
		thumbs, remade, err := openThumbs(context.Background(), path)
		if err != nil || remade {
			t.Fatalf("remade %v, %v", remade, err)
		}
		_ = thumbs.Close()
	}
}

func TestTheLastVersionIsReadWithoutChangingTheLibrary(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), sqlitelib.FileName)
	if got := lastVersion(path); got != "" {
		t.Errorf("no library gave %q", got)
	}
	lib, err := sqlitelib.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.RecordVersion(ctx, lib, "0.0.9"); err != nil {
		t.Fatal(err)
	}
	_ = lib.Close()
	if got := lastVersion(path); got != "0.0.9" {
		t.Errorf("last version %q", got)
	}
}

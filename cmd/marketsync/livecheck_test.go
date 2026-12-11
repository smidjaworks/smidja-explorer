package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPublicKeyOf(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "key.json")
	if err := os.WriteFile(file, []byte(`{"private":"x","public":"AAAA+/=="}`), 0o644); err != nil {
		t.Fatal(err)
	}
	k, err := publicKeyOf(file)
	if err != nil || k != "AAAA+/==" {
		t.Fatalf("got %q, %v", k, err)
	}
	if err := os.WriteFile(file, []byte(`{"private":"x"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := publicKeyOf(file); err == nil {
		t.Fatal("a key file without a public key was accepted")
	}
}

// The last state revokes the update, and only that state does.
func TestWriteConfigRevokesTheUpdate(t *testing.T) {
	dir := t.TempDir()
	for _, revoked := range []bool{false, true} {
		path := filepath.Join(dir, "static.json")
		if err := writeLiveConfig(path, "KEY", revoked); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var cfg struct {
			Revoked *struct {
				Versions []struct{ Name, Version string }
			}
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		if (cfg.Revoked != nil) != revoked {
			t.Fatalf("revoked %v: got %s", revoked, data)
		}
		if revoked && (cfg.Revoked.Versions[0].Name != livePublisher+"."+liveID || cfg.Revoked.Versions[0].Version != liveSecond) {
			t.Fatalf("got %s", data)
		}
	}
}

func TestTheUpdateAsksForMore(t *testing.T) {
	first := liveManifest(liveFirst)["permissions"].([]string)
	second := liveManifest(liveSecond)["permissions"].([]string)
	if len(second) != len(first)+1 {
		t.Fatalf("first %v, second %v", first, second)
	}
}

func TestClearFixtureLeavesOtherFolders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mine.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := clearFixture(dir); err == nil {
		t.Fatal("a folder that is no fixture was emptied")
	}
	if _, err := os.Stat(filepath.Join(dir, "mine.txt")); err != nil {
		t.Fatal("its file is gone")
	}
}

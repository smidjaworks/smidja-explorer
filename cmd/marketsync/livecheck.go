package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/livecheck"
)

// The market live check's extension: one publisher, two versions, the second
// asking for one permission more, so an update has something to show.
const (
	livePublisher = "livecheck"
	liveID        = "market-check"
	liveFirst     = "1.0.0"
	liveSecond    = "1.1.0"
)

// The fixture's three states of the source, each a folder the check serves
// in turn (build/livecheck/checks/market.json): the first version, the
// update, the update revoked.
const (
	stateFirst   = "first"
	stateUpdate  = "update"
	stateRevoked = "revoked"
)

// writeFixture writes the market live check's fixture into out: the three
// states, each a static source built by `marketplace static` and signed by a
// key made for this fixture alone, and vars.json with the source's address
// and public key, which the check types into Add a source. The key is never
// kept: it is made in scratch and gone with it.
func writeFixture(from, scratch, out string) error {
	// The marketplace's programs run in its checkout, so every path they
	// are given is a full one.
	out, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if err := clearFixture(out); err != nil {
		return err
	}
	key := filepath.Join(scratch, "live-key.json")
	if err := run(from, mktCmd, "keygen", "-out", key); err != nil {
		return err
	}
	public, err := publicKeyOf(key)
	if err != nil {
		return err
	}
	pkgs, err := packVersions(from, scratch, key)
	if err != nil {
		return err
	}
	if err := buildStates(from, scratch, out, key, public, pkgs); err != nil {
		return err
	}
	vars := map[string]string{"address": "http://" + livecheck.ServeAddress + "/", "key": public}
	data, err := json.MarshalIndent(vars, "", " ")
	if err != nil {
		return err
	}
	fmt.Printf("marketsync: the live check's fixture in %s\n", out)
	return os.WriteFile(filepath.Join(out, livecheck.VarsFile), data, 0o644)
}

// clearFixture empties out when it is missing or holds an earlier fixture;
// any other folder is left alone.
func clearFixture(out string) error {
	entries, err := os.ReadDir(out)
	if errors.Is(err, os.ErrNotExist) {
		return os.MkdirAll(out, 0o755)
	}
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		if _, err := os.Stat(filepath.Join(out, livecheck.VarsFile)); err != nil {
			return fmt.Errorf("%s holds files and no earlier fixture: give an empty folder", out)
		}
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	return os.MkdirAll(out, 0o755)
}

// publicKeyOf reads the public key of a key file mkt keygen wrote.
func publicKeyOf(keyFile string) (string, error) {
	var key struct {
		Public string `json:"public"`
	}
	raw, err := os.ReadFile(keyFile)
	if err == nil {
		err = json.Unmarshal(raw, &key)
	}
	if err == nil && key.Public == "" {
		err = errors.New("no public key in it")
	}
	if err != nil {
		return "", fmt.Errorf("the key made: %w", err)
	}
	return key.Public, nil
}

// packVersions writes the extension's two versions and packs each, signed;
// it gives the package of each version.
func packVersions(from, scratch, key string) (map[string]string, error) {
	out := map[string]string{}
	for _, v := range []string{liveFirst, liveSecond} {
		src := filepath.Join(scratch, "src-"+v)
		if err := writeExtension(src, v); err != nil {
			return nil, err
		}
		pkg := filepath.Join(scratch, liveID+"-"+v+".smidja-extension")
		if err := run(from, mktCmd, "pack", "-kind", "extension", "-dir", src, "-key", key, "-out", pkg); err != nil {
			return nil, err
		}
		out[v] = pkg
	}
	return out, nil
}

// buildStates builds each state from its packages and configuration. The
// serials are the build's time in seconds, so the states are a second apart:
// each is newer than the one before, as a real source's next build is.
func buildStates(from, scratch, out, key, public string, pkgs map[string]string) error {
	states := []struct {
		name     string
		versions []string
		revoked  bool
	}{
		{stateFirst, []string{liveFirst}, false},
		{stateUpdate, []string{liveFirst, liveSecond}, false},
		{stateRevoked, []string{liveFirst, liveSecond}, true},
	}
	for i, s := range states {
		if i > 0 {
			time.Sleep(1100 * time.Millisecond)
		}
		dir := filepath.Join(scratch, "packages-"+s.name)
		if err := copyPackages(dir, s.versions, pkgs); err != nil {
			return err
		}
		cfg := filepath.Join(scratch, "static-"+s.name+".json")
		if err := writeLiveConfig(cfg, public, s.revoked); err != nil {
			return err
		}
		err := run(from, marketCmd, "static", "-config", cfg, "-packages", dir, "-key", key, "-out", filepath.Join(out, s.name))
		if err != nil {
			return err
		}
	}
	return nil
}

func copyPackages(dir string, versions []string, pkgs map[string]string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, v := range versions {
		data, err := os.ReadFile(pkgs[v])
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(pkgs[v])), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// writeLiveConfig writes a state's configuration: the one publisher, signing
// with the source's own key, and in the last state the update revoked.
func writeLiveConfig(path, public string, revoked bool) error {
	cfg := map[string]any{
		"products":   []any{map[string]any{"id": "explorer", "name": "smidja explorer", "kinds": []string{"extension"}}},
		"indexTtl":   "168h",
		"publishers": []any{map[string]any{"id": livePublisher, "name": "Live check", "keys": []string{public}}},
	}
	if revoked {
		cfg["revoked"] = map[string]any{"versions": []any{map[string]any{
			"kind": "extension", "name": livePublisher + "." + liveID, "version": liveSecond,
			"reason": "Revoked by the live check", "at": time.Now().UTC().Format(time.RFC3339),
		}}}
	}
	data, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

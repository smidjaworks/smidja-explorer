package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/instance"
	"reflib/internal/livecheck"
	"reflib/internal/ownfiles"
	"reflib/internal/update"
)

// latestName is GitHub's answer for the newest release, as the fixture serves it.
const latestName = "latest.json"

// livecheckCommand writes the fixture of the installer's live check (build/livecheck/checks/installer.json) into
// a folder's fixture/: the installers of this version and of the next, their app built with an update address on
// the sandbox's loopback and the public half of a key made here and never written; the next one as a release,
// signed by that key (good) and by another (bad); and vars.json with the two versions. It needs the portable
// folder and bin/smidja-setup.exe, which the task livecheck:installer builds first.
func livecheckCommand(root string, args []string) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	root, err := filepath.Abs(root) // makensis reads a relative path from its script's folder
	if err != nil {
		return err
	}
	out, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	old, err := currentVersion(root)
	if err != nil {
		return err
	}
	next, err := nextPatch(old)
	if err != nil {
		return err
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	s := settings{Updates: "http://" + livecheck.ServeAddress + "/" + latestName, PublicKey: base64.StdEncoding.EncodeToString(pub)}
	fixture := filepath.Join(out, "fixture")
	if err := buildBoth(root, out, fixture, s, old, next); err != nil {
		return err
	}
	if err := serveBoth(fixture, next, key); err != nil {
		return err
	}
	return writeJSON(filepath.Join(fixture, livecheck.VarsFile), map[string]string{"old": old, "new": next})
}

func nextPatch(version string) (string, error) {
	at := strings.LastIndex(version, ".") + 1
	patch, err := strconv.Atoi(version[at:])
	return version[:at] + strconv.Itoa(patch+1), err
}

// buildBoth builds the two versions' installers side by side, after the program's resources, which they share.
func buildBoth(root, out, fixture string, s settings, versions ...string) error {
	if err := os.MkdirAll(fixture, 0o755); err != nil {
		return err
	}
	syso := inRoot(root, "cmd/smidja-explorer/wails_windows_amd64.syso")
	err := tool(inRoot(root, "build"), "wails3", "generate", "syso", "-arch", "amd64", "-icon", "windows/icon.ico",
		"-manifest", "windows/wails.exe.manifest", "-info", "windows/info.json", "-out", syso)
	if err != nil {
		return err
	}
	defer os.Remove(syso)
	built := make(chan error, len(versions))
	for _, v := range versions {
		go func() { built <- buildInstaller(root, filepath.Join(out, "build", v), fixture, v, s) }()
	}
	var errs []error
	for range versions {
		errs = append(errs, <-built)
	}
	return errors.Join(errs...)
}

// buildInstaller builds the app as version and packs it, with the portable folder's other files, into its installer.
func buildInstaller(root, scratch, to, version string, s settings) error {
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		return err
	}
	overlay, err := versionOverlay(root, scratch, version)
	if err != nil {
		return err
	}
	app := filepath.Join(scratch, instance.Program)
	flags := "-w -s -H windowsgui -X reflib/internal/update.ReleasesURL=" + s.Updates + " -X reflib/internal/update.PublicKey=" + s.PublicKey
	err = tool(root, "go", "build", "-overlay", overlay, "-tags", "production", "-trimpath", "-buildvcs=false",
		"-ldflags", flags, "-o", app, "./cmd/smidja-explorer")
	if err != nil {
		return err
	}
	if err := builtWith(app, s); err != nil {
		return err
	}
	list, err := listWith(root, scratch, app)
	if err != nil {
		return err
	}
	return tool(root, "makensis", "-V2", "-WX", "-DFAST_COMPRESSOR", "-DINFO_PRODUCTVERSION="+version, "-DARG_WAILS_AMD64_BINARY="+app,
		"-DPORTABLE_FILES="+list, "-DSMIDJASETUP="+inRoot(root, "bin/smidja-setup.exe"), "-DOUT_DIR="+to,
		inRoot(root, "build/windows/nsis/project.nsi"))
}

// listWith is the installer's list of the portable folder's files with app in place of the app there.
func listWith(root, scratch, app string) (string, error) {
	portable := inRoot(root, "bin/portable")
	files, err := os.ReadFile(filepath.Join(portable, "installer-files.nsh"))
	if err != nil {
		return "", err
	}
	shipped := `"` + filepath.Join(portable, instance.AppName, instance.Program) + `"`
	if !strings.Contains(string(files), shipped) {
		return "", fmt.Errorf("installer-files.nsh does not take %s", shipped)
	}
	list := filepath.Join(scratch, "installer-files.nsh")
	return list, os.WriteFile(list, []byte(strings.ReplaceAll(string(files), shipped, `"`+app+`"`)), 0o644)
}

// versionOverlay is a go build overlay that gives the app another version, leaving the checkout as it is.
func versionOverlay(root, scratch, version string) (string, error) {
	source := inRoot(root, places[0].file)
	data, err := os.ReadFile(source)
	if err != nil {
		return "", err
	}
	changed := filepath.Join(scratch, "build.go.txt")
	if err := os.WriteFile(changed, places[0].with(data, version), 0o644); err != nil {
		return "", err
	}
	overlay := filepath.Join(scratch, "overlay.json")
	return overlay, writeJSON(overlay, map[string]map[string]string{"Replace": {source: changed}})
}

// serveBoth writes the next version as a release twice: signed by the key built in, and by another.
func serveBoth(fixture, version string, key ed25519.PrivateKey) error {
	_, other, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	installer := filepath.Join(fixture, update.InstallerName(version))
	return errors.Join(
		serveRelease(filepath.Join(fixture, "good"), installer, version, key),
		serveRelease(filepath.Join(fixture, "bad"), installer, version, other),
	)
}

// serveRelease writes a release as GitHub answers it: latest.json and the files it names.
func serveRelease(dir, installer, version string, key ed25519.PrivateKey) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := filepath.Base(installer)
	if err := ownfiles.Copy(installer, filepath.Join(dir, name), ownfiles.CopyOptions{}); err != nil {
		return err
	}
	sum, err := sumOf(installer)
	if err != nil {
		return err
	}
	info, err := os.Stat(installer)
	if err != nil {
		return err
	}
	sums := []byte(sum + "  " + name + "\n")
	sig := ed25519.Sign(key, sums)
	at := "http://" + livecheck.ServeAddress + "/"
	asset := func(name string, size int) map[string]any {
		return map[string]any{"name": name, "browser_download_url": at + name, "size": size}
	}
	return errors.Join(
		os.WriteFile(filepath.Join(dir, update.SumsName), sums, 0o644),
		os.WriteFile(filepath.Join(dir, update.SignatureName), sig, 0o644),
		writeJSON(filepath.Join(dir, latestName), map[string]any{
			"tag_name": "v" + version, "name": version, "published_at": "2026-12-21T08:00:00Z", "html_url": at,
			"body":   "The update of the live check.\n\n- Nothing new but the number.\n",
			"assets": []any{asset(name, int(info.Size())), asset(update.SumsName, len(sums)), asset(update.SignatureName, len(sig))},
		}),
	)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// tool runs a program of the build in dir; what it writes is shown.
func tool(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

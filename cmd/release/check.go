package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// checkCommand says everything that stops a release of this version, all at once, before the long build: the
// files disagree on the version, What is new lacks its section, the key is missing or another, the tree has
// uncommitted changes, or the version was released already.
func checkCommand(root string, args []string) error {
	if err := noArgs(args); err != nil {
		return err
	}
	version, err := currentVersion(root)
	errs := []error{err}
	if version != "" {
		_, err = notes(root, version)
		errs = append(errs, err, notTagged(root, version))
	}
	s, err := readSettings(root)
	if err == nil {
		_, err = readKey(s)
	}
	if s.Updates == "" {
		errs = append(errs, fmt.Errorf("updates is empty in %s", settingsFile))
	}
	errs = append(errs, err, committed(root))
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("not ready to release %s:\n%w", version, err)
	}
	fmt.Printf("release: %s is ready to build\n", version)
	return nil
}

// committed is an error when a release would hold changes no commit has.
func committed(root string) error {
	out, err := git(root, "status", "--porcelain")
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("uncommitted changes:\n%s", out)
	}
	return nil
}

// notTagged is an error when this clone has the version's tag.
func notTagged(root, version string) error {
	out, err := git(root, "tag", "--list", "v"+version)
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("v%s is tagged already: go run ./cmd/release version <the next>", version)
	}
	return nil
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

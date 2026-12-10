package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// sharedName is the folder of smidja-extensions, beside this module.
const sharedName = "smidja-extensions"

// git runs git in dir and gives its output.
func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// gitHead is the commit dir's HEAD names.
func gitHead(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "HEAD")
	return strings.TrimSpace(string(out)), err
}

// gitFiles are the paths of the files of the commit that copies may pick.
func gitFiles(dir, commit string) ([]string, error) {
	out, err := git(dir, "ls-tree", "-r", "--name-only", commit, "--", schemaPath, examples, packages)
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

// gitShow is a file's bytes as the commit holds them.
func gitShow(dir, commit, name string) ([]byte, error) {
	return git(dir, "show", commit+":"+name)
}

// findShared finds smidja-extensions beside the module at root, or beside
// its main checkout when root is a worktree of it.
func findShared(root string) (string, error) {
	tried := []string{filepath.Join(root, "..", sharedName)}
	if common, err := git(root, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		checkout := filepath.Dir(strings.TrimSpace(string(common)))
		tried = append(tried, filepath.Join(checkout, "..", sharedName))
	}
	for _, dir := range tried {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", errors.New("no " + sharedName + " folder at " + strings.Join(tried, " or ") + "; give -from")
}

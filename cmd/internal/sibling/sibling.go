// Package sibling reads the project's other repositories, checked out
// beside this one, for the tools that copy from them (cmd/extsync,
// cmd/marketsync): Find finds one, Git asks it and Head is its commit.
package sibling

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Git runs git in dir and gives its output.
func Git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// Head is the commit dir's HEAD names.
func Head(dir string) (string, error) {
	out, err := Git(dir, "rev-parse", "HEAD")
	return strings.TrimSpace(string(out)), err
}

// Find finds the folder name beside the module at root, or beside its main
// checkout when root is a worktree of it.
func Find(root, name string) (string, error) {
	tried := []string{filepath.Join(root, "..", name)}
	if common, err := Git(root, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		tried = append(tried, filepath.Join(filepath.Dir(strings.TrimSpace(string(common))), "..", name))
	}
	for _, dir := range tried {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return filepath.Abs(dir)
		}
	}
	return "", errors.New("no " + name + " folder at " + strings.Join(tried, " or ") + "; give -from")
}

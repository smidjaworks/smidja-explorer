package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The branch GitHub Pages serves: only the built site, one commit per publish.
const pagesBranch = "refs/heads/gh-pages"

// git runs Git in a folder with more environment, and gives what it printed; an error holds Git's own words.
func git(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", args[0], err, strings.TrimSpace(errs.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// publish builds the site into a folder of its own, so nothing left in bin/site goes with it, and pushes it to the
// remote's gh-pages as one commit over the last. It touches neither the checkout nor its index.
func publish(root, remote string) error {
	dirty, err := git(root, nil, "status", "--porcelain")
	if err != nil {
		return err
	}
	if dirty != "" {
		return errors.New("site: commit the changes first; what is published is a commit of the repository")
	}
	tmp, err := os.MkdirTemp("", "smidja-site-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	out := filepath.Join(tmp, "site")
	if err := run(root, out); err != nil {
		return err
	}
	// Without it GitHub runs the files through Jekyll.
	if err := os.WriteFile(filepath.Join(out, ".nojekyll"), nil, 0o644); err != nil {
		return err
	}
	last, err := lastPublish(root, remote)
	if err != nil {
		return err
	}
	if err := keepDomain(root, out, last); err != nil {
		return err
	}
	tree, err := writeTree(root, out, filepath.Join(tmp, "index"))
	if err != nil {
		return err
	}
	return pushTree(root, remote, tree, last)
}

// keepDomain carries over the CNAME file GitHub writes on the branch when the Pages setting gets a domain.
func keepDomain(root, out, last string) error {
	if last == "" {
		return nil
	}
	if has, err := git(root, nil, "ls-tree", "--name-only", last, "CNAME"); err != nil || has == "" {
		return err
	}
	domain, err := git(root, nil, "show", last+":CNAME")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "CNAME"), []byte(domain+"\n"), 0o644)
}

// writeTree puts the folder's files into the repository as a tree, through an index of its own, byte for byte.
func writeTree(root, out, index string) (string, error) {
	gitDir, err := git(root, nil, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	env := []string{"GIT_DIR=" + gitDir, "GIT_WORK_TREE=" + out, "GIT_INDEX_FILE=" + index}
	if _, err := git(out, env, "-c", "core.autocrlf=false", "add", "--all", "--force", "."); err != nil {
		return "", err
	}
	return git(out, env, "write-tree")
}

// pushTree commits the tree over the last publish and pushes it; the same site again pushes nothing.
func pushTree(root, remote, tree, last string) error {
	from, err := git(root, nil, "rev-parse", "--short", "HEAD")
	if err != nil {
		return err
	}
	args := []string{"commit-tree", tree, "-m", "The site from " + from}
	if last != "" {
		old, err := git(root, nil, "rev-parse", last+"^{tree}")
		if err != nil {
			return err
		}
		if old == tree {
			fmt.Println("site: already published, nothing changed")
			return nil
		}
		args = append(args, "-p", last)
	}
	commit, err := git(root, nil, args...)
	if err != nil {
		return err
	}
	if _, err := git(root, nil, "push", remote, commit+":"+pagesBranch); err != nil {
		return err
	}
	fmt.Printf("site: %s published to %s, branch gh-pages\n", from, remote)
	return nil
}

// lastPublish is the commit the remote's gh-pages is on, fetched; empty before the first publish.
func lastPublish(root, remote string) (string, error) {
	line, err := git(root, nil, "ls-remote", remote, pagesBranch)
	if err != nil || line == "" {
		return "", err
	}
	if _, err := git(root, nil, "fetch", "--quiet", remote, pagesBranch); err != nil {
		return "", err
	}
	return strings.Fields(line)[0], nil
}

package main

import (
	"strings"

	"reflib/cmd/internal/sibling"
)

// sharedName is the folder of smidja-extensions, beside this module.
const sharedName = "smidja-extensions"

// gitFiles are the paths of the files of the commit that copies may pick.
func gitFiles(dir, commit string) ([]string, error) {
	out, err := sibling.Git(dir, "ls-tree", "-r", "--name-only", commit, "--", schemaPath, examples, packages)
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

// gitShow is a file's bytes as the commit holds them.
func gitShow(dir, commit, name string) ([]byte, error) {
	return sibling.Git(dir, "show", commit+":"+name)
}

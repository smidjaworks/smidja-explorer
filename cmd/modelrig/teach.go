package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"reflib/internal/library/sqlitelib"

	c "reflib/internal/contracts"
)

// teach confirms or rejects a medium on files named in the library, as
// the owner does in review: the classifier fits the tag's rule again from
// the answers. It may run while the app runs on the same data folder.
func runTeach(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("teach", flag.ContinueOnError)
	data := fs.String("data", "", "the scratch data folder (required)")
	medium := fs.String("medium", "photo", "the medium tag")
	state := fs.String("state", string(c.TagConfirmed), "confirmed or rejected")
	names := fs.String("names", "", "the files' names, separated by commas (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *data == "" || *names == "" {
		return errors.New("-data and -names are required")
	}
	lib, err := sqlitelib.Open(ctx, filepath.Join(*data, sqlitelib.FileName))
	if err != nil {
		return err
	}
	defer lib.Close()
	r := &rig{lib: lib}
	tag, err := r.tagNamed(ctx, c.TagMedium, *medium)
	if err != nil {
		return err
	}
	files, err := filesNamed(ctx, lib, strings.Split(*names, ","))
	if err != nil {
		return err
	}
	if err := lib.SetState(ctx, 0, files, tag.ID, c.TagState(*state)); err != nil {
		return err
	}
	fmt.Printf("modelrig: %s %s on %d files\n", *medium, *state, len(files))
	return nil
}

// filesNamed finds the library's files by name.
func filesNamed(ctx context.Context, lib *sqlitelib.Library, names []string) ([]c.FileID, error) {
	ids, err := lib.QueryIDs(ctx, c.Query{WholeLibrary: true, ShowHidden: true})
	if err != nil {
		return nil, err
	}
	all, err := lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	byName := map[string]c.FileID{}
	for _, f := range all {
		byName[f.Name] = f.ID
	}
	out := make([]c.FileID, 0, len(names))
	for _, n := range names {
		id, ok := byName[strings.TrimSpace(n)]
		if !ok {
			return nil, fmt.Errorf("no file named %q", n)
		}
		out = append(out, id)
	}
	return out, nil
}

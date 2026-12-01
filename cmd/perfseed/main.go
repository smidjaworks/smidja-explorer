// Command perfseed fills a library.db for timing the store's queries on a
// library shaped like the owner's (ADR 0039: run only when the owner asks).
//
//	perfseed -tree <synthlib folder> -data <data folder> [-seed 1]
//
// It records the synthetic library's folders and files (cmd/synthlib) as
// a scan would and marks its top folder a library folder. Then it writes,
// through the store and the same for the same seed: a site for each file
// over 200 site IDs (the 12 of the built-in list first, a few with tens of
// thousands of files) with the posts linking them; batches of a few to a
// few dozen files in each folder, 6,000 or more; 3,000 tags, about three
// confirmed on each file; suggestions, unsure items, conflicts and new
// names as the merge writes them; and the full-text index.
//
// The images are not read: the probe, thumbnails and models are not part
// of it. The data folder must not hold a library.db yet.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"reflib/internal/library/sqlitelib"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "perfseed:", err)
		os.Exit(1)
	}
}

// options is what the command line says.
type options struct {
	tree string
	data string
	seed uint64
}

func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("perfseed", flag.ContinueOnError)
	fs.StringVar(&o.tree, "tree", "", "the synthetic library's folder (required)")
	fs.StringVar(&o.data, "data", "", "the data folder to write library.db into (required)")
	fs.Uint64Var(&o.seed, "seed", 1, "the seed: the same seed and tree give the same rows")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.tree == "" || o.data == "" {
		return o, errors.New("-tree and -data are required")
	}
	return o, nil
}

// seeder holds the library being filled and what each step leaves for the next.
type seeder struct {
	lib   *sqlitelib.Library
	rng   *rand.Rand
	files []seedFile // every file, in the order scanned
	tags  []tagSpec  // the tags made, most used first within each kind
}

func run(ctx context.Context, args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	path := filepath.Join(o.data, sqlitelib.FileName)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s is there already", path)
	}
	lib, err := sqlitelib.Open(ctx, path)
	if err != nil {
		return err
	}
	defer lib.Close()
	s := &seeder{lib: lib, rng: rand.New(rand.NewPCG(o.seed, 0x5eed))}
	for _, step := range []struct {
		name string
		do   func(context.Context) error
	}{
		{"scan " + o.tree, func(ctx context.Context) error { return s.scan(ctx, o.tree) }},
		{"sites", s.readSites},
		{"batches", s.makeBatches},
		{"tags", s.makeTags},
		{"review", s.makeReview},
		{"search", s.index},
	} {
		start := time.Now()
		if err := step.do(ctx); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
		log.Printf("%s: %v", step.name, time.Since(start).Round(time.Millisecond))
	}
	return nil
}

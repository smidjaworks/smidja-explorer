// Command synthlib writes the synthetic library: a folder tree of small
// JPEG and PNG images, the same bytes for the same seed and count, for the
// measured targets (cmd/measure) to run on without the owner's folders.
//
//	synthlib -out <folder> [-n 150000] [-seed 1] [-jobs 0]
//
// The tree is a few hundred folders under -out, some holding thousands of
// files, with names, sizes (256 to 1600 pixels on the long side) and
// modified times spread out. About one file in a thousand is broken on
// purpose, so a run meets failed thumbnails too. A file that is already
// there is left as it is, so a stopped run goes on where it stopped.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "synthlib:", err)
		os.Exit(1)
	}
}

// options is what the command line says.
type options struct {
	out  string
	n    int
	seed uint64
	jobs int
}

func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("synthlib", flag.ContinueOnError)
	fs.StringVar(&o.out, "out", "", "the folder to write the library into (required)")
	fs.IntVar(&o.n, "n", 150_000, "how many files")
	fs.Uint64Var(&o.seed, "seed", 1, "the seed: the same seed and count give the same files")
	fs.IntVar(&o.jobs, "jobs", 0, "files written at once; 0 is one per processor")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.out == "" || o.n <= 0 {
		return o, fmt.Errorf("-out is required and -n must be above 0")
	}
	if o.jobs <= 0 {
		o.jobs = runtime.NumCPU()
	}
	return o, nil
}

func run(ctx context.Context, args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	out, err := filepath.Abs(o.out)
	if err != nil {
		return err
	}
	files := Plan(o.n, o.seed)
	start := time.Now()
	st, err := write(ctx, out, files, o.jobs)
	fmt.Printf("synthlib: %d files in %s: %d written, %d already there, %.1f MB written, %s\n",
		len(files), out, st.written.Load(), st.skipped.Load(), float64(st.bytes.Load())/1e6,
		time.Since(start).Round(time.Second))
	return err
}

// stats counts what a run did.
type stats struct {
	written, skipped, bytes atomic.Int64
}

// write makes every planned file under root, jobs at a time, and returns
// the first error.
func write(ctx context.Context, root string, files []File, jobs int) (*stats, error) {
	st := &stats{}
	todo := make(chan File)
	var wg sync.WaitGroup
	var first atomic.Pointer[error]
	for range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range todo {
				if err := st.one(root, f); err != nil {
					first.CompareAndSwap(nil, &err)
				}
			}
		}()
	}
	feed(ctx, todo, files, &first)
	wg.Wait()
	if err := first.Load(); err != nil {
		return st, *err
	}
	return st, ctx.Err()
}

// feed hands out the files until they are all out, the context ends, or a
// write failed.
func feed(ctx context.Context, todo chan<- File, files []File, failed *atomic.Pointer[error]) {
	defer close(todo)
	for i, f := range files {
		if failed.Load() != nil {
			return
		}
		select {
		case todo <- f:
		case <-ctx.Done():
			return
		}
		if (i+1)%10_000 == 0 {
			fmt.Printf("synthlib: %d of %d\n", i+1, len(files))
		}
	}
}

// one writes a file unless it is there, through a part file renamed at the
// end, so a stopped run leaves no half file under the real name.
func (st *stats) one(root string, f File) error {
	path := filepath.Join(root, filepath.FromSlash(f.Path))
	if info, err := os.Stat(path); err == nil && info.Size() > 0 {
		st.skipped.Add(1)
		return nil
	}
	data, err := f.Bytes()
	if err != nil {
		return fmt.Errorf("%s: %w", f.Path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	part := path + ".part"
	if err := os.WriteFile(part, data, 0o644); err != nil {
		return err
	}
	if err := os.Chtimes(part, f.Modified, f.Modified); err != nil {
		return err
	}
	if err := os.Rename(part, path); err != nil {
		return err
	}
	st.written.Add(1)
	st.bytes.Add(int64(len(data)))
	return nil
}

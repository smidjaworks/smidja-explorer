// Command modelrig drives the phase 4 integration on scratch folders only
// (docs/phase4-integration.md): there is no UI for the models yet, so it
// installs the runtime pack and the models through the model manager,
// puts them in their roles, and reads back what the app wrote. It never
// downloads: the files are linked in from a folder that holds them already
// (the phase 4 spike's), and the manager checks each by size and SHA-256
// as after a download.
//
//	modelrig images  -out <folder>
//	modelrig install -data <folder> -lib <folder> -models <folder> -from <folder> [-hold <program>]
//	modelrig teach   -data <folder> -names <file,...> [-medium photo] [-state confirmed|rejected]
//	modelrig answer  -data <folder> [-n 250]
//	modelrig report  -data <folder>
//	modelrig badpack -data <folder> -out <folder>
//
// images writes photo-like images and near copies of them into -out.
// install prepares the data folder for bin/reflib.exe: -lib marked as a
// library folder, -models as the models folder, the pack and the three
// models installed from -from and checked, SigLIP 2 as the embedder, PixAI
// as the tagger, JoyTag as the photo tagger, and -hold on the governor's
// program list. teach confirms or rejects a medium on files, as the owner
// does in review, while the app runs. answer confirms each file's most
// confident suggestion and rejects its least confident one, on up to -n
// files, for the comparison of the taggers. report prints what the backlog wrote; run it with the app
// stopped. badpack copies the pack into -out with one file damaged and
// shows that the worker is not asked to load it. Performance is not
// measured here (ADR 0039).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"reflib/internal/library/sqlitelib"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "modelrig:", err)
		os.Exit(1)
	}
}

// commands are the rig's commands by name.
var commands = map[string]func(ctx context.Context, args []string) error{
	"images":  runImages,
	"install": runInstall,
	"report":  runReport,
	"badpack": runBadPack,
	"teach":   runTeach,
	"answer":  runAnswer,
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("a command is needed: images, install, teach, answer, report or badpack")
	}
	cmd, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("unknown command %q", args[0])
	}
	return cmd(ctx, args[1:])
}

// dataFlag adds -data, the scratch data folder every command but images
// works in.
func dataFlag(fs *flag.FlagSet) *string {
	return fs.String("data", "", "the scratch data folder (required)")
}

// openLibrary opens library.db in the data folder, bringing its schema up
// to date as the app does.
func openLibrary(ctx context.Context, data string) (*sqlitelib.Library, error) {
	return sqlitelib.Open(ctx, filepath.Join(data, sqlitelib.FileName))
}

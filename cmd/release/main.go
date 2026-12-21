// Command release makes a release of the app (ADR 0058, Publishing a release):
//
//	release version                 prints the version
//	release version <x.y.z>         writes a new version in every file that names it (version.go)
//	release value updates|key       prints a value of build/release.json, for the build
//	release keygen <file>           makes the Ed25519 key releases are signed with: the private key into a new
//	                                file outside the checkout; prints the public key, for build/release.json
//	release check                   says what stops a release of this version (check.go)
//	release pack                    puts the built installer and portable zip into bin/release/v<version>, with
//	                                SHA256SUMS, its signature and the notes, and checks them as the app would
//	                                (pack.go); the private key's file is named by REFLIB_RELEASE_KEY
//	release site                    writes the packed release's addresses and sums into site/site.json
//	release livecheck <folder>      writes the fixture of the installer's live check (livecheck.go)
//
// `wails3 task release` runs check, builds the installer with the values of build/release.json, then pack.
// Nothing here publishes: pack prints the commands that do.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const usage = "usage: release version [x.y.z] | value updates|key | keygen <file> | check | pack | site | livecheck <folder>"

// keyEnv names the file of the private key.
const keyEnv = "REFLIB_RELEASE_KEY"

func main() {
	if err := run(".", os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(root string, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmds := map[string]func(root string, args []string) error{
		"version": versionCommand, "value": valueCommand, "keygen": keygenCommand,
		"check": checkCommand, "pack": packCommand, "site": siteCommand, "livecheck": livecheckCommand,
	}
	cmd, ok := cmds[args[0]]
	if !ok {
		return errors.New(usage)
	}
	return cmd(root, args[1:])
}

// noArgs refuses words a command does not take.
func noArgs(args []string) error {
	if len(args) != 0 {
		return errors.New(usage)
	}
	return nil
}

func inRoot(root, slashed string) string { return filepath.Join(root, filepath.FromSlash(slashed)) }

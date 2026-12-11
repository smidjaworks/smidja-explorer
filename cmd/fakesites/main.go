// Command fakesites is the fixture of the dead-link checker's live check
// (milestone M1 of the extensions, docs/design/extensions-implementation.md
// §2.7): fake websites whose pages answer in known ways, and a test folder of
// small pictures whose sources point at them, with what the checker must
// find.
//
//	fakesites serve [-addr 127.0.0.1:8790] [-slow 30s]
//	fakesites write -out <folder> [-n 40] [-seed 1] [-base http://host.docker.internal:8790]
//	fakesites livecheck -out <folder> -ext <dead-links folder> -entry <system>=<path> -at <path> [-n 40] [-seed 1]
//
// serve answers the paths of the answer kinds (sites.go): /ok/ 200, /404/,
// /410/, /500/, /slow/ (no answer before -slow, past the checker's timeout),
// /redirect-404/ and /redirect-ok/ (a 302 to /404/ or /ok/ with the same
// rest), /head-refused/ (HEAD 405, GET 200). Whatever follows the kind is
// free, so every address can be its own.
//
// write makes -n PNG pictures, each with 0, 1 or 2 post addresses under
// -base, the same for the same seed and count: the first in a gallery-dl
// sidecar "<picture>.json", the second in "<stem>.yaml", both {post_url},
// which internal/sources reads as the sidecars' post addresses and the
// extensions get as file.sources' sidecars[].postURL. expected.json in the
// folder lists per picture its addresses, each one's verdict as the checker
// classifies it (alive, dead, could-not-check) and whether the picture must
// get the tag "dead link", with the totals the checker's toast states.
//
// livecheck (livecheck.go) writes the M1 live check's library and fixture
// for Windows Sandbox (ADR 0073), which cannot run Docker: -out's library/
// holds the pictures in fake-sites/, under http://127.0.0.1:8790, where the
// check's start step serves the sites inside the sandbox; fixture/ holds the
// extension's folder copied from -ext with its run made the exe runtime's
// program -entry (the same Go code, built for the sandbox's system by the
// task beside it), and vars.json with that folder as the sandbox sees it
// (-at), the folder, a picture that must be tagged, the tag and the toast
// the checker ends with.
//
// A Docker container reaches the computer it runs on as host.docker.internal,
// not as 127.0.0.1 (which is the container itself), so -base names that host
// by default. Docker Desktop passes host.docker.internal on to this
// computer's loopback, so serve listens on 127.0.0.1 and needs no firewall
// rule; with an engine that does not (Docker inside WSL without Docker
// Desktop), serve on -addr 0.0.0.0:8790, which Windows' firewall may ask
// about once, and give -base the address the container sees. A checker run
// on this computer, outside Docker, takes -base http://127.0.0.1:8790.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fakesites:", err)
		os.Exit(1)
	}
}

var errUsage = errors.New("usage: fakesites serve [-addr host:port] [-slow 30s] | fakesites write -out <folder> [-n 40] [-seed 1] [-base url] | fakesites livecheck -out <folder> -ext <folder> -entry <system>=<path> -at <path>")

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "serve":
		return serve(ctx, args[1:])
	case "write":
		return write(args[1:])
	case "livecheck":
		return livecheck(args[1:])
	}
	return errUsage
}

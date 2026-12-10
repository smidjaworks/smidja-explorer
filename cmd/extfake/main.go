// Command extfake serves internal/extensions/exttest's fake extension as a
// program, for live checks: every hook point of profile 1 answered as a
// well-behaved tool does, the key checked. It listens on loopback only and
// prints its address. Started by the app as a tool with run (step 2.2), it
// takes its port and key from SMIDJA_PORT and SMIDJA_KEY, as every tool
// does; the flags win over them.
//
//	go run ./cmd/extfake                          on a free port, key "fake-key"
//	go run ./cmd/extfake -listen 127.0.0.1:7890 -key <key>
package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"reflib/internal/extensions/exttest"
	"reflib/internal/loopback"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:"+envOr("SMIDJA_PORT", "0"), "the loopback address to listen on")
	key := flag.String("key", envOr("SMIDJA_KEY", exttest.DefaultKey), `the caller's key it takes; "" takes any`)
	flag.Parse()
	if err := run(*listen, *key); err != nil {
		fmt.Fprintln(os.Stderr, "extfake:", err)
		os.Exit(1)
	}
}

// envOr is the environment's name, or otherwise when it is not set.
func envOr(name, otherwise string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return otherwise
}

// run serves the fake on listen until the program is stopped.
func run(listen, key string) error {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return err
	}
	if !loopback.Host(host) {
		return fmt.Errorf("%s: %w", listen, loopback.ErrNotLoopback)
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	f := exttest.New()
	f.SetKey(key)
	fmt.Printf("http://%s\n", ln.Addr())
	srv := &http.Server{Handler: f, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

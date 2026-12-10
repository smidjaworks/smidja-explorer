package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

// The verdicts of the dead-link checker (smidja-explorer-extensions,
// extensions/dead-links/internal/linkcheck): dead on 404, 410, a name that
// does not resolve or a refused connection; could not check on a 5xx, a
// timeout or any other failure; alive on 2xx and 3xx, after the redirects.
const (
	Alive         = "alive"
	Dead          = "dead"
	CouldNotCheck = "could-not-check"
)

// Kind is one way a fake page answers: its path's first part and the
// checker's verdict on it.
type Kind struct {
	Name    string
	Verdict string
}

// Kinds are the answers the fake sites give, by the path's first part.
var Kinds = []Kind{
	{"ok", Alive},
	{"404", Dead},
	{"410", Dead},
	{"500", CouldNotCheck},
	{"slow", CouldNotCheck},
	{"redirect-404", Dead},
	{"redirect-ok", Alive},
	{"head-refused", Alive},
}

// Sites answers the kinds' paths; slow is how long /slow/ waits before it
// answers, unless the caller hangs up first.
func Sites(slow time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/404/", http.NotFound)
	mux.HandleFunc("/410/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) })
	mux.HandleFunc("/500/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	mux.HandleFunc("/slow/", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(slow):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	})
	mux.HandleFunc("/redirect-404/", redirect("/redirect-404/", "/404/"))
	mux.HandleFunc("/redirect-ok/", redirect("/redirect-ok/", "/ok/"))
	mux.HandleFunc("/head-refused/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

// redirect sends a request under from to the same rest under to.
func redirect(from, to string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, to+strings.TrimPrefix(r.URL.Path, from), http.StatusFound)
	}
}

// serve runs the fake sites until the context ends.
func serve(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("fakesites serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8790", "the address to listen on; 0.0.0.0:8790 when a container cannot reach the loopback")
	slow := fs.Duration("slow", 30*time.Second, "how long /slow/ waits; above the checker's timeout (10 s)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: Sites(*slow), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	fmt.Printf("fakesites: serving on http://%s (kinds: %s)\n", ln.Addr(), kindNames())
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func kindNames() string {
	names := make([]string, len(Kinds))
	for i, k := range Kinds {
		names[i] = k.Name
	}
	return strings.Join(names, ", ")
}

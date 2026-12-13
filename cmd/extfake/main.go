// Command extfake serves internal/extensions/exttest's fake extension as a
// program, for live checks: every hook point of profile 1 answered as a
// well-behaved tool does, the key checked. It listens on loopback only and
// prints its address. Started by the app as a tool with run (step 2.2), it
// takes its port and key from SMIDJA_PORT and SMIDJA_KEY, as every tool
// does; the flags win over them.
//
//	go run ./cmd/extfake                          on a free port, key "fake-key"
//	go run ./cmd/extfake -listen 127.0.0.1:7890 -key <key>
//
// With -view <place>=<file>, given once a place, it also serves a tool tab
// of that ID whose view is the file's (a view's JSON), and asks for what its
// manifest needs, so the app takes it when added by its address: the way to
// look at a view by hand, such as the use cases' pictures (step 5.3):
//
//	go run ./cmd/extfake -listen 127.0.0.1:7890 \
//	  -view timeline=internal/extensions/testdata/use-cases/batch-timeline.view.json \
//	  -view map=internal/extensions/testdata/use-cases/similarity-map.view.json
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/loopback"
)

// placeView is a tool tab the fake serves besides its own place: its ID
// and its view's JSON.
type placeView struct {
	place string
	view  []byte
}

// placeViews are the -view flags given, in order.
type placeViews []placeView

func (p *placeViews) String() string { return fmt.Sprint(len(*p)) }

// Set reads one -view: <place>=<file>.
func (p *placeViews) Set(value string) error {
	place, file, ok := strings.Cut(value, "=")
	if !ok || place == "" || file == "" {
		return errors.New("want <place>=<file>")
	}
	view, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if !json.Valid(view) {
		return fmt.Errorf("%s is not JSON", file)
	}
	*p = append(*p, placeView{place: place, view: view})
	return nil
}

func main() {
	listen := flag.String("listen", "127.0.0.1:"+envOr("SMIDJA_PORT", "0"), "the loopback address to listen on")
	key := flag.String("key", envOr("SMIDJA_KEY", exttest.DefaultKey), `the caller's key it takes; "" takes any`)
	var views placeViews
	flag.Var(&views, "view", "a tool tab to serve besides the fake's own place, as <place>=<file of a view's JSON>; given once a place")
	flag.Parse()
	if err := run(*listen, *key, views); err != nil {
		fmt.Fprintln(os.Stderr, "extfake:", err)
		os.Exit(1)
	}
}

// withViews makes f serve each of views as a tool tab: the place in its
// manifest, titled by the view's title (else its ID), with the permissions
// its manifest needs asked, ui.tab among them.
func withViews(f *exttest.Fake, views placeViews) {
	if len(views) == 0 {
		return
	}
	m := exttest.Manifest()
	// What the fake's hook points, command and places need, so the app
	// takes the manifest when the fake is added by its address.
	for _, need := range []string{
		extensions.PermFacts, extensions.PermClaim, extensions.PermCommand, "ui.viewer",
		extensions.PermEventsFiles, extensions.PermEventsTags, "ui.tab",
	} {
		if !slices.Contains(m.Permissions, need) {
			m.Permissions = append(m.Permissions, need)
		}
	}
	for _, v := range views {
		var head struct {
			Title string `json:"title"`
		}
		_ = json.Unmarshal(v.view, &head) // no title: the place's ID
		title := head.Title
		if title == "" {
			title = v.place
		}
		m.Places = append(m.Places, extensions.Place{
			ID: v.place, In: "tab", Title: extensions.Localised{Text: map[string]string{"en": title}},
		})
		f.SetView(v.place, v.view)
	}
	f.SetManifest(m)
}

// envOr is the environment's name, or otherwise when it is not set.
func envOr(name, otherwise string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return otherwise
}

// run serves the fake on listen until the program is stopped.
func run(listen, key string, views placeViews) error {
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
	withViews(f, views)
	fmt.Printf("http://%s\n", ln.Addr())
	srv := &http.Server{Handler: f, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

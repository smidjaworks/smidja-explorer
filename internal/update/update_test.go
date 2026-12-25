package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/testkit"
)

func TestNewerComparesThreeNumbers(t *testing.T) {
	cases := []struct {
		candidate, current string
		newer              bool
	}{
		{"1.1.0", "1.0.0", true},
		{"v1.0.10", "1.0.9", true},
		{"1.0.0", "1.0.0", false},
		{"0.9.0", "1.0.0", false},
		{"1.2.0-rc1", "1.0.0", false},
		{"1.2", "1.0.0", false},
		{"1.0.0", "dev", true},
		{"01.0.0", "0.1.0", false},
		{"1.-0.3", "0.1.0", false},
		{"1.+2.3", "0.1.0", false},
		{"1..3", "0.1.0", false},
	}
	for _, c := range cases {
		if got := Newer(c.candidate, c.current); got != c.newer {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.candidate, c.current, got, c.newer)
		}
	}
}

// fakeGitHub serves a release and its files, and records what was asked.
type fakeGitHub struct {
	srv     *httptest.Server
	release string
	files   map[string][]byte
	agents  []string
	status  int
	header  http.Header
}

func newFake(t *testing.T) *fakeGitHub {
	f := &fakeGitHub{files: map[string][]byte{}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.agents = append(f.agents, r.Header.Get("User-Agent"))
		for k, v := range f.header {
			w.Header()[k] = v
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		if r.URL.Path == "/latest" {
			_, _ = w.Write([]byte(f.release))
			return
		}
		data, ok := f.files[strings.TrimPrefix(r.URL.Path, "/files/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeGitHub) source() *GitHub {
	return &GitHub{Client: f.srv.Client(), Address: f.srv.URL + "/latest"}
}

func (f *fakeGitHub) asset(name string, size int) string {
	return fmt.Sprintf(`{"name":%q,"browser_download_url":"%s/files/%s","size":%d}`, name, f.srv.URL, name, size)
}

func (f *fakeGitHub) publish(tag string, draft, pre bool, assets ...string) {
	f.release = fmt.Sprintf(`{"tag_name":%q,"name":"Version %s","body":"## New\n- a","html_url":"https://example.invalid/r",`+
		`"published_at":"2026-12-02T10:00:00Z","draft":%v,"prerelease":%v,"assets":[%s]}`,
		tag, tag, draft, pre, strings.Join(assets, ","))
}

func (f *fakeGitHub) fullRelease(tag string) {
	f.publish(tag, false, false,
		f.asset("smidja-explorer-"+strings.TrimPrefix(tag, "v")+"-amd64-installer.exe", 10),
		f.asset("smidja-explorer-portable.zip", 10), f.asset(SumsName, 10), f.asset(SignatureName, 10))
}

func TestLatestReadsAFullReleaseAndSendsOnlyTheName(t *testing.T) {
	testkit.Windows(t)
	f := newFake(t)
	f.fullRelease("v1.1.0")
	r, _, err := f.source().Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "1.1.0" || r.Installer.Name != "smidja-explorer-1.1.0-amd64-installer.exe" || r.Notes != "## New\n- a" {
		t.Fatalf("release = %+v", r)
	}
	if r.PublishedMs != time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC).UnixMilli() {
		t.Fatalf("published = %d", r.PublishedMs)
	}
	if len(f.agents) != 1 || f.agents[0] != "smidja-explorer" {
		t.Fatalf("user agents = %q", f.agents)
	}
}

func TestDraftsPreReleasesAndMissingFilesAreNotOffered(t *testing.T) {
	f := newFake(t)
	for _, publish := range []func(){
		func() {
			f.publish("v1.1.0", true, false, f.asset("a-amd64-installer.exe", 1), f.asset(SumsName, 1), f.asset(SignatureName, 1))
		},
		func() {
			f.publish("v1.1.0", false, true, f.asset("a-amd64-installer.exe", 1), f.asset(SumsName, 1), f.asset(SignatureName, 1))
		},
		func() {
			f.publish("v1.1.0-rc1", false, false, f.asset("a-amd64-installer.exe", 1), f.asset(SumsName, 1), f.asset(SignatureName, 1))
		},
		func() { f.publish("v1.1.0", false, false, f.asset("a-amd64-installer.exe", 1), f.asset(SumsName, 1)) },
	} {
		publish()
		if _, _, err := f.source().Latest(context.Background()); !errors.Is(err, ErrBadReply) {
			t.Fatalf("err = %v, want ErrBadReply", err)
		}
	}
}

func TestStatusesBecomeTheirErrors(t *testing.T) {
	f := newFake(t)
	f.status = http.StatusNotFound
	if _, _, err := f.source().Latest(context.Background()); !errors.Is(err, ErrNoRelease) {
		t.Fatalf("404: %v", err)
	}
	f.status = http.StatusForbidden
	f.header = http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {fmt.Sprint(time.Now().Add(30 * time.Minute).Unix())}}
	var wait *WaitError
	if _, _, err := f.source().Latest(context.Background()); !errors.As(err, &wait) || time.Until(wait.Until) < 20*time.Minute {
		t.Fatalf("rate limit: %v", err)
	}
	f.srv.Close()
	if _, _, err := f.source().Latest(context.Background()); !errors.Is(err, ErrUnreachable) {
		t.Fatalf("closed: %v", err)
	}
}

func TestAReplyLongerThanItsLimitIsRefused(t *testing.T) {
	f := newFake(t)
	f.files["big"] = make([]byte, 100)
	if _, _, err := f.source().Get(context.Background(), f.srv.URL+"/files/big", 99); !errors.Is(err, ErrBadReply) {
		t.Fatalf("err = %v", err)
	}
}

// Get says where the answer came from after a redirect, as GitHub answers
// its assets from another host (board 131, D5).
func TestGetSaysTheAddressThatAnswered(t *testing.T) {
	f := newFake(t)
	f.files["SHA256SUMS"] = []byte("sums")
	asked := httptest.NewServer(http.RedirectHandler(f.srv.URL+"/files/SHA256SUMS", http.StatusFound))
	t.Cleanup(asked.Close)
	data, answered, err := f.source().Get(context.Background(), asked.URL+"/download/SHA256SUMS", 99)
	if err != nil || string(data) != "sums" || answered != f.srv.URL+"/files/SHA256SUMS" {
		t.Fatalf("%q answered by %q: %v", data, answered, err)
	}
	if _, answered, _ := f.source().Get(context.Background(), f.srv.URL+"/files/SHA256SUMS", 99); answered != f.srv.URL+"/files/SHA256SUMS" {
		t.Fatalf("not redirected, answered by %q", answered)
	}
}

func signed(t *testing.T, sums string) (ed25519.PublicKey, []byte, ed25519.PrivateKey) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return pub, ed25519.Sign(priv, []byte(sums)), priv
}

func TestASignedListGivesTheFilesSum(t *testing.T) {
	data := []byte("installer bytes")
	sum := sha256.Sum256(data)
	sums := hex.EncodeToString(sum[:]) + " *smidja-explorer-1.1.0-amd64-installer.exe\n" + strings.Repeat("0", 64) + "  other.zip\n"
	pub, sig, _ := signed(t, sums)
	if err := Verify([]byte(sums), sig, pub); err != nil {
		t.Fatal(err)
	}
	if err := Verify([]byte(sums), []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), pub); err != nil {
		t.Fatalf("base64: %v", err)
	}
	got, err := SumOf([]byte(sums), "smidja-explorer-1.1.0-amd64-installer.exe")
	if err != nil || got != hex.EncodeToString(sum[:]) {
		t.Fatalf("SumOf = %q, %v", got, err)
	}
	if _, err := SumOf([]byte(sums), "missing.exe"); !errors.Is(err, ErrNotListed) {
		t.Fatalf("missing: %v", err)
	}
}

func TestAChangedListOrAnotherKeyFailsTheSignature(t *testing.T) {
	sums := strings.Repeat("a", 64) + "  x.exe\n"
	pub, sig, _ := signed(t, sums)
	if err := Verify([]byte(sums+"\n"), sig, pub); !errors.Is(err, ErrSignature) {
		t.Fatalf("changed list: %v", err)
	}
	other, _, _ := signed(t, sums)
	if err := Verify([]byte(sums), sig, other); !errors.Is(err, ErrSignature) {
		t.Fatalf("other key: %v", err)
	}
	if err := Verify([]byte(sums), []byte("not a signature"), pub); !errors.Is(err, ErrSignature) {
		t.Fatalf("garbage: %v", err)
	}
}

func TestUpdatesAreOffUntilBothBuildValuesAreSet(t *testing.T) {
	pub, _, _ := signed(t, "")
	defer func(u, k string) { ReleasesURL, PublicKey = u, k }(ReleasesURL, PublicKey)
	ReleasesURL, PublicKey = "", ""
	if _, _, ok := Built(); ok {
		t.Fatal("on with nothing set")
	}
	ReleasesURL = "https://api.github.com/repos/o/r/releases/latest"
	if _, _, ok := Built(); ok {
		t.Fatal("on without a key")
	}
	PublicKey = base64.StdEncoding.EncodeToString(pub)
	if _, key, ok := Built(); !ok || !key.Equal(pub) {
		t.Fatal("off with both set")
	}
	PublicKey = hex.EncodeToString(pub)
	if _, _, ok := Built(); !ok {
		t.Fatal("hex key refused")
	}
	PublicKey = "short"
	if _, _, ok := Built(); ok {
		t.Fatal("on with a bad key")
	}
}

func TestANamedClientSaysOnlyTheAppsName(t *testing.T) {
	f := newFake(t)
	f.files["x"] = []byte("x")
	resp, err := Named(f.srv.Client()).Get(f.srv.URL + "/files/x")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if len(f.agents) != 1 || f.agents[0] != UserAgent {
		t.Fatalf("user agents = %q", f.agents)
	}
}

func TestOnlyTheInstallerNamedForTheTagsVersionIsTaken(t *testing.T) {
	testkit.Windows(t)
	f := newFake(t)
	f.publish("v99.0.0", false, false, f.asset("smidja-explorer-0.1.0-amd64-installer.exe", 10),
		f.asset(SumsName, 10), f.asset(SignatureName, 10))
	if _, _, err := f.source().Latest(context.Background()); !errors.Is(err, ErrBadReply) {
		t.Fatalf("an older installer under a newer tag: %v", err)
	}
	f.publish("v1.1.0", false, false, f.asset("smidja-explorer-1.0.0-amd64-installer.exe", 10),
		f.asset(InstallerName("1.1.0"), 10), f.asset(SumsName, 10), f.asset(SignatureName, 10))
	r, _, err := f.source().Latest(context.Background())
	if err != nil || r.Installer.Name != "smidja-explorer-1.1.0-amd64-installer.exe" {
		t.Fatalf("release = %+v, %v", r, err)
	}
}

// silentServer sends its headers and then nothing more, on the clock of a
// bubble (testing/synctest).
type silentServer struct{}

func (silentServer) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: silentBody{r.Context().Done()}, Request: r}, nil
}

type silentBody struct{ done <-chan struct{} }

func (b silentBody) Read([]byte) (int, error) {
	<-b.done
	return 0, errors.New("the request was let go")
}

func (silentBody) Close() error { return nil }

// A server that stays up and sends no body ends the check as one out of
// reach, so the next check is not held behind it.
func TestAServerThatSendsNoBodyEndsTheCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &GitHub{Client: &http.Client{Transport: silentServer{}}, Address: "https://releases.test/latest"}
		start := time.Now()
		_, answered, err := g.Latest(context.Background())
		if !errors.Is(err, ErrUnreachable) || answered != g.Address {
			t.Fatalf("answered by %q: %v", answered, err)
		}
		if took := time.Since(start); took != readWithin {
			t.Errorf("the check took %v", took)
		}
	})
}

// A read the caller cancels is its cancel, not a server out of reach.
func TestACancelledReadIsNotAServerOutOfReach(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(time.Second, cancel)
		g := &GitHub{Client: &http.Client{Transport: silentServer{}}}
		_, _, err := g.Get(ctx, "https://releases.test/SHA256SUMS", 99)
		if !errors.Is(err, context.Canceled) || errors.Is(err, ErrUnreachable) {
			t.Fatalf("err = %v", err)
		}
	})
}

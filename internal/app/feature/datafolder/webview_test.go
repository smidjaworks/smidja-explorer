package datafolder

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/platform/platformtest"
)

func TestTheAppSaysWhenThereIsNoWebView(t *testing.T) {
	t.Parallel()
	plat := platformtest.NewFake()
	if v, ok := WebView(plat); !ok || v == "" || len(plat.Told) != 0 {
		t.Fatalf("with a web view: told %v", plat.Told)
	}
	plat.NoWebView = true
	if _, ok := WebView(plat); ok {
		t.Fatal("without a web view the app would start")
	}
	if len(plat.Told) != 1 || plat.Told[0] != noStartTitle {
		t.Errorf("told: %v", plat.Told)
	}
}

// texts keeps what a message box says.
type texts struct {
	*platformtest.Fake
	said string
}

func (p *texts) Tell(title, text, link string) {
	p.said = text
	p.Fake.Tell(title, text, link)
}

func TestAStartThatFailsSaysWhyAndWhereTheLogIs(t *testing.T) {
	t.Parallel()
	plat := &texts{Fake: platformtest.NewFake()}
	CannotStart(plat, filepath.Join("data", "logs"), errors.New("the disk is full"))
	if len(plat.Told) != 1 || !strings.Contains(plat.said, "the disk is full") || !strings.Contains(plat.said, filepath.Join("data", "logs")) {
		t.Errorf("told %v: %q", plat.Told, plat.said)
	}
	CannotStart(plat, "", errors.New("no bootstrap file"))
	if strings.Contains(plat.said, "log") {
		t.Errorf("a log is named while there is none: %q", plat.said)
	}
}

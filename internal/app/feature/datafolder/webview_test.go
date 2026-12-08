package datafolder

import (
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
	if len(plat.Told) != 1 || plat.Told[0] != noWebViewTitle {
		t.Errorf("told: %v", plat.Told)
	}
}

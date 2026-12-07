package platform_test

import (
	"errors"
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/platform"
	"reflib/internal/platform/platformtest"
)

// notWeb are addresses OpenURL refuses: another scheme, a path, no host.
var notWeb = []string{"", "file:///C:/Windows/notepad.exe", `C:\Windows\notepad.exe`, "javascript:alert(1)", "ms-settings:", "https://", "pixiv.net/artworks/1", "https://me:pw@example.com/"}

func TestWebAddress(t *testing.T) {
	for _, ok := range []string{"https://www.pixiv.net/artworks/128450000", "HTTP://example.com", "http://127.0.0.1:8080/x?y=1"} {
		if !contracts.WebAddress(ok) {
			t.Errorf("WebAddress(%q) = false", ok)
		}
	}
	for _, bad := range notWeb {
		if contracts.WebAddress(bad) {
			t.Errorf("WebAddress(%q) = true", bad)
		}
	}
}

func TestFakeOpenURLRecordsWebAddressesOnly(t *testing.T) {
	f := platformtest.NewFake()
	if err := f.OpenURL("https://www.pixiv.net/artworks/1"); err != nil || len(f.URLs) != 1 {
		t.Fatalf("OpenURL: %v, %v", err, f.URLs)
	}
	for _, bad := range notWeb {
		if err := f.OpenURL(bad); !errors.Is(err, contracts.ErrNotWebAddress) {
			t.Errorf("OpenURL(%q) = %v", bad, err)
		}
	}
	if len(f.URLs) != 1 {
		t.Errorf("refused addresses were recorded: %v", f.URLs)
	}
}

// The system's OpenURL refuses before it starts anything; a web address is
// not opened here, which would start a browser.
func TestNativeOpenURLRefusesOtherSchemes(t *testing.T) {
	p := platform.New()
	for _, bad := range []string{"file:///C:/Windows/notepad.exe", `C:\Windows\notepad.exe`, "ms-settings:"} {
		if err := p.OpenURL(bad); err == nil {
			t.Errorf("OpenURL(%q) opened it", bad)
		}
	}
}

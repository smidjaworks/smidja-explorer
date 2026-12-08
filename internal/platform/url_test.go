package platform_test

import (
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/platform"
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

package rolestest

import (
	"bytes"
	"errors"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// pngMark is how every PNG file begins.
var pngMark = []byte("\x89PNG\r\n\x1a\n")

// RunClipboard runs the tests every Clipboard passes. It only reads the
// clipboard, and keeps and shows nothing of what it holds.
func RunClipboard(t *testing.T, cb c.Clipboard) {
	run(t, cb, suite.Tests[c.Clipboard]{
		"ClipboardImageIsAPNGOrNone": testClipboardImageIsAPNGOrNone,
		"ClipboardFilesAreFullPaths": testClipboardFilesAreFullPaths,
	})
}

// A clipboard another program holds open answers an error: only what is
// read is checked.
func testClipboardImageIsAPNGOrNone(t *testing.T, cb c.Clipboard) {
	png, err := cb.ClipboardImage()
	if !supported(t, err) || err != nil {
		t.Skipf("the clipboard was not read: %v", err)
	}
	if png != nil && !bytes.HasPrefix(png, pngMark) {
		t.Errorf("ClipboardImage gave %d bytes that are not a PNG", len(png))
	}
}

func testClipboardFilesAreFullPaths(t *testing.T, cb c.Clipboard) {
	files, err := cb.ClipboardFiles()
	if !supported(t, err) || err != nil {
		t.Skipf("the clipboard was not read: %v", err)
	}
	for _, p := range files.Paths {
		if !filepath.IsAbs(p) {
			t.Errorf("ClipboardFiles gave a path that is not full")
		}
	}
}

// RunSystemInfo runs the tests every SystemInfo passes.
func RunSystemInfo(t *testing.T, s c.SystemInfo) {
	run(t, s, suite.Tests[c.SystemInfo]{
		"SystemVersionHasNumbers":        testSystemVersionHasNumbers,
		"DisplayLanguageIsATagOrNone":    testDisplayLanguageIsATagOrNone,
		"ProxyIsAnAddressOrNone":         testProxyIsAnAddressOrNone,
		"WebViewVersionIsAVersionOrNone": testWebViewVersionIsAVersionOrNone,
	})
}

func testSystemVersionHasNumbers(t *testing.T, s c.SystemInfo) {
	v, err := s.SystemVersion()
	if !supported(t, err) || err != nil {
		t.Fatalf("SystemVersion: %v", err)
	}
	if v.Major <= 0 || v.Minor < 0 || v.Build < 0 {
		t.Errorf("SystemVersion = %+v", v)
	}
}

func testDisplayLanguageIsATagOrNone(t *testing.T, s c.SystemInfo) {
	tag := s.DisplayLanguage()
	if strings.ContainsAny(tag, " _.") || strings.HasPrefix(tag, "-") {
		t.Errorf("DisplayLanguage = %q, not a BCP 47 tag", tag)
	}
}

func testProxyIsAnAddressOrNone(t *testing.T, s c.SystemInfo) {
	target, err := url.Parse("https://example.com/")
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := s.Proxy(target)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	if proxy != nil && proxy.Host == "" {
		t.Errorf("Proxy = %v, without a host", proxy)
	}
}

// A machine may have no web view: only that an answer is one or the other.
func testWebViewVersionIsAVersionOrNone(t *testing.T, s c.SystemInfo) {
	if v, err := s.WebViewVersion(); err == nil && v == "" {
		t.Errorf("WebViewVersion is empty without an error")
	}
}

// RunSystemUI runs the tests every SystemUI passes: only its refusals, as
// anything it does is seen on the owner's screen. Tell is never called.
func RunSystemUI(t *testing.T, s c.SystemUI) {
	run(t, s, suite.Tests[c.SystemUI]{
		"OpenURLRefusesWhatIsNoWebAddress": testOpenURLRefusesWhatIsNoWebAddress,
	})
}

func testOpenURLRefusesWhatIsNoWebAddress(t *testing.T, s c.SystemUI) {
	for _, address := range []string{"", "file:///rolestest-none.txt", "javascript:alert(1)", "https://", "ftp://example.com/"} {
		if err := s.OpenURL(address); !errors.Is(err, c.ErrNotWebAddress) {
			t.Errorf("OpenURL(%q): %v, want ErrNotWebAddress", address, err)
		}
	}
}

// RunInstall runs the tests every Install passes: the reads alone, as its
// writes change the owner's PATH and starts with the system.
func RunInstall(t *testing.T, i c.Install) {
	run(t, i, suite.Tests[c.Install]{
		"UserPathIsRead": testUserPathIsRead,
	})
}

func testUserPathIsRead(t *testing.T, i c.Install) {
	if _, err := i.UserPath(); supported(t, err) && err != nil {
		t.Errorf("UserPath: %v", err)
	}
}

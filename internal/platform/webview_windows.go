package platform

import (
	"errors"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// webView2Client is the EdgeUpdate client of the WebView2 runtime. Microsoft
// documents its "pv" value as the way to find an installed runtime: under
// the machine for a per-machine install (the 32-bit view on 64-bit Windows),
// under the user for a per-user one.
const webView2Client = `Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`

// ErrNoWebView means the system has no web view for the window to use.
var ErrNoWebView = errors.New("the WebView2 runtime is not installed")

func (native) WebViewVersion() (string, error) {
	places := []struct {
		hive registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\` + webView2Client},
		{registry.LOCAL_MACHINE, `SOFTWARE\` + webView2Client},
		{registry.CURRENT_USER, `Software\` + webView2Client},
	}
	for _, at := range places {
		if v := registryVersion(at.hive, at.path); v != "" {
			return v, nil
		}
	}
	return "", ErrNoWebView
}

// registryVersion reads the "pv" value of a key; empty when it is missing
// or says 0.0.0.0, which an uninstall leaves behind.
func registryVersion(hive registry.Key, path string) string {
	key, err := registry.OpenKey(hive, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	v, _, err := key.GetStringValue("pv")
	if err != nil || v == "" || v == "0.0.0.0" {
		return ""
	}
	return v
}

func (native) Tell(title, text, link string) {
	t, err1 := windows.UTF16PtrFromString(title)
	m, err2 := windows.UTF16PtrFromString(text)
	if err1 != nil || err2 != nil {
		return
	}
	style := uint32(windows.MB_ICONWARNING)
	if link != "" {
		style |= windows.MB_OKCANCEL
	}
	answer, err := windows.MessageBox(0, m, t, style)
	const idOK = 1 // what MessageBox returns for OK
	if err != nil || link == "" || answer != idOK {
		return
	}
	if l, err := windows.UTF16PtrFromString(link); err == nil {
		_ = windows.ShellExecute(0, nil, l, nil, nil, windows.SW_SHOWNORMAL)
	}
}

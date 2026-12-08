package windows

import (
	"errors"
	"net/url"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The current user's proxy settings through WinHTTP: a fixed proxy, or the
// automatic script, found by its address or by asking the network.
var (
	winhttp             = windows.NewLazySystemDLL("winhttp.dll")
	procIEProxyConfig   = winhttp.NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	procWinHTTPOpen     = winhttp.NewProc("WinHttpOpen")
	procWinHTTPProxyFor = winhttp.NewProc("WinHttpGetProxyForUrl")
	procWinHTTPClose    = winhttp.NewProc("WinHttpCloseHandle")
	procGlobalFree      = kernel32.NewProc("GlobalFree")
)

// WinHTTP's constants used here.
const (
	winHTTPNoProxy       = 1     // WINHTTP_ACCESS_TYPE_NO_PROXY
	winHTTPAutoDetect    = 1     // WINHTTP_AUTOPROXY_AUTO_DETECT
	winHTTPConfigURL     = 2     // WINHTTP_AUTOPROXY_CONFIG_URL
	winHTTPDetectDHCPDNS = 1 | 2 // WINHTTP_AUTO_DETECT_TYPE_DHCP | _DNS_A
)

// ieProxyConfig is WINHTTP_CURRENT_USER_IE_PROXY_CONFIG.
type ieProxyConfig struct {
	autoDetect    int32
	autoConfigURL *uint16
	proxy         *uint16
	bypass        *uint16
}

// autoProxyOptions is WINHTTP_AUTOPROXY_OPTIONS.
type autoProxyOptions struct {
	flags           uint32
	autoDetectFlags uint32
	autoConfigURL   *uint16
	reserved        uintptr
	reserved2       uint32
	autoLogon       int32
}

// proxyInfo is WINHTTP_PROXY_INFO.
type proxyInfo struct {
	accessType uint32
	proxy      *uint16
	bypass     *uint16
}

// proxySettings are a proxy list and its bypass list, as text.
type proxySettings struct {
	list, bypass string
}

// Proxy asks the automatic script first, when one is set or is to be
// found, then the fixed proxy.
func (native) Proxy(target *url.URL) (*url.URL, error) {
	if !hasProc(procIEProxyConfig) {
		return nil, nil // no WinHTTP: direct
	}
	var cfg ieProxyConfig
	if r, _, err := procIEProxyConfig.Call(uintptr(unsafe.Pointer(&cfg))); r == 0 {
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
			return nil, nil // no settings at all: direct
		}
		return nil, err
	}
	fixed := proxySettings{list: takeWinHTTPText(cfg.proxy), bypass: takeWinHTTPText(cfg.bypass)}
	script := takeWinHTTPText(cfg.autoConfigURL)
	if cfg.autoDetect != 0 || script != "" {
		if found, ok := scriptProxy(target, script, cfg.autoDetect != 0); ok {
			return pickProxy(found.list, found.bypass, target)
		}
	}
	return pickProxy(fixed.list, fixed.bypass, target)
}

// scriptProxy runs the automatic script for target; ok is false when there
// is none to be found or it failed.
func scriptProxy(target *url.URL, script string, detect bool) (proxySettings, bool) {
	agent, err := windows.UTF16PtrFromString("smidja-explorer")
	if err != nil {
		return proxySettings{}, false
	}
	session, _, _ := procWinHTTPOpen.Call(uintptr(unsafe.Pointer(agent)), winHTTPNoProxy, 0, 0, 0)
	if session == 0 {
		return proxySettings{}, false
	}
	defer closeWinHTTP(session)
	opts, ok := autoProxyFor(script, detect)
	address, err := windows.UTF16PtrFromString(target.String())
	if !ok || err != nil {
		return proxySettings{}, false
	}
	var info proxyInfo
	r, _, _ := procWinHTTPProxyFor.Call(session, uintptr(unsafe.Pointer(address)),
		uintptr(unsafe.Pointer(&opts)), uintptr(unsafe.Pointer(&info)))
	found := proxySettings{list: takeWinHTTPText(info.proxy), bypass: takeWinHTTPText(info.bypass)}
	switch {
	case r == 0:
		return proxySettings{}, false
	case info.accessType == winHTTPNoProxy:
		return proxySettings{}, true
	}
	return found, true
}

// autoProxyFor is the options that find the script: its address, or the
// network's answer.
func autoProxyFor(script string, detect bool) (autoProxyOptions, bool) {
	opts := autoProxyOptions{autoLogon: 1}
	if script != "" {
		p, err := windows.UTF16PtrFromString(script)
		if err != nil {
			return opts, false
		}
		opts.flags |= winHTTPConfigURL
		opts.autoConfigURL = p
	}
	if detect {
		opts.flags |= winHTTPAutoDetect
		opts.autoDetectFlags = winHTTPDetectDHCPDNS
	}
	return opts, true
}

func closeWinHTTP(h uintptr) {
	_, _, _ = procWinHTTPClose.Call(h)
}

// takeWinHTTPText reads a string WinHTTP allocated, and frees it.
func takeWinHTTPText(p *uint16) string {
	if p == nil {
		return ""
	}
	text := windows.UTF16PtrToString(p)
	_, _, _ = procGlobalFree.Call(uintptr(unsafe.Pointer(p)))
	return text
}

// hasProc says whether a system function is there to call.
func hasProc(p *windows.LazyProc) bool { return p.Find() == nil }

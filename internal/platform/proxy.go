package platform

import (
	"net/url"
	"path"
	"strings"
)

// A system's proxy settings, as Windows' WinHTTP writes them: a list of
// proxies, each "host:port", "scheme=host:port" or with a scheme of its
// own ("http://host:port"), and a list of hosts that go direct, with "*"
// as a wildcard and "<local>" for any name without a dot. Both lists are
// separated by semicolons or spaces.

// pickProxy is the proxy of list for target, nil for none: the entry for
// target's scheme, else one for any scheme, else a SOCKS entry.
func pickProxy(list, bypass string, target *url.URL) (*url.URL, error) {
	if strings.TrimSpace(list) == "" || bypassed(bypass, target.Hostname()) {
		return nil, nil
	}
	var anyScheme, socks string
	for _, entry := range fields(list) {
		scheme, addr, scoped := strings.Cut(entry, "=")
		switch {
		case !scoped:
			if anyScheme == "" {
				anyScheme = entry
			}
		case strings.EqualFold(scheme, target.Scheme):
			return proxyURL(addr, "http")
		case strings.EqualFold(scheme, "socks"):
			socks = addr
		}
	}
	switch {
	case anyScheme != "":
		return proxyURL(anyScheme, "http")
	case socks != "":
		return proxyURL(socks, "socks5")
	}
	return nil, nil
}

// proxyURL is an entry as an address, with scheme when it names none.
func proxyURL(entry, scheme string) (*url.URL, error) {
	if !strings.Contains(entry, "://") {
		entry = scheme + "://" + entry
	}
	return url.Parse(entry)
}

// bypassed says whether host goes direct by the bypass list.
func bypassed(bypass, host string) bool {
	host = strings.ToLower(host)
	for _, rule := range fields(bypass) {
		rule = strings.ToLower(rule)
		if rule == "<local>" {
			if !strings.Contains(host, ".") {
				return true
			}
			continue
		}
		rule = strings.TrimPrefix(strings.TrimPrefix(rule, "http://"), "https://")
		if ok, err := path.Match(rule, host); err == nil && ok {
			return true
		}
	}
	return false
}

// fields splits a list at semicolons and spaces.
func fields(list string) []string {
	return strings.FieldsFunc(list, func(r rune) bool { return r == ';' || r == ' ' || r == '\t' })
}

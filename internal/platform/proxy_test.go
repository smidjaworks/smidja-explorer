package platform

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestTheSystemsProxyListIsReadForTheAddress(t *testing.T) {
	cases := []struct{ list, bypass, target, want string }{
		{"", "", "https://huggingface.co/x", ""},
		{"proxy:8080", "", "https://huggingface.co/x", "http://proxy:8080"},
		{"http=a:1;https=b:2", "", "https://huggingface.co/x", "http://b:2"},
		{"http=a:1;https=b:2", "", "http://example.com/", "http://a:1"},
		{"ftp=a:1 socks=s:1080", "", "https://example.com/", "socks5://s:1080"},
		{"http://p:3128", "", "https://example.com/", "http://p:3128"},
		{"proxy:8080", "*.nvidia.com;<local>", "https://developer.download.nvidia.com/x", ""},
		{"proxy:8080", "<local>", "http://intranet/x", ""},
		{"proxy:8080", "<local>", "https://api.nuget.org/x", "http://proxy:8080"},
	}
	for _, tc := range cases {
		target, err := url.Parse(tc.target)
		if err != nil {
			t.Fatal(err)
		}
		got, err := pickProxy(tc.list, tc.bypass, target)
		if err != nil {
			t.Fatal(err)
		}
		gotText := ""
		if got != nil {
			gotText = got.String()
		}
		if gotText != tc.want {
			t.Errorf("%q bypass %q for %s: got %q, want %q", tc.list, tc.bypass, tc.target, gotText, tc.want)
		}
	}
}

func TestTheVCRuntimeIsLookedForByName(t *testing.T) {
	dir := t.TempDir()
	writeEmpty(t, dir, "MSVCP140.dll")
	writeEmpty(t, dir, "VCRUNTIME140.dll")
	got := vcMissing(dir)
	if len(got) != 2 || got[0] != "MSVCP140_1.dll" || got[1] != "VCRUNTIME140_1.dll" {
		t.Errorf("missing %q", got)
	}
}

func writeEmpty(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

package platform

import (
	"strings"
	"testing"
	"unicode/utf16"

	"reflib/internal/contracts"
)

func TestParseZone(t *testing.T) {
	full := contracts.Origin{Zone: 3, ReferrerURL: "https://www.pixiv.net/", HostURL: "https://i.pximg.net/img-original/img/1_p0.png"}
	tests := []struct {
		name string
		text string
		want contracts.Origin
		ok   bool
	}{
		{"crlf", "[ZoneTransfer]\r\nZoneId=3\r\nReferrerUrl=https://www.pixiv.net/\r\nHostUrl=https://i.pximg.net/img-original/img/1_p0.png\r\n", full, true},
		{"lf", "[ZoneTransfer]\nZoneId=3\nReferrerUrl=https://www.pixiv.net/\nHostUrl=https://i.pximg.net/img-original/img/1_p0.png", full, true},
		{"case and spaces", "[zonetransfer]\n  zoneid = 3 \nREFERRERURL=https://www.pixiv.net/\nhosturl=https://i.pximg.net/img-original/img/1_p0.png\n", full, true},
		{"zone only", "[ZoneTransfer]\r\nZoneId=3\r\n", contracts.Origin{Zone: 3}, true},
		{"host only", "[ZoneTransfer]\r\nHostUrl=https://x.test/a.png\r\n", contracts.Origin{HostURL: "https://x.test/a.png"}, true},
		{"equals in url", "[ZoneTransfer]\nHostUrl=https://x.test/a.png?name=orig&x=1\n", contracts.Origin{HostURL: "https://x.test/a.png?name=orig&x=1"}, true},
		{"other section skipped", "[Other]\nHostUrl=https://no.test/\n[ZoneTransfer]\nZoneId=3\n", contracts.Origin{Zone: 3}, true},
		{"empty", "", contracts.Origin{}, false},
		{"section only", "[ZoneTransfer]\r\n", contracts.Origin{}, false},
		{"garbage", "\x00\x01 not an ini file\n===\n[[[\n", contracts.Origin{}, false},
		{"bad zone", "[ZoneTransfer]\nZoneId=internet\n", contracts.Origin{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseZone(tt.text)
			if got != tt.want || ok != tt.ok {
				t.Errorf("got %+v ok=%v, want %+v ok=%v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestReadZoneEncodings(t *testing.T) {
	text := "[ZoneTransfer]\r\nZoneId=3\r\nHostUrl=https://x.test/ä.png\r\n"
	want := contracts.Origin{Zone: 3, HostURL: "https://x.test/ä.png"}
	tests := map[string][]byte{
		"utf-8":            []byte(text),
		"utf-8 bom":        append([]byte{0xEF, 0xBB, 0xBF}, text...),
		"utf-16le bom":     utf16Bytes(text, false),
		"utf-16be bom":     utf16Bytes(text, true),
		"utf-16 odd bytes": append(utf16Bytes(text, false), 0x41),
	}
	for name, b := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok, err := readZone(strings.NewReader(string(b)))
			if err != nil || !ok || got != want {
				t.Errorf("got %+v ok=%v err=%v", got, ok, err)
			}
		})
	}
}

func utf16Bytes(s string, bigEndian bool) []byte {
	out := []byte{0xFF, 0xFE}
	if bigEndian {
		out = []byte{0xFE, 0xFF}
	}
	for _, u := range utf16.Encode([]rune(s)) {
		lo, hi := byte(u), byte(u>>8)
		if bigEndian {
			lo, hi = hi, lo
		}
		out = append(out, lo, hi)
	}
	return out
}

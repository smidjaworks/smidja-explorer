package platform

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"

	"reflib/internal/contracts"
)

// maxZoneBytes bounds what is read of a Zone.Identifier stream. Browsers
// write a few hundred bytes; a longer stream is cut, not refused.
const maxZoneBytes = 64 << 10

// readZone reads a Zone.Identifier stream: INI text with a [ZoneTransfer]
// section holding ZoneId, ReferrerUrl and HostUrl.
func readZone(r io.Reader) (contracts.Origin, bool, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxZoneBytes))
	if err != nil {
		return contracts.Origin{}, false, err
	}
	o, ok := parseZone(decodeZone(b))
	return o, ok, nil
}

// decodeZone turns the stream's bytes into text. Browsers write ANSI or
// UTF-8; some tools write UTF-16 with a byte order mark.
func decodeZone(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return string(b[3:])
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		return utf16Text(b[2:], false)
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return utf16Text(b[2:], true)
	}
	return string(b)
}

func utf16Text(b []byte, bigEndian bool) string {
	units := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		lo, hi := b[i], b[i+1]
		if bigEndian {
			lo, hi = hi, lo
		}
		units = append(units, uint16(lo)|uint16(hi)<<8)
	}
	return string(utf16.Decode(units))
}

// parseZone reads the keys of the [ZoneTransfer] section, and keys before
// any section. ok is true when at least one known key was found. Unknown
// keys, other sections and lines that are not key=value are skipped.
func parseZone(text string) (contracts.Origin, bool) {
	var o contracts.Origin
	found, inZone := false, true
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inZone = strings.EqualFold(strings.Trim(line, "[] \t"), "ZoneTransfer")
			continue
		}
		key, value, isPair := strings.Cut(line, "=")
		if inZone && isPair && setZoneKey(&o, strings.TrimSpace(key), strings.TrimSpace(value)) {
			found = true
		}
	}
	return o, found
}

// setZoneKey stores one key and reports whether it was a known one with a
// usable value.
func setZoneKey(o *contracts.Origin, key, value string) bool {
	switch strings.ToLower(key) {
	case "zoneid":
		zone, err := strconv.Atoi(value)
		if err != nil {
			return false
		}
		o.Zone = zone
	case "hosturl":
		o.HostURL = value
	case "referrerurl":
		o.ReferrerURL = value
	default:
		return false
	}
	return true
}

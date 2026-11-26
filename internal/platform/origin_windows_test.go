//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/contracts"
)

func TestReadOriginFromZoneIdentifier(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pic.png")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	zone := "[ZoneTransfer]\r\nZoneId=3\r\nReferrerUrl=https://example.test/post/1\r\nHostUrl=https://cdn.example.test/pic.png\r\n"
	if err := os.WriteFile(file+":Zone.Identifier", []byte(zone), 0o644); err != nil {
		t.Skipf("this volume has no alternate data streams: %v", err)
	}
	o, ok, err := New().ReadOrigin(file)
	if err != nil || !ok || o.Zone != 3 || o.HostURL != "https://cdn.example.test/pic.png" || o.ReferrerURL != "https://example.test/post/1" {
		t.Errorf("got %+v ok=%v err=%v", o, ok, err)
	}
}

func TestReadOriginWithoutStream(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain.png")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	o, ok, err := New().ReadOrigin(file)
	if err != nil || ok || o != (contracts.Origin{}) {
		t.Errorf("got %+v ok=%v err=%v", o, ok, err)
	}
}

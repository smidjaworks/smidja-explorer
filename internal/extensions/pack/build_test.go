package pack

import (
	"crypto/ed25519"
	"testing"
)

// A package built is read back: listed, signed by the key, the packer's
// own files replaced.
func TestABuiltPackageIsAccepted(t *testing.T) {
	files := goodFiles()
	files[FilesPath] = []byte("stale\n")
	data, err := Build(files, testKey)
	if err != nil {
		t.Fatal(err)
	}
	v := Read(data, DefaultLimits)
	pub, _ := testKey.Public().(ed25519.PublicKey)
	if !v.Accepted || v.Key != Fingerprint(pub) {
		t.Fatalf("accepted %v, key %q (%v)", v.Accepted, v.Key, v.Err)
	}
	unsigned, err := Build(goodFiles(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if v := Read(unsigned, DefaultLimits); !v.Accepted || v.Key != "" {
		t.Errorf("unsigned: accepted %v, key %q (%v)", v.Accepted, v.Key, v.Err)
	}
}

// A key file read back is the key written.
func TestAKeyFileIsReadBack(t *testing.T) {
	got, err := ParsePrivate(PrivateText(testKey))
	if err != nil || !got.Equal(testKey) {
		t.Fatalf("read back %v, %v", got, err)
	}
	pub, _ := testKey.Public().(ed25519.PublicKey)
	if back, err := ParsePublic(PublicText(pub)[:len(PublicText(pub))-1]); err != nil || !back.Equal(pub) {
		t.Errorf("public read back %v, %v", back, err)
	}
	if _, err := ParsePrivate("AAAA"); err == nil {
		t.Error("a short seed read")
	}
}

func TestVersionsAreOrdered(t *testing.T) {
	for _, c := range []struct {
		a, b  string
		older bool
		ok    bool
	}{
		{"0.1.0", "0.2.0", true, true},
		{"0.10.0", "0.9.2", false, true},
		{"1.0.0-beta.1", "1.0.0", true, true},
		{"1.0.0-beta.2", "1.0.0-beta.10", true, true},
		{"1.0.0-1", "1.0.0-alpha", true, true},
		{"1.0.0", "1.0.0", false, true},
		{"build-77", "1.0.0", false, false},
	} {
		older, ok := Older(c.a, c.b)
		if older != c.older || ok != c.ok {
			t.Errorf("Older(%q, %q) = %v, %v; want %v, %v", c.a, c.b, older, ok, c.older, c.ok)
		}
	}
}

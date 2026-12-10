package pack

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

// manifest is a good explorer manifest with the given app, id and version.
func manifest(app, id, version string) []byte {
	return []byte(`{"protocol":[1],"app":"` + app + `","profile":[1],"id":"` + id + `","version":"` + version + `",` +
		`"name":{"en":"Test"},"about":{"en":"A test."},"hooks":["files.command"],"permissions":["ui.command"],` +
		`"commands":[{"id":"check","scope":"folder","label":{"en":"Check"}}],` +
		`"run":{"runtime":"node","entry":"server.mjs"}}`)
}

// goodFiles are a good package's own files.
func goodFiles() map[string][]byte {
	return map[string][]byte{
		"extension.json": manifest("explorer", "test", "1.0.0"),
		"server.mjs":     []byte("// nothing\n"),
	}
}

// list is META/files.sha256 for files.
func list(files map[string][]byte) []byte {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(files)) {
		sum := sha256.Sum256(files[name])
		b.WriteString(hex.EncodeToString(sum[:]) + "  " + name + "\n")
	}
	return []byte(b.String())
}

// testKey is a key from a constant seed.
var testKey = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))

// packed is a package of files with their list, signed by key when not nil.
func packed(t testing.TB, files map[string][]byte, key ed25519.PrivateKey) []byte {
	t.Helper()
	all := maps.Clone(files)
	all[FilesPath] = list(files)
	if key != nil {
		pub, _ := key.Public().(ed25519.PublicKey)
		sig, err := json.Marshal(Signature{
			Key:       base64.StdEncoding.EncodeToString(pub),
			Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, all[FilesPath])),
		})
		if err != nil {
			t.Fatal(err)
		}
		all[SignaturePath] = sig
	}
	return zipOf(t, all)
}

// zipOf zips files as they are, in path order.
func zipOf(t testing.TB, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(files[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func wantReason(t *testing.T, v Verdict, want Reason) {
	t.Helper()
	if v.Accepted || v.Reason != want {
		t.Fatalf("accepted %v, reason %q (%v); want refused for %q", v.Accepted, v.Reason, v.Err, want)
	}
	if !errors.Is(v.Err, ErrInvalid) {
		t.Errorf("the error %v does not wrap ErrInvalid", v.Err)
	}
}

func TestAGoodPackageIsAccepted(t *testing.T) {
	v := Read(packed(t, goodFiles(), testKey), DefaultLimits)
	if !v.Accepted {
		t.Fatalf("refused: %v", v.Err)
	}
	pub, _ := testKey.Public().(ed25519.PublicKey)
	if v.Key != Fingerprint(pub) || v.Manifest.Manifest.ID != "test" || v.Package.SHA256 == "" {
		t.Errorf("verdict %+v", v)
	}
	if v := Read(packed(t, goodFiles(), nil), DefaultLimits); !v.Accepted || v.Key != "" {
		t.Errorf("unsigned: accepted %v, key %q (%v)", v.Accepted, v.Key, v.Err)
	}
}

func TestOverTheLimitsIsRefused(t *testing.T) {
	data := packed(t, goodFiles(), nil)
	for name, limits := range map[string]Limits{
		"size":     {MaxSize: int64(len(data)) - 1, MaxFiles: 100, MaxUnpacked: 1 << 20},
		"entries":  {MaxSize: 1 << 20, MaxFiles: 2, MaxUnpacked: 1 << 20},
		"unpacked": {MaxSize: 1 << 20, MaxFiles: 100, MaxUnpacked: 100},
	} {
		t.Run(name, func(t *testing.T) { wantReason(t, Read(data, limits), ReasonLimits) })
	}
}

func TestNotAZipIsRefused(t *testing.T) {
	wantReason(t, Read([]byte("not a zip at all"), DefaultLimits), ReasonZip)
}

// A path with a part ending in a dot or a space is refused: Windows drops
// them, so it would unpack onto its twin (run.exe. onto run.exe).
func TestATrailingDotOrSpaceIsRefused(t *testing.T) {
	for _, name := range []string{"server.mjs.", "server.mjs ", "lib./a.js", "lib /a.js", "lib/a.js..."} {
		t.Run(name, func(t *testing.T) {
			files := goodFiles()
			files[name] = []byte("x")
			wantReason(t, Read(packed(t, files, nil), DefaultLimits), ReasonPath)
		})
	}
}

func TestABrokenListIsRefused(t *testing.T) {
	files := goodFiles()
	for name, l := range map[string]string{
		"missing":       "",
		"no last LF":    strings.TrimSuffix(string(list(files)), "\n"),
		"one space":     strings.Replace(string(list(files)), "  ", " ", 1),
		"upper case":    strings.ToUpper(string(list(files)[:64])) + string(list(files)[64:]),
		"listed twice":  string(list(files)) + string(list(files)),
		"not hex":       "zz" + string(list(files)[2:]),
		"an empty path": string(list(files)[:64]) + "  \n",
	} {
		t.Run(name, func(t *testing.T) {
			all := map[string][]byte{"extension.json": files["extension.json"], "server.mjs": files["server.mjs"]}
			if l != "" {
				all[FilesPath] = []byte(l)
			}
			wantReason(t, Read(zipOf(t, all), DefaultLimits), ReasonListFormat)
		})
	}
}

func TestAnUnreadableSignatureIsRefused(t *testing.T) {
	files := goodFiles()
	for name, sig := range map[string]string{
		"not JSON":  "{",
		"short key": `{"key":"AAAA","signature":"AAAA"}`,
		"not b64":   `{"key":"` + base64.StdEncoding.EncodeToString(make([]byte, 32)) + `","signature":"%%"}`,
	} {
		t.Run(name, func(t *testing.T) {
			all := maps.Clone(files)
			all[FilesPath] = list(files)
			all[SignaturePath] = []byte(sig)
			wantReason(t, Read(zipOf(t, all), DefaultLimits), ReasonSignature)
		})
	}
}

func TestTheManifestsAreReadByApp(t *testing.T) {
	cases := map[string]struct {
		files map[string][]byte
		want  Reason
	}{
		"none":                {map[string][]byte{"server.mjs": nil}, ReasonManifest},
		"another app's only":  {map[string][]byte{"extension.notes.json": manifest("notes", "test", "1.0.0")}, ReasonManifest},
		"named for another":   {map[string][]byte{"extension.notes.json": manifest("explorer", "test", "1.0.0")}, ReasonManifest},
		"twice for one app":   {map[string][]byte{"extension.json": manifest("explorer", "test", "1.0.0"), "extension.explorer.json": manifest("explorer", "test", "1.0.0")}, ReasonManifest},
		"another unreadable":  {map[string][]byte{"extension.json": manifest("explorer", "test", "1.0.0"), "extension.notes.json": []byte("[")}, ReasonManifest},
		"not the schema's":    {map[string][]byte{"extension.json": []byte(`{"app":"explorer","id":"test","version":"1.0.0"}`)}, ReasonManifest},
		"a publisher differs": {map[string][]byte{"extension.json": manifest("explorer", "test", "1.0.0"), "extension.notes.json": []byte(`{"app":"notes","id":"test","version":"1.0.0","publisher":{"id":"other"}}`)}, ReasonManifestsDiffer},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			c.files["server.mjs"] = []byte("//\n")
			wantReason(t, Read(packed(t, c.files, nil), DefaultLimits), c.want)
		})
	}
}

func TestAPackageVersionIsSemantic(t *testing.T) {
	for v, want := range map[string]bool{
		"1.0.0": true, "0.1.12": true, "1.0.0-beta.1": true, "2.0.0-rc-1": true,
		"1.0": false, "01.0.0": false, "1.0.0+build": false, "1.0.0-": false, "1.0.0-a..b": false, "1.0.0-é": false, "v1.0.0": false, "1.x.0": false,
	} {
		if got := semantic(v); got != want {
			t.Errorf("semantic(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestAPictureFailingIsAcceptedWithTheFallback(t *testing.T) {
	files := goodFiles()
	files["extension.json"] = bytes.Replace(files["extension.json"], []byte(`"hooks"`), []byte(`"icon":{"file":"icon.svg","fallback":"search"},"hooks"`), 1)
	files["icon.svg"] = []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="x()"></svg>`)
	v := Read(packed(t, files, nil), DefaultLimits)
	if !v.Accepted || !v.IconFallback || v.Manifest.Icon != nil {
		t.Fatalf("accepted %v, fallback %v, icon %v (%v)", v.Accepted, v.IconFallback, v.Manifest.Icon, v.Err)
	}
	files["icon.svg"] = []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h1"/></svg>`)
	v = Read(packed(t, files, nil), DefaultLimits)
	if !v.Accepted || v.IconFallback || v.Manifest.Icon == nil || v.Manifest.Icon.Type != "image/svg+xml" {
		t.Fatalf("a clean SVG: accepted %v, fallback %v, icon %v (%v)", v.Accepted, v.IconFallback, v.Manifest.Icon, v.Err)
	}
}

// FuzzRead holds Read to a verdict for any bytes: no panic, a reason when
// refused, a package and a manifest when accepted.
func FuzzRead(f *testing.F) {
	f.Add(packed(f, goodFiles(), testKey))
	f.Add(packed(f, goodFiles(), nil))
	f.Add([]byte("PK\x03\x04"))
	f.Fuzz(func(t *testing.T, data []byte) {
		v := Read(data, Limits{MaxSize: 1 << 20, MaxFiles: 50, MaxUnpacked: 1 << 20})
		if v.Accepted && (v.Package == nil || v.Manifest.Refused()) {
			t.Fatalf("accepted without a package or with a refusing manifest: %+v", v)
		}
		if !v.Accepted && v.Reason == "" {
			t.Fatalf("refused without a reason: %v", v.Err)
		}
	})
}

package markettest

import (
	"bytes"
	"crypto/ed25519"
	"strings"
	"testing"

	"reflib/internal/extensions"
	"reflib/internal/extensions/pack"
)

// Item is the name the tests' sources list the extension "versions" by:
// its publisher's ID and its own. OtherItem is another publisher's
// extension with the same ID.
const (
	Item      = "test.versions"
	OtherItem = "other.versions"
)

// KeyA and KeyB are two publishers' keys, the same in every run.
var (
	KeyA = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, ed25519.SeedSize))
	KeyB = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, ed25519.SeedSize))
)

// Fingerprint is the fingerprint of key's public key.
func Fingerprint(key ed25519.PrivateKey) string {
	pub, _ := key.Public().(ed25519.PublicKey)
	return pack.Fingerprint(pub)
}

// Package is a package of the extension "versions" of the publisher "test"
// at version, signed by key, asking to run commands and perms.
func Package(t *testing.T, version string, key ed25519.PrivateKey, perms ...string) []byte {
	t.Helper()
	return build(t, Manifest(version, perms...), version, key)
}

// OtherPackage is Package of the publisher "other": OtherItem.
func OtherPackage(t *testing.T, version string, key ed25519.PrivateKey) []byte {
	t.Helper()
	return build(t, strings.Replace(Manifest(version), testPublisher, `"publisher":{"id":"other","name":"Other publisher"},`, 1), version, key)
}

// build is the package of manifest at version, signed by key.
func build(t *testing.T, manifest, version string, key ed25519.PrivateKey) []byte {
	t.Helper()
	data, err := pack.Build(map[string][]byte{
		"extension.json": []byte(manifest), "server.mjs": []byte("// " + version + "\n"),
	}, key)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// testPublisher is the publisher in Manifest.
const testPublisher = `"publisher":{"id":"test","name":"Test publisher"},`

// Manifest is the manifest of Package.
func Manifest(version string, perms ...string) string {
	asked := `"` + strings.Join(append([]string{extensions.PermCommand}, perms...), `","`) + `"`
	return `{"protocol":[1],"app":"explorer","profile":[1],"id":"versions","version":"` + version + `",` +
		testPublisher +
		`"name":{"en":"Versions"},"about":{"en":"A test."},"hooks":["files.command"],"permissions":[` + asked + `],` +
		`"commands":[{"id":"check","scope":"folder","label":{"en":"Check"}}],"run":{"runtime":"node","entry":"server.mjs"}}`
}

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/update"
)

// settingsFile is what a release is built with: the address the app asks for a newer release and the public key
// it checks one with. Every build of the task release has both; any other build has neither, so its updates are
// off. The key stays the same from release to release: an app installed trusts only the one built into it.
const settingsFile = "build/release.json"

type settings struct {
	Updates   string `json:"updates"`
	PublicKey string `json:"publicKey"`
}

func readSettings(root string) (settings, error) {
	var s settings
	data, err := os.ReadFile(inRoot(root, settingsFile))
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("%s: %w", settingsFile, err)
	}
	return s, nil
}

func valueCommand(root string, args []string) error {
	s, err := readSettings(root)
	if err != nil {
		return err
	}
	values := map[string]string{"updates": s.Updates, "key": s.PublicKey}
	if len(args) != 1 || values[args[0]] == "" {
		return fmt.Errorf("value updates|key, both set in %s", settingsFile)
	}
	fmt.Println(values[args[0]])
	return nil
}

// keygenCommand makes the key pair. The private key is a PKCS #8 PEM file, as OpenSSL writes and reads it.
func keygenCommand(root string, args []string) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	if inside, err := isInside(root, args[0]); err != nil || inside {
		return errors.Join(err, errors.New("keep the private key outside the repository"))
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := writeKey(args[0], key); err != nil {
		return err
	}
	fmt.Printf("The private key is in %s: back it up, and never put it in the repository.\n", args[0])
	fmt.Printf("The public key, for publicKey in %s:\n%s\n", settingsFile, base64.StdEncoding.EncodeToString(pub))
	return nil
}

func isInside(root, path string) (bool, error) {
	from, err := filepath.Abs(root)
	if err != nil {
		return false, err
	}
	to, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	if !strings.EqualFold(filepath.VolumeName(from), filepath.VolumeName(to)) {
		return false, nil
	}
	rel, err := filepath.Rel(from, to)
	if err != nil {
		return false, err
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}

// writeKey writes the private key into a new file: one there is never written over.
func writeKey(path string, key ed25519.PrivateKey) error {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return errors.Join(pem.Encode(f, &pem.Block{Type: "PRIVATE KEY", Bytes: der}), f.Close())
}

// readKey reads the private key from the file keyEnv names and holds it to the public key the app is built with.
func readKey(s settings) (ed25519.PrivateKey, error) {
	pub, err := update.ParseKey(s.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("publicKey in %s: %w; make the key once: go run ./cmd/release keygen <file outside the repository>", settingsFile, err)
	}
	path := os.Getenv(keyEnv)
	if path == "" {
		return nil, fmt.Errorf("%s does not name the private key's file", keyEnv)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("%s is not a PEM file", path)
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%s is not an Ed25519 key", path)
	}
	if !pub.Equal(key.Public()) {
		return nil, fmt.Errorf("the key in %s is not the private half of publicKey in %s", path, settingsFile)
	}
	return key, nil
}

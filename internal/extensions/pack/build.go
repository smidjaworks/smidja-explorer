package pack

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Build packs files, an extension's folder by path with /, as the family's
// container: every file listed in META/files.sha256 with its hash, sorted,
// and META/signature by key when key is not nil. Files under META/ are the
// packer's and are left out. The result is what Check accepts.
func Build(files map[string][]byte, key ed25519.PrivateKey) ([]byte, error) {
	own := map[string][]byte{}
	for name, data := range files {
		if !strings.HasPrefix(name, "META/") {
			own[name] = data
		}
	}
	all := maps.Clone(own)
	all[FilesPath] = hashList(own)
	if key != nil {
		sig, err := sign(key, all[FilesPath])
		if err != nil {
			return nil, err
		}
		all[SignaturePath] = sig
	}
	return zipped(all)
}

// hashList is META/files.sha256 for files: "<sha256>  <path>" lines, LF,
// sorted by path.
func hashList(files map[string][]byte) []byte {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(files)) {
		sum := sha256.Sum256(files[name])
		b.WriteString(hex.EncodeToString(sum[:]) + "  " + name + "\n")
	}
	return []byte(b.String())
}

// sign is META/signature: key's public half and its signature of list.
func sign(key ed25519.PrivateKey, list []byte) ([]byte, error) {
	pub, ok := key.Public().(ed25519.PublicKey)
	if !ok || len(key) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("pack: not an Ed25519 private key")
	}
	return json.Marshal(Signature{
		Key:       base64.StdEncoding.EncodeToString(pub),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, list)),
	})
}

// zipped is files zipped in path order.
func zipped(files map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		w, err := zw.Create(name)
		if err != nil {
			return nil, fmt.Errorf("pack: %w", err)
		}
		if _, err := w.Write(files[name]); err != nil {
			return nil, fmt.Errorf("pack: %w", err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("pack: %w", err)
	}
	return buf.Bytes(), nil
}

// The key files smidja extension keygen writes: the private key's seed and the
// public key, each in standard base64 on one line.

// PrivateText is the private key as its key file holds it: its seed.
func PrivateText(key ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(key.Seed()) + "\n"
}

// PublicText is the public key as its key file holds it.
func PublicText(pub ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(pub) + "\n"
}

// ParsePrivate reads a private key file: a seed in standard base64, alone
// as PrivateText writes it, or in the seed field of a JSON object, as
// smidja-marketplace's mkt keygen does.
func ParsePrivate(text string) (ed25519.PrivateKey, error) {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "{") {
		var file struct {
			Seed string `json:"seed"`
		}
		if err := json.Unmarshal([]byte(text), &file); err != nil {
			return nil, fmt.Errorf("private key: %w", err)
		}
		text = file.Seed
	}
	seed, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil, fmt.Errorf("private key: %w", err)
	}
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("private key: %d bytes, want %d", len(seed), ed25519.SeedSize)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

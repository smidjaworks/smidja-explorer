package update

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// The check of a download (board 120, D4): SHA256SUMS must carry the
// owner's signature, made with the private key kept off this computer,
// and must list the file; the file's bytes must then have that SHA-256.
// A changed release cannot pass, since a new list needs the private key.

// The ways the check fails.
var (
	// ErrSignature is a SHA256SUMS whose signature is not the owner's key's.
	ErrSignature = errors.New("SHA256SUMS is not signed with the key built into this app")
	// ErrNotListed is a file SHA256SUMS does not name.
	ErrNotListed = errors.New("SHA256SUMS does not list the file")
)

// Verify checks sig, raw 64 bytes or the same in base64, as the signature
// of sums by key.
func Verify(sums, sig []byte, key ed25519.PublicKey) error {
	raw := sig
	if len(raw) != ed25519.SignatureSize {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
		if err != nil {
			return ErrSignature
		}
		raw = decoded
	}
	if len(key) != ed25519.PublicKeySize || len(raw) != ed25519.SignatureSize || !ed25519.Verify(key, sums, raw) {
		return ErrSignature
	}
	return nil
}

// SumOf is the SHA-256 SHA256SUMS lists for a file, in lower-case hex:
// lines of "<sha256>  <name>" as sha256sum writes them, "*" before a
// name in binary mode.
func SumOf(sums []byte, name string) (string, error) {
	for line := range bytes.Lines(sums) {
		sum, file, ok := strings.Cut(strings.TrimSpace(string(line)), " ")
		file = strings.TrimPrefix(strings.TrimSpace(file), "*")
		if !ok || file != name {
			continue
		}
		if b, err := hex.DecodeString(sum); err == nil && len(b) == 32 {
			return strings.ToLower(sum), nil
		}
		return "", fmt.Errorf("%w: the line of %s is not a SHA-256", ErrNotListed, name)
	}
	return "", fmt.Errorf("%w: %s", ErrNotListed, name)
}

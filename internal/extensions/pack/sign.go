package pack

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Signature is META/signature: the publisher's public key and its signature
// of META/files.sha256, both in standard base64.
type Signature struct {
	Key       string `json:"key"`
	Signature string `json:"signature"`
}

// errBadSignature says a signature does not verify.
var errBadSignature = errors.New("the signature does not verify")

var fingerprintEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Fingerprint names a public key: "ed25519:" and the first 16 bytes of its
// SHA-256 in base32 (RFC 4648, lower case, no padding).
func Fingerprint(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return "ed25519:" + strings.ToLower(fingerprintEncoding.EncodeToString(sum[:16]))
}

// Grouped is a fingerprint as a person reads it: its body in groups of
// four, apart by spaces.
func Grouped(fingerprint string) string {
	body, ok := strings.CutPrefix(fingerprint, "ed25519:")
	if !ok {
		return fingerprint
	}
	var groups []string
	for len(body) > 4 {
		groups = append(groups, body[:4])
		body = body[4:]
	}
	groups = append(groups, body)
	return "ed25519: " + strings.Join(groups, " ")
}

// ParsePublic reads a public key from standard base64.
func ParsePublic(text string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil, fmt.Errorf("public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key: %d bytes, want %d", len(raw), ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(raw), nil
}

// Verify checks that s signs message and is the key that signed it.
func Verify(s Signature, message []byte) (ed25519.PublicKey, error) {
	pub, err := ParsePublic(s.Key)
	if err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(s.Signature)
	if err != nil {
		return nil, fmt.Errorf("signature: %w", err)
	}
	if !ed25519.Verify(pub, message, raw) {
		return nil, errBadSignature
	}
	return pub, nil
}

// signer is the key that signed the package's list; nil when it is not
// signed.
func signer(files map[string][]byte) (ed25519.PublicKey, error) {
	raw, ok := files[SignaturePath]
	if !ok {
		return nil, nil
	}
	var s Signature
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, refuse(ReasonSignature, "%s: %v", SignaturePath, err)
	}
	pub, err := Verify(s, files[FilesPath])
	if err != nil {
		return nil, refuse(ReasonSignature, "%s: %v", SignaturePath, err)
	}
	return pub, nil
}

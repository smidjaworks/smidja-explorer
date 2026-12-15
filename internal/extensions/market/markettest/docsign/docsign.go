// Package docsign is test support: a document signed as the marketplace
// signs its catalogue and index. It is apart from markettest, which
// imports package market, so that package market's own tests use it too.
package docsign

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"

	"reflib/internal/extensions/pack"
)

// Signed is a document's bytes and its detached signature file's bytes,
// as a source serves them: ported from smidja-marketplace's index.Sign.
type Signed struct {
	Body      []byte
	Signature []byte
	SHA256    string
}

// Sign marshals a catalogue or an index and signs the bytes with key, as
// the marketplace does: indented by one space, a line end after it.
func Sign(doc any, key ed25519.PrivateKey) (Signed, error) {
	body, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		return Signed{}, err
	}
	body = append(body, '\n')
	pub, _ := key.Public().(ed25519.PublicKey)
	sig, err := json.Marshal(pack.Signature{
		Key:       base64.StdEncoding.EncodeToString(pub),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, body)),
	})
	if err != nil {
		return Signed{}, err
	}
	sum := sha256.Sum256(body)
	return Signed{Body: body, Signature: append(sig, '\n'), SHA256: hex.EncodeToString(sum[:])}, nil
}

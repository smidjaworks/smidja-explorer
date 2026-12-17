package models

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"slices"
)

// The licence texts the app holds itself (Apache-2.0 and the like, and
// NVIDIA's as they are in the pinned archives),
// embedded, each given only when its SHA-256 is the one the catalogue
// names: written beside a model for About › Licences offline, and shown
// before a download.

// licencesFolderName is the embedded texts' folder.
const licencesFolderName = "licences/"

//go:embed licences/*.txt
var licenceTexts embed.FS

// Writes says whether the app writes a licence's text into the entry's
// folder from its own copy: it holds one, and no archive brings it.
func (e CatalogueEntry) Writes(l LicencePart) bool {
	return l.Embedded != "" && !slices.ContainsFunc(e.Files, func(f File) bool {
		return slices.ContainsFunc(f.Extract, func(x Extract) bool { return x.To == l.Text })
	})
}

// EmbeddedText is the app's own copy of a licence's text, "" when it has
// none, or none of the bytes the catalogue names.
func EmbeddedText(l LicencePart) string {
	text, err := HeldText(l)
	if err != nil {
		return ""
	}
	return string(text)
}

// HeldText is the app's own copy of a licence's text, when it holds one
// whose SHA-256 is the catalogue's.
func HeldText(l LicencePart) ([]byte, error) {
	if l.Embedded == "" {
		return nil, fmt.Errorf("the app holds no text of %s", l.SPDX)
	}
	text, err := licenceTexts.ReadFile(licencesFolderName + l.Embedded + ".txt")
	if err != nil {
		return nil, fmt.Errorf("the app holds no text of %s", l.Embedded)
	}
	if sum := sha256.Sum256(text); hex.EncodeToString(sum[:]) != l.SHA256 {
		return nil, fmt.Errorf("the app's text of %s is not the one the catalogue names", l.Embedded)
	}
	return text, nil
}

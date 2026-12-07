package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// A fetched catalogue (ADR 0047 §16) is data from outside the app, so it
// is read more strictly than the built-in one: it may add or update models
// only, never the runtime pack, whose DLLs the app loads; each model's
// files must be of the kinds a model has; an entry with a field this app
// does not know is kept but shown as needing a newer version of the app.

// modelExtensions are the kinds of file a fetched model entry may have:
// the networks (ONNX for the worker, GGUF for llama-server), their labels
// and their configs; and tokenizer.model.
var modelExtensions = []string{".onnx", ".gguf", ".csv", ".txt", ".json"}

// tokenizerName is the one file without those extensions a model may have.
const tokenizerName = "tokenizer.model"

// ParseFetched reads a fetched catalogue. A format this app does not read
// is an error. Entries the rules above refuse are left out, and their IDs
// returned for the log.
func ParseFetched(data []byte) (Catalogue, []string, error) {
	var raw struct {
		Format  int               `json:"format"`
		Version int               `json:"version"`
		Entries []json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Catalogue{}, nil, fmt.Errorf("the fetched catalogue: %w", err)
	}
	if raw.Format != catalogueFormat {
		return Catalogue{}, nil, fmt.Errorf("the fetched catalogue's format %d is not %d", raw.Format, catalogueFormat)
	}
	cat := Catalogue{Format: raw.Format, Version: raw.Version, Entries: []CatalogueEntry{}}
	var refused []string
	for _, text := range raw.Entries {
		e, err := fetchedEntry(text)
		if err != nil {
			refused = append(refused, err.Error())
			continue
		}
		cat.Entries = append(cat.Entries, e)
	}
	return cat, refused, nil
}

// fetchedEntry reads one entry of a fetched catalogue, or says why it is
// refused.
func fetchedEntry(text json.RawMessage) (CatalogueEntry, error) {
	var e CatalogueEntry
	if err := json.Unmarshal(text, &e); err != nil {
		return CatalogueEntry{}, fmt.Errorf("an entry that is not one: %w", err)
	}
	if err := fetchedProblem(e); err != nil {
		return CatalogueEntry{}, err
	}
	e.needsNewer = !strictly(text) || !licencesHeld(e)
	return e, nil
}

// fetchedProblem says why a fetched entry is refused, or nil.
func fetchedProblem(e CatalogueEntry) error {
	if e.Kind != KindModel {
		return fmt.Errorf("%s: kind %q; the runtime pack comes only with the app", e.ID, e.Kind)
	}
	if err := e.Valid(); err != nil {
		return err
	}
	for _, f := range e.Files {
		if len(f.Extract) > 0 {
			return fmt.Errorf("%s: %s is an archive; a model's files are not", e.ID, f.Name)
		}
		if !modelFile(f.Name) {
			return fmt.Errorf("%s: %s is not a kind of file a model has", e.ID, f.Name)
		}
	}
	return nil
}

// modelFile says whether a name is of a kind a model's file may be.
func modelFile(name string) bool {
	if path.Base(name) == tokenizerName {
		return true
	}
	return slices.Contains(modelExtensions, strings.ToLower(path.Ext(name)))
}

// strictly says whether an entry has only fields this app knows, at every
// level.
func strictly(text json.RawMessage) bool {
	dec := json.NewDecoder(bytes.NewReader(text))
	dec.DisallowUnknownFields()
	var e CatalogueEntry
	return dec.Decode(&e) == nil
}

// licencesHeld says whether the app holds the text of every licence of a
// model; a model's texts are the app's own copies (writeLicences).
func licencesHeld(e CatalogueEntry) bool {
	for _, l := range e.Licences {
		if EmbeddedText(l) == "" {
			return false
		}
	}
	return true
}

// ErrNotNewer says a fetched catalogue is not newer than the built-in one.
var ErrNotNewer = errors.New("the fetched catalogue is not newer than the app's")

// Merged is the catalogue the manager offers from the built-in one and a
// fetched one. The fetched one counts only when its version is higher than
// the built-in one's; then each of its models is added, or replaces the
// built-in model with its ID. The built-in entries it does not list stay,
// and the runtime pack is always the built-in one. A release whose built-in
// catalogue is as new or newer wins whole.
func Merged(builtIn, fetched Catalogue) (Catalogue, error) {
	if fetched.Version <= builtIn.Version {
		return builtIn, ErrNotNewer
	}
	out := Catalogue{Format: builtIn.Format, Version: fetched.Version, Entries: slices.Clone(builtIn.Entries)}
	for _, e := range fetched.Entries {
		i := slices.IndexFunc(out.Entries, func(b CatalogueEntry) bool { return b.ID == e.ID })
		switch {
		case i < 0:
			out.Entries = append(out.Entries, e)
		case out.Entries[i].Kind == KindModel:
			out.Entries[i] = e
		}
	}
	return out, nil
}

// CatalogueURL is the address the catalogue's updates come from, an https
// address of a catalogue.json; "" is off. A build sets it with
//
//	-ldflags "-X reflib/internal/models.CatalogueURL=https://..."
//
// and the owner's advanced setting (SetCatalogueAddress) overrides it.
var CatalogueURL = ""

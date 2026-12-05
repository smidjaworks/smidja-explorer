package models

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	c "reflib/internal/contracts"
)

// The registry's reader of the installed models (ADR 0047 §15): each row's
// manifest is its catalogue entry as installed, read by the model manager,
// with its files in the manager's models folder as it is now.

// Reader is the reader of the installed models for the registry: their
// entries as installed, with the files where the models folder is now.
func (m *Manager) Reader() Reader {
	return func(row c.InstalledModel) (Installed, error) {
		return readInstalled(row, m.rootPath(context.Background()))
	}
}

// readInstalled is one installed model's entry for the registry, its
// files in root's models folder. Only entries this app runs are read.
func readInstalled(row c.InstalledModel, root string) (Installed, error) {
	var e CatalogueEntry
	if err := json.Unmarshal(row.Manifest, &e); err != nil {
		return Installed{}, err
	}
	if e.Kind != KindModel || (!e.Supported() && !e.served()) {
		return Installed{}, fmt.Errorf("it runs in %q, which this version does not run", e.RunsIn)
	}
	if producerOf(row.Role) == "" {
		return Installed{}, errNoInfo(row.ID)
	}
	dir := modelDir(root, row.ID)
	in := Installed{Entry: e.Runner(dir, row.Labels), When: e.When, Scale: e.Scale()}
	if e.RunsIn == RunsInLlama {
		in.Server = &ServerModel{Entry: e, Dir: dir}
	}
	return in, nil
}

// producerOf is the producer of a role's models, by the role's name.
func producerOf(role c.ModelRole) string {
	switch {
	case strings.HasPrefix(string(role), "tagger:"):
		return c.ProducerTagger
	case strings.HasPrefix(string(role), "embedder:"):
		return c.ProducerEmbedder
	case strings.HasPrefix(string(role), "captioner:"):
		return c.ProducerCaptioner
	case role == c.RoleDetectorFace:
		return c.ProducerFaceDetector
	case role == c.RoleRecogniserFace:
		return c.ProducerFaceRecogniser
	}
	return ""
}

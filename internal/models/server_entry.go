package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"

	c "reflib/internal/contracts"
)

// A model llama-server runs (ADR 0008, 0059 §2): its catalogue entry says
// everything particular to it, so a new model of a kind the app reads is
// a new entry, never new code. It is offered for download like a model the
// worker runs, with llama-server's own download (ServerPack).

// RunsInLlama is the RunsIn of a model llama-server runs.
const RunsInLlama = "llama-server"

// ServerSpec is the part of an entry that a model llama-server runs has:
// how the server is started, and for a captioner what it is asked.
type ServerSpec struct {
	Model     string `json:"model"`            // the GGUF file, one of the entry's files
	MMProj    string `json:"mmproj,omitempty"` // the vision projector's GGUF file: a captioner's
	Context   int    `json:"context"`          // the context in tokens, -c
	GPULayers int    `json:"gpu_layers"`       // the layers on the card, -ngl
	Pooling   string `json:"pooling,omitempty"`
	// QueryPrefix is put before a sentence searched, never before a
	// description, for a text embedder trained with an instruction on its
	// queries (Qwen3-Embedding): a text embedder's only.
	QueryPrefix string `json:"query_prefix,omitempty"`

	// A captioner's request: the prompt and its version (with the entry's
	// ID, the key of its evidence), the JSON schema of the answer, the
	// image's long edge in pixels, the tokens it may write, and its seed.
	// Temperature is always 0.
	Prompt        string          `json:"prompt,omitempty"`
	PromptVersion int             `json:"prompt_version,omitempty"`
	Schema        json.RawMessage `json:"schema,omitempty"`
	ImageEdge     int             `json:"image_edge,omitempty"`
	MaxTokens     int             `json:"max_tokens,omitempty"`
	Seed          int64           `json:"seed,omitempty"`
}

// CaptionField is the field of a captioner's schema that holds the
// description itself; the others are Caption.Fields.
const CaptionField = "description"

// serverRoles are the roles a model llama-server runs may take.
var serverRoles = []c.ModelRole{c.RoleCaptionerImage, c.RoleEmbedderText}

// served says whether the app runs the entry's model on a server: one
// llama-server runs, of images, its server part whole.
func (e CatalogueEntry) served() bool {
	return e.RunsIn == RunsInLlama && e.Server != nil && e.serverValid() == nil &&
		slices.Equal(e.FileKinds, []c.MediaKind{c.KindImage}) && len(e.Inputs) > 0
}

// serverValid says what is wrong with an entry's server part, or nil.
func (e CatalogueEntry) serverValid() error {
	if e.RunsIn != RunsInLlama {
		if e.Server != nil {
			return fmt.Errorf("%s: a server part, but it runs in %q", e.ID, e.RunsIn)
		}
		return nil
	}
	if err := e.serverStarts(); err != nil {
		return err
	}
	for _, r := range e.Roles {
		if !slices.Contains(serverRoles, r) {
			return fmt.Errorf("%s: role %s does not run in %s", e.ID, r, RunsInLlama)
		}
	}
	if slices.Contains(e.Roles, c.RoleCaptionerImage) {
		if err := e.Server.captionerValid(); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	if slices.Contains(e.Roles, c.RoleEmbedderText) && (e.Dim <= 0 || e.TextLength <= 0) {
		return fmt.Errorf("%s: a text embedder without its dim or text length", e.ID)
	}
	if e.Server.QueryPrefix != "" && !slices.Equal(e.Roles, []c.ModelRole{c.RoleEmbedderText}) {
		return fmt.Errorf("%s: a query prefix, but it is not only a text embedder", e.ID)
	}
	return nil
}

// serverStarts says what llama-server would lack to start the entry's
// model, or nil.
func (e CatalogueEntry) serverStarts() error {
	s := e.Server
	switch {
	case s == nil:
		return fmt.Errorf("%s: runs in %s without its server part", e.ID, RunsInLlama)
	case !e.hasFile(s.Model) || (s.MMProj != "" && !e.hasFile(s.MMProj)):
		return fmt.Errorf("%s: the server's model or projector is not one of its files", e.ID)
	case s.Context <= 0 || s.GPULayers < 0:
		return fmt.Errorf("%s: context %d, GPU layers %d", e.ID, s.Context, s.GPULayers)
	}
	return nil
}

// captionerValid says what a captioner's request lacks, or nil.
func (s *ServerSpec) captionerValid() error {
	switch {
	case s.MMProj == "":
		return errors.New("a captioner without its projector")
	case s.Prompt == "" || s.PromptVersion <= 0:
		return errors.New("a captioner without its prompt and its version")
	case s.ImageEdge < 64 || s.MaxTokens <= 0:
		return fmt.Errorf("image edge %d, token limit %d", s.ImageEdge, s.MaxTokens)
	}
	if len(s.Schema) == 0 {
		return nil
	}
	var schema struct {
		Type       string                     `json:"type"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(s.Schema, &schema); err != nil || schema.Type != "object" || schema.Properties[CaptionField] == nil {
		return fmt.Errorf("the output schema is not an object with %q", CaptionField)
	}
	return nil
}

func (e CatalogueEntry) hasFile(name string) bool {
	return name != "" && slices.ContainsFunc(e.Files, func(f File) bool { return f.Name == name })
}

// lockedDown are the arguments every server the app runs gets, whatever
// its model (the spike of phase 5, section 5): one slot, as the app sends
// one request at a time; no prompt cache in the host's memory, as every
// picture differs and saving the slot stalled requests for seconds; no
// built-in chat page; and cross-origin requests refused, so a web page in
// the owner's browser cannot post to the port. The API key, random at each
// start, goes in the environment (LLAMA_API_KEY), never on the command
// line.
var lockedDown = []string{
	"--parallel", "1", "--cache-ram", "0",
	"--no-webui", "--cors-origins", "localhost", "--no-cors-credentials",
}

// LlamaArgs are llama-server's arguments for the entry's model in dir,
// listening on host and port: its files, context and layers on the card,
// the arguments of lockedDown, thinking off for a captioner (it thought
// before its answer, and the schema held only after), and the embeddings
// endpoint for an embedder.
func (e CatalogueEntry) LlamaArgs(dir, host string, port int) []string {
	s := e.Server
	args := []string{
		"--model", filepath.Join(dir, filepath.FromSlash(s.Model)),
		"--host", host, "--port", strconv.Itoa(port),
		"--ctx-size", strconv.Itoa(s.Context), "--n-gpu-layers", strconv.Itoa(s.GPULayers),
	}
	args = append(args, lockedDown...)
	if e.Producer() == c.ProducerCaptioner {
		args = append(args, "--reasoning", "off")
	}
	if s.MMProj != "" {
		args = append(args, "--mmproj", filepath.Join(dir, filepath.FromSlash(s.MMProj)))
	}
	if s.Seed != 0 {
		args = append(args, "--seed", strconv.FormatInt(s.Seed, 10))
	}
	if e.Producer() == c.ProducerEmbedder {
		args = append(args, "--embeddings")
		if s.Pooling != "" {
			args = append(args, "--pooling", s.Pooling)
		}
	}
	return args
}

// ServerEntry is what a server runner needs of a model's entry: its info,
// its server part, and the model's name in a request.
type ServerEntry struct {
	Info c.ModelInfo
	Spec ServerSpec
	// Model is the request's "model": the entry's ID, which llama-server
	// ignores; the owner's own server may need its own name for it.
	Model string
	// TextLength is the tokens a text embedder reads; past it the text is
	// cut (ADR 0059 §3).
	TextLength int
}

// ServerRunner is what a server runner needs of the model installed in
// dir.
func (e CatalogueEntry) ServerRunner(dir string) ServerEntry {
	se := ServerEntry{Info: e.Info(dir, nil), Model: e.ID, TextLength: e.TextLength}
	if e.Server != nil {
		se.Spec = *e.Server
	}
	return se
}

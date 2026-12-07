package serve

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/tokenize"
)

// The server runners (ADR 0059 §2): a captioner and a text embedder on a
// ModelServer, one type each for every model a server runs, each
// parameterised by its catalogue entry.

// sentQuality is the JPEG quality of the image a captioner is sent.
const sentQuality = 90

// ServerCaptioner is a captioner on a server: an OpenAI-style chat with the
// image and the entry's prompt, at temperature 0 with the entry's seed,
// answered as the entry's schema says.
type ServerCaptioner struct {
	entry  models.ServerEntry
	srv    c.ModelServer
	img    models.Imager
	client *http.Client
}

var _ c.Captioner = (*ServerCaptioner)(nil)

// NewServerCaptioner is the captioner of an entry on srv, its images made
// by img.
func NewServerCaptioner(e models.ServerEntry, srv c.ModelServer, img models.Imager) *ServerCaptioner {
	return &ServerCaptioner{entry: e, srv: srv, img: img, client: loopbackClient(requestLimit)}
}

func (k *ServerCaptioner) Info() c.ModelInfo { return k.entry.Info }

// Describe answers a batch with one chat request per input.
func (k *ServerCaptioner) Describe(ctx context.Context, in []c.Input) ([]c.CaptionResult, error) {
	caps, errs, err := runServer(ctx, k.srv, in, k.one)
	if err != nil {
		return nil, err
	}
	return models.Results(in, caps, errs, func(in c.Input, cp c.Caption, err error) c.CaptionResult {
		return c.CaptionResult{File: in.File, Ref: in.View.Ref, Caption: cp, Err: err}
	}), nil
}

func (k *ServerCaptioner) one(ctx context.Context, at endpoint, in c.Input) (c.Caption, error) {
	if in.View.Ref.Kind != c.ViewImage || !k.entry.Info.Reads(c.ViewImage) {
		return c.Caption{}, models.InputError(in, "%s describes images only", k.entry.Info.ID)
	}
	spec := k.entry.Spec
	pic, err := k.img.Thumbnail(ctx, c.ThumbnailParams{Path: in.View.ImagePath, Size: spec.ImageEdge, Quality: sentQuality, Format: "jpeg"})
	if err != nil {
		return c.Caption{}, err
	}
	var reply chatReply
	if err := at.post(ctx, k.client, "/chat/completions", k.request(pic.Data), &reply); err != nil {
		return c.Caption{}, err
	}
	cp, err := readCaption(reply, len(spec.Schema) > 0)
	if err != nil {
		return c.Caption{}, err
	}
	cp.Prompt = spec.PromptVersion
	return cp, nil
}

// chatRequest is an OpenAI-style chat completion.
type chatRequest struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Temperature    float64         `json:"temperature"`
	Seed           int64           `json:"seed"`
	MaxTokens      int             `json:"max_tokens"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}

type chatMessage struct {
	Role    string     `json:"role"`
	Content []chatPart `json:"content"`
}

type chatPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

type responseFormat struct {
	Type       string     `json:"type"`
	JSONSchema jsonSchema `json:"json_schema"`
}

type jsonSchema struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type chatReply struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// request is the chat for one image, sent as a data address.
func (k *ServerCaptioner) request(jpeg []byte) chatRequest {
	spec := k.entry.Spec
	req := chatRequest{
		Model: k.entry.Model, Temperature: 0, Seed: spec.Seed, MaxTokens: spec.MaxTokens,
		Messages: []chatMessage{{Role: "user", Content: []chatPart{
			{Type: partText, Text: spec.Prompt},
			{Type: "image_url", ImageURL: &imageURL{URL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpeg)}},
		}}},
	}
	if len(spec.Schema) > 0 {
		req.ResponseFormat = &responseFormat{Type: "json_schema", JSONSchema: jsonSchema{Name: "caption", Strict: true, Schema: spec.Schema}}
	}
	return req
}

// readCaption is the caption in a reply: the text as it is, or with a
// schema, its description and the other fields.
func readCaption(reply chatReply, schema bool) (c.Caption, error) {
	if len(reply.Choices) == 0 {
		return c.Caption{}, models.AnswerError("an answer without a choice")
	}
	ch := reply.Choices[0]
	if ch.FinishReason == "length" {
		return c.Caption{}, &c.WorkerError{Code: c.ErrCut, Message: "the description was cut at the token limit"}
	}
	content := strings.TrimSpace(ch.Message.Content)
	if !schema {
		if content == "" {
			return c.Caption{}, models.AnswerError("an empty description")
		}
		return c.Caption{Text: content}, nil
	}
	return schemaCaption(content)
}

// schemaCaption is the caption in an answer of the entry's schema: its
// description and the other fields, each as text.
func schemaCaption(content string) (c.Caption, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(content), &fields); err != nil {
		return c.Caption{}, models.AnswerError("a description that is not the schema's object: %v", err)
	}
	var cp c.Caption
	if err := json.Unmarshal(fields[models.CaptionField], &cp.Text); err != nil || strings.TrimSpace(cp.Text) == "" {
		return c.Caption{}, models.AnswerError("a description without its %q", models.CaptionField)
	}
	cp.Fields = map[string]string{}
	for name, raw := range fields {
		if name == models.CaptionField {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) != nil {
			s = string(raw)
		}
		cp.Fields[name] = s
	}
	return cp, nil
}

// ServerEmbedder is a text embedder on a server: OpenAI-style
// /embeddings, one text a request, the vector L2-normalised.
type ServerEmbedder struct {
	entry  models.ServerEntry
	srv    c.ModelServer
	tok    *tokenize.Tokenizer
	client *http.Client
}

var (
	_ c.Embedder      = (*ServerEmbedder)(nil)
	_ c.QueryPrefixer = (*ServerEmbedder)(nil)
)

// NewServerEmbedder is the embedder of an entry on srv. tok counts a
// text's tokens when the app has the model's tokenizer; nil asks the
// server.
func NewServerEmbedder(e models.ServerEntry, srv c.ModelServer, tok *tokenize.Tokenizer) *ServerEmbedder {
	return &ServerEmbedder{entry: e, srv: srv, tok: tok, client: loopbackClient(requestLimit)}
}

func (e *ServerEmbedder) Info() c.ModelInfo { return e.entry.Info }

// QueryPrefix is what goes before a sentence searched: the entry's
// instruction for queries, "" for none.
func (e *ServerEmbedder) QueryPrefix() string { return e.entry.Spec.QueryPrefix }

// Embed answers a batch with one embeddings request per input.
func (e *ServerEmbedder) Embed(ctx context.Context, in []c.Input) ([]c.EmbedResult, error) {
	vecs, errs, err := runServer(ctx, e.srv, in, e.one)
	if err != nil {
		return nil, err
	}
	return models.Results(in, vecs, errs, models.EmbedResult), nil
}

type embedRequest struct {
	Model          string `json:"model"`
	Input          string `json:"input"`
	EncodingFormat string `json:"encoding_format"`
}

type embedReply struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

func (e *ServerEmbedder) one(ctx context.Context, at endpoint, in c.Input) ([]float32, error) {
	if in.View.Ref.Kind != c.ViewText || !e.entry.Info.Reads(c.ViewText) {
		return nil, models.InputError(in, "%s reads text only", e.entry.Info.ID)
	}
	var reply embedReply
	req := embedRequest{Model: e.entry.Model, Input: in.View.Text, EncodingFormat: "float"}
	if err := at.post(ctx, e.client, "/embeddings", req, &reply); err != nil {
		return nil, err
	}
	if len(reply.Data) != 1 {
		return nil, models.AnswerError("%d embeddings for one text", len(reply.Data))
	}
	if got := len(reply.Data[0].Embedding); got != e.entry.Info.Dim {
		return nil, models.VectorError(got, e.entry.Info.Dim)
	}
	return normalised(reply.Data[0].Embedding)
}

// normalised is v at length 1, at single precision.
func normalised(v []float64) ([]float32, error) {
	var sum float64
	for _, x := range v {
		sum += x * x
	}
	if sum == 0 || math.IsNaN(sum) || math.IsInf(sum, 0) {
		return nil, models.AnswerError("an embedding of no length")
	}
	n := math.Sqrt(sum)
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(x / n)
	}
	return out, nil
}

// serverRoot is the scheme and host of an API's address, where
// llama-server answers /tokenize: "http://127.0.0.1:8080" of
// "http://127.0.0.1:8080/v1"; "" for none.
func serverRoot(base string) string {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// tokenizeLimit is how long TextFits waits for the server to count.
const tokenizeLimit = 5 * time.Second

// TextFits reports whether the model reads the whole of a text: by the
// tokenizer when the app has it, else by the server's /tokenize, at its
// root, while it runs. When neither can tell, it says true: the hint is
// only not shown.
func (e *ServerEmbedder) TextFits(ctx context.Context, text string) bool {
	limit := e.entry.TextLength
	switch {
	case e.tok != nil:
		return e.tok.Fits(text)
	case limit <= 0:
		return true
	}
	at := endpointOf(e.srv)
	at.base = serverRoot(at.base)
	if at.base == "" {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, tokenizeLimit)
	defer cancel()
	var reply struct {
		Tokens []json.RawMessage `json:"tokens"`
	}
	if err := at.post(ctx, e.client, "/tokenize", map[string]string{"content": text}, &reply); err != nil {
		return true
	}
	return len(reply.Tokens) <= limit
}

// CheckRunners are the runners the model manager checks a model llama-server
// runs through (Manager.Served): a captioner sent the images an Imager
// makes, and a text embedder without a tokenizer.
func CheckRunners() models.ServedRunners {
	return models.ServedRunners{
		Captioner: func(e models.ServerEntry, srv c.ModelServer, img models.Imager) c.Captioner {
			return NewServerCaptioner(e, srv, img)
		},
		Embedder: func(e models.ServerEntry, srv c.ModelServer) c.Embedder { return NewServerEmbedder(e, srv, nil) },
	}
}

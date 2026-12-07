package serve

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// The description model's two other tasks on its server (ADR 0036, 0012
// step 3): the leftover resolver, which maps a file's new names to known
// tags, and the matcher, which checks described tags on an image. Both
// ask with a JSON schema whose values are the only answers allowed: a
// resolver's an enum of the candidates' names and "none", a matcher's a
// yes or no per tag, so the model cannot name a tag it was not given. The
// prompts are the app's, not the entry's: they ask the same of any model.

// The versions of the prompts; a new wording is a new version.
const (
	ResolvePromptVersion = 1
	MatchPromptVersion   = 1
)

// noneLabel is the resolver's answer for a name no candidate means.
const noneLabel = "none"

// The words of a chat's parts and of a JSON schema.
const (
	partText   = "text"
	schemaType = "type"
)

const resolvePrompt = `You sort the names found with a picture into the tags of a picture library.
For each numbered name, choose the one tag from its list that means the same thing as the name, ` +
	`or "none" when no tag does. A tag that is only related, broader or narrower is "none".
Answer with a JSON object whose keys are the numbers.`

const matchPrompt = `Look at the picture. For each numbered tag, answer true when the picture shows ` +
	`what the tag's description says, and false when it does not or you cannot tell.
Answer with a JSON object whose keys are the numbers.`

// ServerResolver is the leftover resolver on the description model's
// server: one text chat per file, at temperature 0 with the entry's seed.
type ServerResolver struct {
	entry  models.ServerEntry
	srv    c.ModelServer
	client *http.Client
}

var _ c.LeftoverResolver = (*ServerResolver)(nil)

// NewServerResolver is the resolver of a captioner's entry on srv.
func NewServerResolver(e models.ServerEntry, srv c.ModelServer) *ServerResolver {
	return &ServerResolver{entry: e, srv: srv, client: loopbackClient(requestLimit)}
}

// Info is the description model's, as the resolver.
func (r *ServerResolver) Info() c.ModelInfo {
	return taskInfo(r.entry.Info, c.ProducerResolver, ResolvePromptVersion)
}

// Resolve answers a batch with one chat per file with leftovers that have
// candidates; a leftover without any is answered none without asking.
func (r *ServerResolver) Resolve(ctx context.Context, in []c.ResolveInput) ([]c.ResolveResult, error) {
	answers, errs, err := runServer(ctx, r.srv, in, r.one)
	if err != nil {
		return nil, err
	}
	return models.Results(in, answers, errs, func(in c.ResolveInput, a []c.LeftoverAnswer, err error) c.ResolveResult {
		return c.ResolveResult{File: in.File, Answers: a, Err: err}
	}), nil
}

func (r *ServerResolver) one(ctx context.Context, at endpoint, in c.ResolveInput) ([]c.LeftoverAnswer, error) {
	out := make([]c.LeftoverAnswer, len(in.Leftovers))
	var asked []int
	for i, l := range in.Leftovers {
		out[i].Key = l.Key
		if len(l.Candidates) > 0 {
			asked = append(asked, i)
		}
	}
	if len(asked) == 0 {
		return out, nil
	}
	labels := make([][]string, len(asked))
	props := make([]any, len(asked))
	lines := make([]string, len(asked))
	for n, i := range asked {
		labels[n] = candidateLabels(in.Leftovers[i].Candidates)
		props[n] = map[string]any{schemaType: "string", "enum": append(slices.Clone(labels[n]), noneLabel)}
		lines[n] = leftoverLine(strconv.Itoa(n+1), in.Leftovers[i], labels[n])
	}
	text := resolvePrompt + captionContext(in.Captions) + "\n\n" + strings.Join(lines, "\n")
	got, err := askObject(ctx, r.client, at, r.request(text, props))
	if err != nil {
		return nil, err
	}
	for n, i := range asked {
		tag, err := chosen(got[strconv.Itoa(n+1)], labels[n], in.Leftovers[i].Candidates)
		if err != nil {
			return nil, err
		}
		out[i].Tag = tag
	}
	return out, nil
}

// request is the resolver's chat: the prompt and the names, as text only.
func (r *ServerResolver) request(text string, props []any) chatRequest {
	return taskRequest(r.entry, []chatPart{{Type: partText, Text: text}}, props)
}

// ServerMatcher is the matcher on the description model's server: one
// chat per image with its tags, at temperature 0 with the entry's seed.
type ServerMatcher struct {
	entry  models.ServerEntry
	srv    c.ModelServer
	img    models.Imager
	client *http.Client
}

var _ c.Matcher = (*ServerMatcher)(nil)

// NewServerMatcher is the matcher of a captioner's entry on srv, its
// images made by img.
func NewServerMatcher(e models.ServerEntry, srv c.ModelServer, img models.Imager) *ServerMatcher {
	return &ServerMatcher{entry: e, srv: srv, img: img, client: loopbackClient(requestLimit)}
}

// Info is the description model's, as the matcher.
func (m *ServerMatcher) Info() c.ModelInfo {
	return taskInfo(m.entry.Info, c.ProducerMatcher, MatchPromptVersion)
}

// Match answers a batch with one chat per image that has tags to check.
func (m *ServerMatcher) Match(ctx context.Context, in []c.MatchInput) ([]c.MatchResult, error) {
	applies, errs, err := runServer(ctx, m.srv, in, m.one)
	if err != nil {
		return nil, err
	}
	return models.Results(in, applies, errs, func(in c.MatchInput, a []c.TagID, err error) c.MatchResult {
		return c.MatchResult{File: in.File, Ref: in.View.Ref, Applies: a, Err: err}
	}), nil
}

func (m *ServerMatcher) one(ctx context.Context, at endpoint, in c.MatchInput) ([]c.TagID, error) {
	if in.View.Ref.Kind != c.ViewImage {
		return nil, models.InputError(in.Input, "%s checks images only", m.entry.Info.ID)
	}
	if len(in.Tags) == 0 {
		return []c.TagID{}, nil
	}
	pic, err := m.img.Thumbnail(ctx, c.ThumbnailParams{Path: in.View.ImagePath, Size: m.entry.Spec.ImageEdge, Quality: sentQuality, Format: "jpeg"})
	if err != nil {
		return nil, err
	}
	props := make([]any, len(in.Tags))
	lines := make([]string, len(in.Tags))
	for i, tc := range in.Tags {
		props[i] = map[string]any{schemaType: "boolean"}
		lines[i] = fmt.Sprintf("%d. %q: %s", i+1, tc.Name, tc.Description)
	}
	parts := []chatPart{
		{Type: partText, Text: matchPrompt + "\n\n" + strings.Join(lines, "\n")},
		{Type: "image_url", ImageURL: &imageURL{URL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(pic.Data)}},
	}
	got, err := askObject(ctx, m.client, at, taskRequest(m.entry, parts, props))
	if err != nil {
		return nil, err
	}
	out := []c.TagID{}
	for i, tc := range in.Tags {
		var yes bool
		if err := json.Unmarshal(got[strconv.Itoa(i+1)], &yes); err != nil {
			return nil, models.AnswerError("no yes or no for tag %d", i+1)
		}
		if yes {
			out = append(out, tc.Tag)
		}
	}
	return out, nil
}

// taskInfo is the description model's info as one of its tasks.
func taskInfo(info c.ModelInfo, producer string, prompt int) c.ModelInfo {
	info.Producer, info.PromptVersion = producer, prompt
	return info
}

// taskRequest is a task's chat: the parts, the entry's seed and token
// limit, temperature 0, answered as an object of the properties, keyed 1
// to n in their order, each required and no other.
func taskRequest(e models.ServerEntry, parts []chatPart, schemas []any) chatRequest {
	props := make(map[string]any, len(schemas))
	required := make([]string, len(schemas))
	for i, s := range schemas {
		required[i] = strconv.Itoa(i + 1)
		props[required[i]] = s
	}
	schema, _ := json.Marshal(map[string]any{
		schemaType: "object", "properties": props, "required": required, "additionalProperties": false,
	}) // a map of strings, numbers and lists always marshals
	return chatRequest{
		Model: e.Model, Temperature: 0, Seed: e.Spec.Seed, MaxTokens: e.Spec.MaxTokens,
		Messages:       []chatMessage{{Role: "user", Content: parts}},
		ResponseFormat: &responseFormat{Type: "json_schema", JSONSchema: jsonSchema{Name: "answer", Strict: true, Schema: schema}},
	}
}

// askObject sends a task's chat and reads its answer, a JSON object.
func askObject(ctx context.Context, hc *http.Client, at endpoint, req chatRequest) (map[string]json.RawMessage, error) {
	var reply chatReply
	if err := at.post(ctx, hc, "/chat/completions", req, &reply); err != nil {
		return nil, err
	}
	if len(reply.Choices) == 0 {
		return nil, models.AnswerError("an answer without a choice")
	}
	ch := reply.Choices[0]
	if ch.FinishReason == "length" {
		return nil, &c.WorkerError{Code: c.ErrCut, Message: "the answer was cut at the token limit"}
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(ch.Message.Content)), &got); err != nil {
		return nil, models.AnswerError("an answer that is not the schema's object: %v", err)
	}
	return got, nil
}

// candidateLabels are the names a leftover's candidates are offered by:
// each tag's name, with its kind when another candidate, or the answer
// none, has the name, and its ID when that is not enough.
func candidateLabels(cands []c.Tag) []string {
	out := make([]string, len(cands))
	taken := map[string]bool{noneLabel: true}
	for i, t := range cands {
		label := t.Name
		if taken[strings.ToLower(label)] {
			label = fmt.Sprintf("%s (%s)", t.Name, t.Type)
		}
		if taken[strings.ToLower(label)] {
			label = fmt.Sprintf("%s (%s %d)", t.Name, t.Type, t.ID)
		}
		taken[strings.ToLower(label)] = true
		out[i] = label
	}
	return out
}

// leftoverLine is one name of the resolver's prompt, with its tags.
func leftoverLine(key string, l c.Leftover, labels []string) string {
	quoted := make([]string, len(labels))
	for i, label := range labels {
		quoted[i] = strconv.Quote(label)
	}
	return fmt.Sprintf("%s. Name %q (%s). Tags: %s.", key, l.Name, l.Kind, strings.Join(quoted, ", "))
}

// captionContext is what the picture's descriptions add to the prompt.
func captionContext(caps []c.Caption) string {
	var texts []string
	for _, cp := range caps {
		if t := strings.TrimSpace(cp.Text); t != "" {
			texts = append(texts, t)
		}
	}
	if len(texts) == 0 {
		return ""
	}
	return "\nThe picture is described as: " + strings.Join(texts, " ")
}

// chosen is the tag an answer names, 0 for none; an answer that is not
// one of the labels cannot be read.
func chosen(raw json.RawMessage, labels []string, cands []c.Tag) (c.TagID, error) {
	var label string
	if err := json.Unmarshal(raw, &label); err != nil {
		return 0, models.AnswerError("an answer that is not a name: %s", short(raw))
	}
	if label == noneLabel {
		return 0, nil
	}
	i := slices.Index(labels, label)
	if i < 0 {
		return 0, models.AnswerError("an answer outside the candidates: %q", label)
	}
	return cands[i].ID, nil
}

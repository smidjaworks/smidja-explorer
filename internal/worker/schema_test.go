package worker

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Every golden transcript (docs/design/protocol/golden) is checked against
// the protocol's schema (docs/design/protocol/schema.json, draft 2020-12):
// each line, how requests and responses pair, and that the transcripts
// together cover every method and every error code the schema names. The
// manifest says how each file is read: "raw" lines are sent byte for byte
// and must not be valid requests; with "requests_valid": false every request
// is one the worker must refuse.

// maxWireLine is the longest line the protocol allows, its line feed included.
const maxWireLine = 8 * 1024 * 1024

// schemaURL is where the schema is filed in the compiler; it is not read
// from there.
const schemaURL = "file:///protocol/schema.json"

// schemaTranscript is a manifest entry as the schema check reads it.
type schemaTranscript struct {
	File          string `json:"file"`
	Mode          string `json:"mode"`
	Raw           bool   `json:"raw"`
	RequestsValid *bool  `json:"requests_valid"`
}

// requestsValid says every request of the transcript must be valid.
func (tr schemaTranscript) requestsValid() bool { return tr.RequestsValid == nil || *tr.RequestsValid }

// protocolSchema validates values against the definitions of schema.json.
type protocolSchema struct {
	compiler *jsonschema.Compiler
	defs     map[string]*jsonschema.Schema
}

func TestGoldenTranscriptsMatchTheSchema(t *testing.T) {
	t.Parallel()
	s := loadSchema(t)
	var m struct {
		Transcripts []schemaTranscript `json:"transcripts"`
	}
	if err := json.Unmarshal(readGolden(t, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	onDisk := transcriptFiles(t)
	listed := make([]string, 0, len(m.Transcripts))
	for _, tr := range m.Transcripts {
		listed = append(listed, tr.File)
		if !slices.Contains(onDisk, tr.File) {
			continue
		}
		t.Run(strings.TrimSuffix(tr.File, ".jsonl"), func(t *testing.T) {
			for _, p := range checkTranscript(s, string(readGolden(t, tr.File)), tr) {
				t.Error(p)
			}
		})
	}
	for _, f := range symmetricDifference(onDisk, listed) {
		t.Errorf("%s: in the folder or the manifest, but not both", f)
	}
	checkCoverage(t, m.Transcripts, onDisk)
}

// loadSchema reads schema.json and checks it against the draft's own schema.
func loadSchema(t *testing.T) *protocolSchema {
	t.Helper()
	f, err := os.Open(filepath.Join(goldenDir, "..", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	if err := c.AddResource(schemaURL, doc); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Compile(schemaURL); err != nil {
		t.Fatalf("schema.json: %v", err)
	}
	return &protocolSchema{compiler: c, defs: map[string]*jsonschema.Schema{}}
}

// problems validates value against the definition def ("response",
// "result_hello") and says what is wrong, each under where.
func (s *protocolSchema) problems(value any, def, where string) []string {
	sch, ok := s.defs[def]
	if !ok {
		var err error
		if sch, err = s.compiler.Compile(schemaURL + "#/$defs/" + def); err != nil {
			return []string{fmt.Sprintf("%s: no definition %s: %v", where, def, err)}
		}
		s.defs[def] = sch
	}
	if err := sch.Validate(value); err != nil {
		return []string{fmt.Sprintf("%s: %v", where, err)}
	}
	return nil
}

// valid says value matches the definition def.
func (s *protocolSchema) valid(value any, def string) bool {
	return len(s.problems(value, def, "")) == 0
}

// transcriptFiles are the .jsonl files in the golden folder.
func transcriptFiles(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(goldenDir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".jsonl") {
			files = append(files, e.Name())
		}
	}
	return files
}

// symmetricDifference is what is in one list and not the other, sorted.
func symmetricDifference(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	for _, x := range b {
		if !slices.Contains(a, x) {
			out = append(out, x)
		}
	}
	slices.Sort(out)
	return out
}

// checkTranscript checks the text of one transcript: its line endings, its
// pairs, and each pair against the schema.
func checkTranscript(s *protocolSchema, text string, tr schemaTranscript) []string {
	var p []string
	if strings.Contains(text, "\r") {
		p = append(p, tr.File+": contains a carriage return")
	}
	if !strings.HasSuffix(text, "\n") {
		p = append(p, tr.File+": last line has no line feed")
	}
	lines := strings.Split(text, "\n")
	lines = lines[:len(lines)-1]
	if len(lines)%2 != 0 {
		p = append(p, tr.File+": odd number of lines; expected request and response pairs")
	}
	for n := 0; n+1 < len(lines); n += 2 {
		where := fmt.Sprintf("%s:%d", tr.File, n+1)
		p = append(p, checkPair(s, tr, where, lines[n], lines[n+1])...)
	}
	return p
}

// checkPair checks a request line and the response line after it.
func checkPair(s *protocolSchema, tr schemaTranscript, where, reqLine, respLine string) []string {
	var p []string
	if max(len(reqLine), len(respLine))+1 > maxWireLine {
		p = append(p, where+" line too long")
	}
	resp, err := parseObject(respLine)
	if err != nil {
		return append(p, fmt.Sprintf("%s response: %v", where, err))
	}
	p = append(p, s.problems(resp, "response", where+" response")...)
	if tr.Raw {
		return append(p, checkRaw(s, where, reqLine, resp)...)
	}
	req, err := parseObject(reqLine)
	if err != nil {
		return append(p, fmt.Sprintf("%s request: %v", where, err))
	}
	if tr.requestsValid() {
		p = append(p, s.problems(req, "request", where+" request")...)
	} else {
		p = append(p, checkRefused(s, where, req, resp)...)
	}
	if !sameValue(resp["id"], req["id"]) {
		p = append(p, where+" response id differs from request id")
	}
	if result, ok := resp["result"]; ok && tr.requestsValid() {
		p = append(p, s.problems(result, resultDef(req), where+" result")...)
	}
	return p
}

// checkRaw checks a pair of a raw transcript: the line sent must not be a
// valid request, and the answer is bad_request with id 0.
func checkRaw(s *protocolSchema, where, reqLine string, resp map[string]any) []string {
	var p []string
	if req, err := parse(reqLine); err == nil && s.valid(req, "request") {
		p = append(p, where+" is a valid request in a raw transcript")
	}
	if !sameValue(resp["id"], json.Number("0")) || errorField(resp, "code") != "bad_request" {
		p = append(p, where+" must be answered with id 0 and bad_request")
	}
	return p
}

// checkRefused checks a pair of a transcript of refused requests: each is
// answered with bad_request, and is invalid unless the worker refuses it for
// what came before it ("already sent").
func checkRefused(s *protocolSchema, where string, req, resp map[string]any) []string {
	var p []string
	if errorField(resp, "code") != "bad_request" {
		p = append(p, where+" must be answered with bad_request")
	}
	stateful := strings.Contains(errorField(resp, "message"), "already sent")
	if s.valid(req, "request") && !stateful {
		p = append(p, where+" request is valid; it does not belong in this transcript")
	}
	return p
}

// resultDef is the definition the result of req must match:
// result_<method>, or result_thumbnail_probe for a thumbnail with a probe.
func resultDef(req map[string]any) string {
	method, _ := req["method"].(string)
	def := "result_" + method
	if params, ok := req["params"].(map[string]any); ok && method == "thumbnail" && truthy(params["probe"]) {
		def += "_probe"
	}
	return def
}

// checkCoverage checks that the transcripts answer with every error code
// and send every method the schema names.
func checkCoverage(t *testing.T, transcripts []schemaTranscript, onDisk []string) {
	t.Helper()
	codes, methods := map[string]bool{}, map[string]bool{}
	for _, tr := range transcripts {
		if slices.Contains(onDisk, tr.File) {
			gatherCovered(string(readGolden(t, tr.File)), tr, codes, methods)
		}
	}
	allCodes, allMethods := schemaEnums(t)
	for _, c := range allCodes {
		if !codes[c] {
			t.Errorf("no transcript covers error code %s", c)
		}
	}
	for _, m := range allMethods {
		if !methods[m] {
			t.Errorf("no transcript covers method %s", m)
		}
	}
}

// gatherCovered adds the error codes of a transcript's lines, and the
// methods of its requests when they are meant to be valid.
func gatherCovered(text string, tr schemaTranscript, codes, methods map[string]bool) {
	for line := range strings.Lines(text) {
		o, err := parseObject(line)
		if err != nil {
			continue
		}
		if e, ok := o["error"].(map[string]any); ok {
			code, _ := e["code"].(string)
			codes[code] = true
		}
		if m, ok := o["method"].(string); ok && tr.requestsValid() && !tr.Raw {
			methods[m] = true
		}
	}
}

// schemaEnums are the error codes and the methods schema.json names.
func schemaEnums(t *testing.T) (codes, methods []string) {
	t.Helper()
	type enum struct {
		Properties map[string]struct {
			Enum []string `json:"enum"`
		} `json:"properties"`
	}
	var doc struct {
		Defs struct {
			Error   enum `json:"error"`
			Request enum `json:"request"`
		} `json:"$defs"`
	}
	b, err := os.ReadFile(filepath.Join(goldenDir, "..", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Defs.Error.Properties["code"].Enum, doc.Defs.Request.Properties["method"].Enum
}

// parse decodes one JSON value, keeping numbers exact.
func parse(line string) (any, error) {
	return jsonschema.UnmarshalJSON(strings.NewReader(line))
}

// parseObject decodes a line that must be a JSON object.
func parseObject(line string) (map[string]any, error) {
	v, err := parse(line)
	if err != nil {
		return nil, err
	}
	o, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("not a JSON object: %.40s", line)
	}
	return o, nil
}

// errorField is a string field of a response's error, or "" when it has none.
func errorField(resp map[string]any, key string) string {
	e, _ := resp["error"].(map[string]any)
	s, _ := e[key].(string)
	return s
}

// sameValue compares two decoded JSON values, numbers by their value.
func sameValue(a, b any) bool {
	x, okA := a.(json.Number)
	y, okB := b.(json.Number)
	if !okA || !okB {
		return okA == okB && reflect.DeepEqual(a, b)
	}
	rx, okX := new(big.Rat).SetString(string(x))
	ry, okY := new(big.Rat).SetString(string(y))
	return okX && okY && rx.Cmp(ry) == 0
}

// truthy is a JSON value as a condition: false, null, zero and empty are false.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case json.Number:
		r, ok := new(big.Rat).SetString(string(x))
		return ok && r.Sign() != 0
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

// The check finds what is wrong, so that its passing over the transcripts
// means something.
func TestTheSchemaCheckFindsProblems(t *testing.T) {
	t.Parallel()
	s := loadSchema(t)
	valid := schemaTranscript{File: "t.jsonl"}
	for name, c := range map[string]struct {
		text string
		tr   schemaTranscript
		want string
	}{
		"carriage return": {"{}\r\n{}\n", valid, "carriage return"},
		"no last feed":    {`{"id":1,"method":"hello","params":{"protocol":1}}`, valid, "no line feed"},
		"odd lines":       {"{}\n", valid, "odd number"},
		"bad response":    {`{"id":1,"method":"hello","params":{"protocol":1}}` + "\n{}\n", valid, "response:"},
		"unknown method":  {`{"id":1,"method":"nope"}` + "\n" + `{"id":1,"result":{}}` + "\n", valid, "request:"},
		"ids differ":      {`{"id":1,"method":"hello","params":{"protocol":1}}` + "\n" + `{"id":2,"result":{}}` + "\n", valid, "id differs"},
		"bad result":      {`{"id":1,"method":"hello","params":{"protocol":1}}` + "\n" + `{"id":1,"result":{}}` + "\n", valid, "result:"},
		"raw but valid": {
			`{"id":1,"method":"hello","params":{"protocol":1}}` + "\n" + `{"id":0,"error":{"code":"bad_request","message":"m"}}` + "\n",
			schemaTranscript{File: "t.jsonl", Raw: true},
			"valid request in a raw",
		},
	} {
		got := strings.Join(checkTranscript(s, c.text, c.tr), "\n")
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want a problem with %q", name, got, c.want)
		}
	}
}

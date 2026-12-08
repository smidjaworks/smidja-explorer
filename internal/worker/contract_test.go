package worker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/worker/workertest"
)

// The protocol's contract on Go's side. schema.json and the golden
// transcripts (docs/design/protocol) are what the app and the worker agree
// on; the worker proves itself against the same files in
// worker/src/contract.zig. Here:
//
//   - every golden line decodes into the types of contracts/protocol.go
//     with unknown fields refused, and encoded again holds every field the
//     line had: a field the worker writes and Go does not know fails;
//   - the Go types have the schema's fields and no others: a field Go
//     sends or reads that the schema does not name fails;
//   - every method has a request answered with a result in the transcripts,
//     and every field the schema names is in at least one line, so the
//     worker's test meets it too;
//   - the version is the schema's.

// wireTypes are the schema's definitions and the Go types that hold them.
// A method's params and result are params_<method> and result_<method>.
var wireTypes = map[string]reflect.Type{
	"request":             reflect.TypeFor[c.Request](),
	"response":            reflect.TypeFor[c.Response](),
	"params_hello":        reflect.TypeFor[c.HelloParams](),
	"result_hello":        reflect.TypeFor[c.HelloResult](),
	"params_thumbnail":    reflect.TypeFor[c.ThumbnailParams](),
	"result_thumbnail":    reflect.TypeFor[c.ThumbnailResult](),
	"params_header":       reflect.TypeFor[c.HeaderParams](),
	"result_header":       reflect.TypeFor[c.HeaderResult](),
	"params_load_runtime": reflect.TypeFor[c.LoadRuntimeParams](),
	"result_load_runtime": reflect.TypeFor[c.LoadRuntimeResult](),
	"params_load_model":   reflect.TypeFor[c.LoadModelParams](),
	"result_load_model":   reflect.TypeFor[struct{}](),
	"params_unload_model": reflect.TypeFor[c.UnloadModelParams](),
	"result_unload_model": reflect.TypeFor[struct{}](),
	"params_embed":        reflect.TypeFor[c.EmbedParams](),
	"result_embed":        reflect.TypeFor[c.EmbedReply](),
	"params_tag":          reflect.TypeFor[c.TagParams](),
	"result_tag":          reflect.TypeFor[c.TagReply](),
	"params_detect":       reflect.TypeFor[c.DetectParams](),
	"result_detect":       reflect.TypeFor[c.DetectReply](),
}

// goOnly are the fields of a Go type that are not the protocol's: RawTag
// is also what a read of sources gives the merge, and those fields are
// empty on a model's tags.
var goOnly = map[reflect.Type][]string{
	reflect.TypeFor[c.RawTag](): {"kind", "kindSource", "rule", "site", "from", "of", "pair"},
}

// contractLine is one line of a transcript whose requests are valid, as
// the contract's tests read it.
type contractLine struct {
	where    string
	method   string          // of the request, also on its response's line
	request  json.RawMessage // the request's line; nil on a response's
	response json.RawMessage // the response's line; nil on a request's
}

// contractManifest is the part of golden/manifest.json the contract reads.
type contractManifest struct {
	Protocol    int `json:"protocol"`
	Transcripts []struct {
		File          string `json:"file"`
		Raw           bool   `json:"raw"`
		RequestsValid *bool  `json:"requests_valid"`
	} `json:"transcripts"`
}

func readManifest(t *testing.T) contractManifest {
	t.Helper()
	var m contractManifest
	if err := json.Unmarshal(readGolden(t, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// contractLines are the lines of every transcript, in order. The request
// of a pair is left out where the transcript holds lines that are not
// valid requests; its response is still a response.
func contractLines(t *testing.T) []contractLine {
	t.Helper()
	var out []contractLine
	for _, tr := range readManifest(t).Transcripts {
		valid := !tr.Raw && (tr.RequestsValid == nil || *tr.RequestsValid)
		lines := strings.Split(strings.TrimSuffix(string(readGolden(t, tr.File)), "\n"), "\n")
		for n := 0; n+1 < len(lines); n += 2 {
			var req c.Request
			if valid {
				if err := json.Unmarshal([]byte(lines[n]), &req); err != nil {
					t.Fatalf("%s:%d: %v", tr.File, n+1, err)
				}
				out = append(out, contractLine{where: fmt.Sprintf("%s:%d", tr.File, n+1), method: req.Method, request: []byte(lines[n])})
			}
			out = append(out, contractLine{where: fmt.Sprintf("%s:%d", tr.File, n+2), method: req.Method, response: []byte(lines[n+1])})
		}
	}
	return out
}

// roundTrip decodes text into a new value of typ, refusing a field typ
// does not have, and says what is wrong unless the value, encoded again,
// holds every field of text.
func roundTrip(text []byte, typ reflect.Type) string {
	v := reflect.New(typ)
	dec := json.NewDecoder(bytes.NewReader(text))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v.Interface()); err != nil {
		return fmt.Sprintf("%s does not hold %s: %v", typ, text, err)
	}
	again, err := json.Marshal(v.Interface())
	if err != nil {
		return err.Error()
	}
	var want, got any
	_ = json.Unmarshal(text, &want)
	_ = json.Unmarshal(again, &got)
	if !holds(got, want) {
		return fmt.Sprintf("%s encodes %s again as %s: a field is lost", typ, text, again)
	}
	return ""
}

// lineProblems are the problems of one line: its envelope, then its params
// or its result in the type of its method.
func lineProblems(l contractLine) []string {
	var p []string
	note := func(problem string) {
		if problem != "" {
			p = append(p, l.where+": "+problem)
		}
	}
	if l.request != nil {
		var req c.Request
		note(roundTrip(l.request, wireTypes["request"]))
		_ = json.Unmarshal(l.request, &req)
		if typ, ok := wireTypes["params_"+req.Method]; !ok {
			note("no Go type for the params of " + req.Method)
		} else if goTypesHold(req) {
			note(roundTrip(req.Params, typ))
		}
		return p
	}
	var resp c.Response
	note(roundTrip(l.response, wireTypes["response"]))
	_ = json.Unmarshal(l.response, &resp)
	if resp.Result == nil || l.method == "" {
		return p
	}
	if typ, ok := wireTypes["result_"+l.method]; !ok {
		note("no Go type for the result of " + l.method)
	} else {
		note(roundTrip(resp.Result, typ))
	}
	return p
}

func TestEveryGoldenLineRoundTripsThroughTheGoTypes(t *testing.T) {
	t.Parallel()
	lines := contractLines(t)
	if len(lines) == 0 {
		t.Fatal("no golden line was read")
	}
	for _, l := range lines {
		for _, problem := range lineProblems(l) {
			t.Error(problem)
		}
	}
}

// schemaNode is a part of schema.json as the contract's tests walk it.
type schemaNode struct {
	Ref        string                `json:"$ref"`
	Properties map[string]schemaNode `json:"properties"`
	Items      *schemaNode           `json:"items"`
	Additional *schemaNode           `json:"additionalProperties"`
}

// contractSchema is schema.json: its version and its definitions.
type contractSchema struct {
	Version int                   `json:"protocol_version"`
	Defs    map[string]schemaNode `json:"$defs"`
}

func readContractSchema(t *testing.T) contractSchema {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(goldenDir, "..", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s contractSchema
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// resolve follows a node's reference to its definition.
func (s contractSchema) resolve(n schemaNode) schemaNode {
	n, _ = s.under(n, "")
	return n
}

// under follows a node's reference to its definition. The fields of a
// definition several methods share (input) are counted once, under the
// definition's name and not under where.
func (s contractSchema) under(n schemaNode, where string) (schemaNode, string) {
	for n.Ref != "" {
		where = strings.TrimPrefix(n.Ref, "#/$defs/")
		n = s.Defs[where]
	}
	return n, where
}

// jsonFields are the JSON names of a struct's fields and their types.
func jsonFields(typ reflect.Type) map[string]reflect.Type {
	out := map[string]reflect.Type{}
	for i := range typ.NumField() {
		f := typ.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			out[name] = f.Type
		}
	}
	return out
}

var rawMessage = reflect.TypeFor[json.RawMessage]()

// fieldProblems walks a schema node and the Go type that holds it together
// and says where their fields differ: a struct has the node's properties
// and no others, a list's and a map's elements are walked on.
func (s contractSchema) fieldProblems(n schemaNode, typ reflect.Type, where string) []string {
	n = s.resolve(n)
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch {
	case typ == rawMessage:
		return nil // params and result: checked under their own definitions
	case typ.Kind() == reflect.Struct:
		return s.structProblems(n, typ, where)
	case typ.Kind() == reflect.Map:
		var p []string
		for name, prop := range n.Properties {
			p = append(p, s.fieldProblems(prop, typ.Elem(), where+"."+name)...)
		}
		if n.Additional != nil {
			p = append(p, s.fieldProblems(*n.Additional, typ.Elem(), where+".*")...)
		}
		return p
	case (typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array) && n.Items != nil:
		return s.fieldProblems(*n.Items, typ.Elem(), where+"[]")
	}
	return nil
}

func (s contractSchema) structProblems(n schemaNode, typ reflect.Type, where string) []string {
	var p []string
	fields := jsonFields(typ)
	for name, prop := range n.Properties {
		ft, ok := fields[name]
		if !ok {
			p = append(p, fmt.Sprintf("%s.%s is in the schema; %s has no such field", where, name, typ))
			continue
		}
		p = append(p, s.fieldProblems(prop, ft, where+"."+name)...)
	}
	for name := range fields {
		if _, ok := n.Properties[name]; !ok && !slices.Contains(goOnly[typ], name) {
			p = append(p, fmt.Sprintf("%s.%s is a field of %s; the schema does not name it", where, name, typ))
		}
	}
	return p
}

func TestTheGoTypesHaveTheSchemasFieldsAndNoOthers(t *testing.T) {
	t.Parallel()
	s := readContractSchema(t)
	for def, typ := range wireTypes {
		n, ok := s.Defs[def]
		if !ok {
			t.Errorf("the schema has no definition %s", def)
			continue
		}
		problems := s.fieldProblems(n, typ, def)
		slices.Sort(problems)
		for _, problem := range problems {
			t.Error(problem)
		}
	}
	for def := range s.Defs {
		if _, ok := wireTypes[def]; !ok && (strings.HasPrefix(def, "params_") || strings.HasPrefix(def, "result_")) && def != "result_thumbnail_probe" {
			t.Errorf("the schema's %s has no Go type in wireTypes", def)
		}
	}
}

// seenFields adds the fields of a golden value to seen, each under the
// path of the schema node that names it; a value the node does not
// describe further ends the walk.
func (s contractSchema) seenFields(n schemaNode, v any, where string, seen map[string]bool) {
	n, where = s.under(n, where)
	switch x := v.(type) {
	case map[string]any:
		for name, value := range x {
			if prop, ok := n.Properties[name]; ok {
				seen[where+"."+name] = true
				s.seenFields(prop, value, where+"."+name, seen)
			} else if n.Additional != nil {
				s.seenFields(*n.Additional, value, where+".*", seen)
			}
		}
	case []any:
		for _, value := range x {
			if n.Items != nil {
				s.seenFields(*n.Items, value, where+"[]", seen)
			}
		}
	}
}

// namedFields are the paths of every field the schema names under a node.
func (s contractSchema) namedFields(n schemaNode, where string, out *[]string) {
	n, where = s.under(n, where)
	for name, prop := range n.Properties {
		*out = append(*out, where+"."+name)
		s.namedFields(prop, where+"."+name, out)
	}
	if n.Items != nil {
		s.namedFields(*n.Items, where+"[]", out)
	}
	if n.Additional != nil {
		s.namedFields(*n.Additional, where+".*", out)
	}
}

// covered gathers, from the lines, the methods with a request and those
// answered with a result, and every field seen under its definition.
func (s contractSchema) covered(lines []contractLine) (asked, answered, seen map[string]bool) {
	asked, answered, seen = map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, l := range lines {
		if l.request != nil {
			var req c.Request
			_ = json.Unmarshal(l.request, &req)
			asked[req.Method] = true
			s.see("params_"+req.Method, req.Params, seen)
			continue
		}
		var resp c.Response
		_ = json.Unmarshal(l.response, &resp)
		if resp.Result != nil && l.method != "" {
			answered[l.method] = true
			s.see("result_"+l.method, resp.Result, seen)
		}
	}
	return asked, answered, seen
}

func (s contractSchema) see(def string, text json.RawMessage, seen map[string]bool) {
	var v any
	_ = json.Unmarshal(text, &v)
	s.seenFields(s.Defs[def], v, def, seen)
}

func TestEveryMethodAndFieldOfTheSchemaIsInATranscript(t *testing.T) {
	t.Parallel()
	s := readContractSchema(t)
	asked, answered, seen := s.covered(contractLines(t))
	_, methods := schemaEnums(t)
	if len(methods) == 0 {
		t.Fatal("the schema names no method")
	}
	for _, m := range methods {
		if !asked[m] {
			t.Errorf("no transcript holds a valid request of %s", m)
		}
		if !answered[m] {
			t.Errorf("no transcript answers %s with a result", m)
		}
		var named []string
		s.namedFields(s.Defs["params_"+m], "params_"+m, &named)
		s.namedFields(s.Defs["result_"+m], "result_"+m, &named)
		slices.Sort(named)
		for _, f := range named {
			if !seen[f] {
				t.Errorf("no transcript holds the field %s", f)
			}
		}
	}
}

func TestTheProtocolVersionIsTheSchemas(t *testing.T) {
	t.Parallel()
	if got := readContractSchema(t).Version; got != c.ProtocolVersion {
		t.Errorf("schema.json says protocol_version %d, contracts.ProtocolVersion is %d", got, c.ProtocolVersion)
	}
	if got := readManifest(t).Protocol; got != c.ProtocolVersion {
		t.Errorf("the golden manifest says protocol %d, contracts.ProtocolVersion is %d", got, c.ProtocolVersion)
	}
}

// The checks above find what they are for: a field one side lacks.
func TestTheContractChecksFindProblems(t *testing.T) {
	t.Parallel()
	extra := []byte(`{"protocol":2,"version":"1","formats":[],"ort_version":"1","gpu":"x"}`)
	if roundTrip(extra, wireTypes["result_hello"]) == "" {
		t.Error("a field the Go type lacks went unnoticed")
	}
	s := readContractSchema(t)
	type short struct {
		Protocol int `json:"protocol"`
		Extra    int `json:"extra"`
	}
	problems := s.fieldProblems(s.Defs["params_hello"], reflect.TypeFor[short](), "params_hello")
	slices.Sort(problems)
	if len(problems) != 2 || !strings.Contains(problems[0], "params_hello.extra is a field") || !strings.Contains(problems[1], "params_hello.max_file_mb is in the schema") {
		t.Errorf("fields that differ: got %q", problems)
	}
	if !workertest.SameJSON([]byte(`{"a":1}`), []byte(`{"a":1.0}`)) {
		t.Error("the same value in another form is told apart")
	}
}

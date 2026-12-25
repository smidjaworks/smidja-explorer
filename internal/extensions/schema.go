package extensions

import (
	"bytes"
	_ "embed" // the schema
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// schemaURL is the schema's $id, where the compiler files it; nothing is
// fetched from there.
const schemaURL = "https://smidja.app/schema/extensions/explorer-1.json"

//go:embed schema/explorer-1.json
var schemaJSON []byte

// Problem is one way a document fails the schema: where, as a JSON path
// (commands[0].hook, "" for the whole), and what.
type Problem struct {
	Path    string
	Message string
}

func (p Problem) String() string {
	if p.Path == "" {
		return p.Message
	}
	return p.Path + ": " + p.Message
}

// validator compiles the schema's definitions as they are asked for.
type validator struct {
	mu       sync.Mutex
	compiler *jsonschema.Compiler
	defs     map[string]*jsonschema.Schema
	printer  *message.Printer
}

// theSchema is the embedded schema, made once.
var theSchema = sync.OnceValues(func() (*validator, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		return nil, fmt.Errorf("the embedded schema: %w", err)
	}
	c := jsonschema.NewCompiler()
	c.UseRegexpEngine(compilePattern)
	if err := c.AddResource(schemaURL, doc); err != nil {
		return nil, fmt.Errorf("the embedded schema: %w", err)
	}
	return &validator{compiler: c, defs: map[string]*jsonschema.Schema{}, printer: message.NewPrinter(language.English)}, nil
})

// def is the compiled definition $defs/<name>.
func (v *validator) def(name string) (*jsonschema.Schema, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if s, ok := v.defs[name]; ok {
		return s, nil
	}
	s, err := v.compiler.Compile(schemaURL + "#/$defs/" + name)
	if err != nil {
		return nil, fmt.Errorf("no definition %q in the schema: %w", name, err)
	}
	v.defs[name] = s
	return s, nil
}

// Validate checks b, a JSON document, against the schema's $defs/<def>.
func Validate(def string, b []byte) []Problem {
	v, err := theSchema()
	if err != nil {
		return []Problem{{Message: err.Error()}}
	}
	s, err := v.def(def)
	if err != nil {
		return []Problem{{Message: err.Error()}}
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return []Problem{{Message: "not JSON: " + err.Error()}}
	}
	err = s.Validate(doc)
	if err == nil {
		return nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return []Problem{{Message: err.Error()}}
	}
	return v.problems(ve)
}

// Decode validates b against $defs/<def>, then unmarshals it: a request the
// app built, a reply it read, a manifest. With a problem, T is its zero value.
func Decode[T any](def string, b []byte) (T, []Problem) {
	var out T
	if ps := Validate(def, b); len(ps) > 0 {
		return out, ps
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return out, []Problem{{Message: err.Error()}}
	}
	return out, nil
}

// DecodeReply reads a reply: the envelope against $defs/reply, then its ok
// against $defs/<def>, its problems' paths under ok.
func DecodeReply[T any](def string, b []byte) (Reply[T], []Problem) {
	return decodeReply[T](def, b, func(_ string, ok json.RawMessage) json.RawMessage { return ok })
}

// decodeReply reads a reply whose ok is held to $defs/<def> as held gives
// it, and unmarshalled as it came.
func decodeReply[T any](def string, b []byte, held func(def string, ok json.RawMessage) json.RawMessage) (Reply[T], []Problem) {
	raw, ps := Decode[Reply[json.RawMessage]]("reply", b)
	if len(ps) > 0 {
		return Reply[T]{}, ps
	}
	out := Reply[T]{Protocol: raw.Protocol, Error: raw.Error}
	if raw.OK == nil {
		return out, nil
	}
	ps = Validate(def, held(def, *raw.OK))
	var ok T
	if len(ps) == 0 {
		if err := json.Unmarshal(*raw.OK, &ok); err != nil {
			ps = []Problem{{Message: err.Error()}}
		}
	}
	if len(ps) > 0 {
		for i := range ps {
			ps[i].Path = joinPath("ok", ps[i].Path)
		}
		return Reply[T]{}, ps
	}
	out.OK = &ok
	return out, nil
}

// Encode marshals v and validates it against $defs/<def>: a request the app
// sends is checked before it leaves.
func Encode(def string, v any) ([]byte, []Problem) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, []Problem{{Message: err.Error()}}
	}
	if ps := Validate(def, b); len(ps) > 0 {
		return nil, ps
	}
	return b, nil
}

// problems are the leaves of a validation error, each once, in order.
func (v *validator) problems(e *jsonschema.ValidationError) []Problem {
	var out []Problem
	seen := map[Problem]bool{}
	var walk func(*jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) == 0 {
			p := Problem{Path: path(e.InstanceLocation), Message: e.ErrorKind.LocalizedString(v.printer)}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
		for _, c := range e.Causes {
			walk(c)
		}
	}
	walk(e)
	return out
}

// path writes an instance location as a JSON path: names joined by dots,
// array indexes in brackets.
func path(tokens []string) string {
	var b strings.Builder
	for _, t := range tokens {
		if _, err := strconv.Atoi(t); err == nil {
			b.WriteString("[" + t + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(t)
	}
	return b.String()
}

// joinPath puts a path under a name.
func joinPath(name, p string) string {
	switch {
	case p == "":
		return name
	case strings.HasPrefix(p, "["):
		return name + p
	default:
		return name + "." + p
	}
}

// SameJSON says whether a and b are the same JSON, whatever their spacing
// and the order of their keys; JSON that does not parse is the same only
// as the same bytes.
func SameJSON(a, b []byte) bool {
	if bytes.Equal(a, b) {
		return true
	}
	var va, vb any
	if json.Unmarshal(a, &va) != nil || json.Unmarshal(b, &vb) != nil {
		return false
	}
	return reflect.DeepEqual(va, vb)
}
